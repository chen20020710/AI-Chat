package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"ai-chat-server/internal/config"
	"ai-chat-server/internal/model"
	jwtpkg "ai-chat-server/internal/pkg/jwt"
	"ai-chat-server/internal/repository"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	smsCodeTTL      = 5 * time.Minute
	smsResendWindow = 60 * time.Second
)

var phonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

type SMSSender interface {
	Send(ctx context.Context, phone, code string) error
}

type LogSMSSender struct {
	logger *slog.Logger
}

func (s *LogSMSSender) Send(_ context.Context, phone, code string) error {
	s.logger.Info("sms verification code", "phone", phone, "code", code)
	return nil
}

// AliyunSMSSender is the adapter boundary for an Aliyun SMS implementation.
type AliyunSMSSender struct{}

func (s *AliyunSMSSender) Send(_ context.Context, _, _ string) error {
	return fmt.Errorf("aliyun sms credentials and client are not configured")
}

// TencentSMSSender is the adapter boundary for a Tencent Cloud SMS implementation.
type TencentSMSSender struct{}

func (s *TencentSMSSender) Send(_ context.Context, _, _ string) error {
	return fmt.Errorf("tencent sms credentials and client are not configured")
}

type AuthResult struct {
	Token        string     `json:"token"`
	RefreshToken string     `json:"refreshToken"`
	User         model.User `json:"user"`
}

type AuthService struct {
	users       *repository.UserRepository
	redis       *redis.Client
	jwt         *jwtpkg.Manager
	smsSender   SMSSender
	debugCode   string
	adminPhones map[string]struct{}
	weChat      config.WeChatConfig
	httpClient  *http.Client
	logger      *slog.Logger
}

func NewAuthService(
	users *repository.UserRepository,
	redisClient *redis.Client,
	jwtManager *jwtpkg.Manager,
	cfg config.Config,
	logger *slog.Logger,
) *AuthService {
	var sender SMSSender
	switch strings.ToLower(cfg.SMS.Provider) {
	case "aliyun":
		sender = &AliyunSMSSender{}
	case "tencent":
		sender = &TencentSMSSender{}
	default:
		sender = &LogSMSSender{logger: logger}
	}
	adminPhones := make(map[string]struct{}, len(cfg.Admin.Phones))
	for _, phone := range cfg.Admin.Phones {
		adminPhones[phone] = struct{}{}
	}
	return &AuthService{
		users:       users,
		redis:       redisClient,
		jwt:         jwtManager,
		smsSender:   sender,
		debugCode:   cfg.SMS.DebugCode,
		adminPhones: adminPhones,
		weChat:      cfg.WeChat,
		httpClient:  &http.Client{Timeout: 10 * time.Second},
		logger:      logger,
	}
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if len(email) == 0 || len(email) > 254 {
		return "", fmt.Errorf("%w: 邮箱格式不正确", ErrInvalidParameter)
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", fmt.Errorf("%w: 邮箱格式不正确", ErrInvalidParameter)
	}
	at := strings.LastIndexByte(email, '@')
	if at <= 0 || at > 64 || at == len(email)-1 {
		return "", fmt.Errorf("%w: 邮箱格式不正确", ErrInvalidParameter)
	}
	return email, nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return fmt.Errorf("%w: 密码长度须为 8-72 字节", ErrInvalidParameter)
	}
	return nil
}

func hashPassword(password string) (string, error) {
	if err := validatePassword(password); err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// EnsureInitialAdmin creates the configured administrator once and never resets an existing password.
func EnsureInitialAdmin(ctx context.Context, users *repository.UserRepository, rawEmail, password string) error {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return fmt.Errorf("invalid administrator email: %w", err)
	}
	if err = validatePassword(password); err != nil {
		return fmt.Errorf("invalid administrator initial password: %w", err)
	}
	if _, err = users.GetByEmail(ctx, email); err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("query initial administrator: %w", err)
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return err
	}
	admin := &model.User{
		Nickname:     "系统管理员",
		Email:        &email,
		PasswordHash: passwordHash,
		Role:         model.RoleAdmin,
		Status:       model.UserStatusEnabled,
	}
	if err = users.Create(ctx, admin); err != nil {
		// Another process may have initialized the same unique email concurrently.
		if _, lookupErr := users.GetByEmail(ctx, email); lookupErr == nil {
			return nil
		}
		return fmt.Errorf("create initial administrator: %w", err)
	}
	return nil
}

func (s *AuthService) EmailLogin(ctx context.Context, rawEmail, password string) (*AuthResult, error) {
	email, err := normalizeEmail(rawEmail)
	if err != nil {
		return nil, err
	}
	if err = validatePassword(password); err != nil {
		return nil, err
	}
	user, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: 账号不存在，请联系管理员创建", ErrUnauthorized)
	}
	if err != nil {
		return nil, repositoryError(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, fmt.Errorf("%w: 邮箱或密码错误", ErrUnauthorized)
	}
	if user.Status != model.UserStatusEnabled {
		return nil, fmt.Errorf("%w: 账号已被禁用", ErrForbidden)
	}
	return s.resultForUser(user)
}

func (s *AuthService) SendSMS(ctx context.Context, phone string) (int, error) {
	if !phonePattern.MatchString(phone) {
		return 0, fmt.Errorf("%w: 手机号格式不正确", ErrInvalidParameter)
	}
	resendKey := "sms:resend:" + phone
	allowed, err := s.redis.SetNX(ctx, resendKey, 1, smsResendWindow).Result()
	if err != nil {
		return 0, fmt.Errorf("set sms resend limit: %w", err)
	}
	if !allowed {
		return 0, ErrRateLimited
	}
	code := s.debugCode
	if code == "" {
		code, err = randomSMSCode()
		if err != nil {
			_ = s.redis.Del(ctx, resendKey).Err()
			return 0, err
		}
	}
	if err = s.redis.Set(ctx, "sms:"+phone, code, smsCodeTTL).Err(); err != nil {
		_ = s.redis.Del(ctx, resendKey).Err()
		return 0, fmt.Errorf("store sms code: %w", err)
	}
	if err = s.smsSender.Send(ctx, phone, code); err != nil {
		_ = s.redis.Del(ctx, "sms:"+phone, resendKey).Err()
		return 0, fmt.Errorf("%w: %v", ErrExternal, err)
	}
	return int(smsResendWindow.Seconds()), nil
}

func randomSMSCode() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("generate sms code: %w", err)
	}
	return fmt.Sprintf("%06d", number.Int64()), nil
}

func (s *AuthService) SMSLogin(ctx context.Context, phone, code string) (*AuthResult, error) {
	if !phonePattern.MatchString(phone) || len(code) != 6 {
		return nil, fmt.Errorf("%w: 手机号或验证码格式不正确", ErrInvalidParameter)
	}
	key := "sms:" + phone
	storedCode, err := s.redis.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("%w: 验证码已过期或无效", ErrUnauthorized)
	}
	if err != nil {
		return nil, fmt.Errorf("read sms code: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(storedCode), []byte(code)) != 1 {
		return nil, fmt.Errorf("%w: 验证码错误", ErrUnauthorized)
	}
	if err = s.redis.Del(ctx, key).Err(); err != nil {
		return nil, fmt.Errorf("consume sms code: %w", err)
	}

	user, err := s.users.GetByPhone(ctx, phone)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: 账号不存在，请联系管理员创建", ErrUnauthorized)
	}
	if err != nil {
		return nil, repositoryError(err)
	}
	if user.Status != model.UserStatusEnabled {
		return nil, fmt.Errorf("%w: 账号已被禁用", ErrForbidden)
	}
	return s.resultForUser(user)
}

func (s *AuthService) WeChatLogin(ctx context.Context, code, platform string) (*AuthResult, error) {
	if strings.TrimSpace(code) == "" {
		return nil, fmt.Errorf("%w: code 不能为空", ErrInvalidParameter)
	}
	switch platform {
	case "mp-weixin", "h5", "app":
	default:
		return nil, fmt.Errorf("%w: platform 仅支持 mp-weixin/h5/app", ErrInvalidParameter)
	}
	identity, err := s.codeToSession(ctx, code)
	if err != nil {
		return nil, err
	}
	user, err := s.users.GetByWeChatOpenID(ctx, identity.OpenID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: 账号不存在，请联系管理员创建", ErrUnauthorized)
	}
	if err != nil {
		return nil, repositoryError(err)
	}
	if user.Status != model.UserStatusEnabled {
		return nil, fmt.Errorf("%w: 账号已被禁用", ErrForbidden)
	}
	return s.resultForUser(user)
}

type weChatIdentity struct {
	OpenID  string
	UnionID *string
}

func (s *AuthService) codeToSession(ctx context.Context, code string) (*weChatIdentity, error) {
	if s.weChat.Mock {
		return &weChatIdentity{OpenID: code}, nil
	}
	if s.weChat.AppID == "" || s.weChat.Secret == "" {
		return nil, fmt.Errorf("%w: 微信 appid/secret 未配置", ErrExternal)
	}
	query := url.Values{}
	query.Set("appid", s.weChat.AppID)
	query.Set("secret", s.weChat.Secret)
	query.Set("js_code", code)
	query.Set("grant_type", "authorization_code")
	endpoint := "https://api.weixin.qq.com/sns/jscode2session?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: 微信 code2session 调用失败", ErrExternal)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: 微信 code2session 返回 %s", ErrExternal, resp.Status)
	}
	var result struct {
		OpenID       string `json:"openid"`
		UnionID      string `json:"unionid"`
		ErrorCode    int    `json:"errcode"`
		ErrorMessage string `json:"errmsg"`
	}
	if err = json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&result); err != nil {
		return nil, fmt.Errorf("%w: 微信 code2session 响应解析失败", ErrExternal)
	}
	if result.ErrorCode != 0 || result.OpenID == "" {
		return nil, fmt.Errorf("%w: 微信登录失败 (%d): %s", ErrExternal, result.ErrorCode, result.ErrorMessage)
	}
	identity := &weChatIdentity{OpenID: result.OpenID}
	if result.UnionID != "" {
		identity.UnionID = &result.UnionID
	}
	return identity, nil
}

func (s *AuthService) resultForUser(user *model.User) (*AuthResult, error) {
	if user.Status != model.UserStatusEnabled {
		return nil, fmt.Errorf("%w: 用户已被禁用", ErrForbidden)
	}
	token, err := s.jwt.Generate(user.ID, user.Role, user.TokenVersion)
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.jwt.GenerateRefresh(user.ID, user.Role, user.TokenVersion)
	if err != nil {
		return nil, err
	}
	return &AuthResult{Token: token, RefreshToken: refreshToken, User: *user}, nil
}
