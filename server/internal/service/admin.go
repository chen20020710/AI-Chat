package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
	"gorm.io/gorm"
)

type ModelInput struct {
	Name        string  `json:"name"`
	Provider    string  `json:"provider"`
	BaseURL     string  `json:"baseUrl"`
	APIKey      string  `json:"apiKey"`
	Model       string  `json:"model"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"maxTokens"`
	Enabled     *bool   `json:"enabled"`
}

type ToolInput struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        string         `json:"type"`
	Config      map[string]any `json:"config"`
	Enabled     *bool          `json:"enabled"`
}

type Stats struct {
	UserCount    int64 `json:"userCount"`
	SessionCount int64 `json:"sessionCount"`
	MessageCount int64 `json:"messageCount"`
	ModelCount   int64 `json:"modelCount"`
}

type UserEventAnonymizer func(ctx context.Context, tx *gorm.DB, userID string) error

type AdminService struct {
	users           *repository.UserRepository
	sessions        *repository.SessionRepository
	messages        *repository.MessageRepository
	models          *repository.ModelRepository
	tools           *repository.ToolRepository
	agents          *AgentService
	eventAnonymizer UserEventAnonymizer
}

func NewAdminService(
	users *repository.UserRepository,
	sessions *repository.SessionRepository,
	messages *repository.MessageRepository,
	models *repository.ModelRepository,
	tools *repository.ToolRepository,
	agents *AgentService,
) *AdminService {
	return &AdminService{users: users, sessions: sessions, messages: messages, models: models, tools: tools, agents: agents}
}

// SetEventAnonymizer registers the optional request-event anonymization hook used by user deletion.
func (s *AdminService) SetEventAnonymizer(anonymizer UserEventAnonymizer) {
	s.eventAnonymizer = anonymizer
}

func (s *AdminService) ListModels(ctx context.Context) ([]model.ModelConfig, error) {
	return s.models.ListAll(ctx)
}

func (s *AdminService) CreateModel(ctx context.Context, input ModelInput) (*model.ModelConfig, error) {
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	config := &model.ModelConfig{
		Name:        strings.TrimSpace(input.Name),
		Provider:    strings.TrimSpace(input.Provider),
		BaseURL:     strings.TrimRight(strings.TrimSpace(input.BaseURL), "/"),
		APIKey:      strings.TrimSpace(input.APIKey),
		Model:       strings.TrimSpace(input.Model),
		Temperature: input.Temperature,
		MaxTokens:   input.MaxTokens,
		Enabled:     enabled,
	}
	applyModelDefaults(config)
	if err := validateModel(config); err != nil {
		return nil, err
	}
	if err := s.models.Create(ctx, config); err != nil {
		return nil, err
	}
	return config, nil
}

func (s *AdminService) UpdateModel(ctx context.Context, id string, input ModelInput) (*model.ModelConfig, error) {
	config, err := s.models.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err)
	}
	config.Name = strings.TrimSpace(input.Name)
	config.Provider = strings.TrimSpace(input.Provider)
	config.BaseURL = strings.TrimRight(strings.TrimSpace(input.BaseURL), "/")
	config.APIKey = strings.TrimSpace(input.APIKey)
	config.Model = strings.TrimSpace(input.Model)
	config.Temperature = input.Temperature
	config.MaxTokens = input.MaxTokens
	if input.Enabled != nil {
		config.Enabled = *input.Enabled
	}
	applyModelDefaults(config)
	if err = validateModel(config); err != nil {
		return nil, err
	}
	if err = s.models.Update(ctx, config); err != nil {
		return nil, err
	}
	s.agents.InvalidateModel(ctx, id)
	return config, nil
}

func (s *AdminService) DeleteModel(ctx context.Context, id string) error {
	if _, err := s.models.GetByID(ctx, id); err != nil {
		return repositoryError(err)
	}
	if err := s.models.Delete(ctx, id); err != nil {
		return err
	}
	s.agents.InvalidateModel(ctx, id)
	return nil
}

func applyModelDefaults(config *model.ModelConfig) {
	if config.MaxTokens == 0 {
		config.MaxTokens = 4096
	}
}

func validateModel(config *model.ModelConfig) error {
	if config.Name == "" || config.Provider == "" || config.Model == "" {
		return fmt.Errorf("%w: name、provider、model 不能为空", ErrInvalidParameter)
	}
	if err := validateHTTPURL(config.BaseURL); err != nil {
		return err
	}
	if config.Temperature < 0 || config.Temperature > 1 {
		return fmt.Errorf("%w: temperature 须在 0-1 之间", ErrInvalidParameter)
	}
	if config.MaxTokens < 1 || config.MaxTokens > 1000000 {
		return fmt.Errorf("%w: maxTokens 须在 1-1000000 之间", ErrInvalidParameter)
	}
	return nil
}

func (s *AdminService) ListTools(ctx context.Context) ([]model.ToolPlugin, error) {
	return s.tools.ListAll(ctx)
}

func (s *AdminService) CreateTool(ctx context.Context, input ToolInput) (*model.ToolPlugin, error) {
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	tool := &model.ToolPlugin{
		Name:        strings.TrimSpace(input.Name),
		Description: strings.TrimSpace(input.Description),
		Type:        input.Type,
		Config:      input.Config,
		Enabled:     enabled,
	}
	if err := validateTool(tool); err != nil {
		return nil, err
	}
	if err := s.tools.Create(ctx, tool); err != nil {
		return nil, err
	}
	return tool, nil
}

func (s *AdminService) UpdateTool(ctx context.Context, id string, input ToolInput) (*model.ToolPlugin, error) {
	tool, err := s.tools.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err)
	}
	if input.Enabled != nil && !*input.Enabled && input.Name == "" && input.Description == "" && input.Type == "" && input.Config == nil {
		tool.Enabled = false
		if err = s.tools.Update(ctx, tool); err != nil {
			return nil, err
		}
		return tool, nil
	}
	tool.Name = strings.TrimSpace(input.Name)
	tool.Description = strings.TrimSpace(input.Description)
	tool.Type = input.Type
	tool.Config = input.Config
	if input.Enabled != nil {
		tool.Enabled = *input.Enabled
	}
	if err = validateTool(tool); err != nil {
		return nil, err
	}
	if err = s.tools.Update(ctx, tool); err != nil {
		return nil, err
	}
	return tool, nil
}

func (s *AdminService) DeleteTool(ctx context.Context, id string) error {
	if _, err := s.tools.GetByID(ctx, id); err != nil {
		return repositoryError(err)
	}
	return s.tools.Delete(ctx, id)
}

func validateTool(tool *model.ToolPlugin) error {
	if tool.Name == "" {
		return fmt.Errorf("%w: 工具名称不能为空", ErrInvalidParameter)
	}
	var err error
	switch tool.Type {
	case "function":
		_, err = parseFunctionTool(model.ToolPlugin{Config: tool.Config})
	case "mcp":
		err = validateMCPConfig(tool.Config)
	case "http":
		_, err = parseHTTPToolConfig(tool.Config)
	default:
		return fmt.Errorf("%w: 工具 type 仅支持 function/mcp/http", ErrInvalidParameter)
	}
	if err != nil {
		return fmt.Errorf("%w: 工具 config 无效（%v）", ErrInvalidParameter, err)
	}
	return nil
}

func (s *AdminService) ListUsers(ctx context.Context, keyword string, page, pageSize int) ([]model.User, int64, error) {
	page, pageSize = normalizePage(page, pageSize, 20)
	return s.users.List(ctx, strings.TrimSpace(keyword), page, pageSize)
}

// CreateUser 由管理员创建新用户
type CreateUserInput struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`   // admin / user，默认 user
	Status   *int   `json:"status"` // 0=禁用 1=启用，默认 1
}

func (s *AdminService) CreateUser(ctx context.Context, input CreateUserInput) (*model.User, error) {
	// nickname 校验
	nickname := strings.TrimSpace(input.Nickname)
	if nickname == "" || len(nickname) > 64 {
		return nil, fmt.Errorf("%w: 昵称长度须为 1-64 个字符", ErrInvalidParameter)
	}
	// role 校验
	role := strings.TrimSpace(input.Role)
	if role == "" {
		role = model.RoleUser
	}
	if role != model.RoleAdmin && role != model.RoleUser {
		return nil, fmt.Errorf("%w: role 仅支持 admin/user", ErrInvalidParameter)
	}
	status := 1
	if input.Status != nil {
		if *input.Status != 0 && *input.Status != 1 {
			return nil, fmt.Errorf("%w: status 仅支持 0/1", ErrInvalidParameter)
		}
		status = *input.Status
	}
	// email 归一化（可选）
	var emailPtr *string
	if strings.TrimSpace(input.Email) != "" {
		email, err := normalizeEmail(input.Email)
		if err != nil {
			return nil, err
		}
		emailPtr = &email
		// 唯一性
		if existing, err := s.users.GetByEmail(ctx, email); err == nil && existing != nil {
			return nil, fmt.Errorf("%w: 邮箱已被使用", ErrDuplicate)
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	// phone 归一化（可选）
	var phonePtr *string
	if strings.TrimSpace(input.Phone) != "" {
		phone := strings.TrimSpace(input.Phone)
		phonePtr = &phone
		if existing, err := s.users.GetByPhone(ctx, phone); err == nil && existing != nil {
			return nil, fmt.Errorf("%w: 手机号已被使用", ErrDuplicate)
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if emailPtr == nil && phonePtr == nil {
		return nil, fmt.Errorf("%w: 邮箱和手机号至少提供一项", ErrInvalidParameter)
	}
	// 密码
	if err := validatePassword(input.Password); err != nil {
		return nil, err
	}
	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		Nickname:     nickname,
		Email:        emailPtr,
		Phone:        phonePtr,
		PasswordHash: passwordHash,
		Role:         role,
		Status:       status,
	}
	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("%w: 邮箱或手机号已被使用", ErrDuplicate)
		}
		return nil, err
	}
	return user, nil
}

func (s *AdminService) UpdateUser(ctx context.Context, actorID, id string, role *string, status *int) (*model.User, error) {
	if actorID == "" {
		return nil, fmt.Errorf("%w: 操作者不能为空", ErrUnauthorized)
	}
	if role == nil && status == nil {
		return nil, fmt.Errorf("%w: role 和 status 至少提供一项", ErrInvalidParameter)
	}
	if role != nil && *role != model.RoleAdmin && *role != model.RoleUser {
		return nil, fmt.Errorf("%w: role 仅支持 admin/user", ErrInvalidParameter)
	}
	if status != nil && *status != model.UserStatusEnabled && *status != model.UserStatusDisabled {
		return nil, fmt.Errorf("%w: status 仅支持 0/1", ErrInvalidParameter)
	}
	var updated *model.User
	err := s.users.Transaction(ctx, func(tx *gorm.DB) error {
		users := repository.NewUserRepository(tx)
		admins, err := users.LockAdmins(ctx)
		if err != nil {
			return err
		}
		target, err := users.GetByIDForUpdate(ctx, id)
		if err != nil {
			return repositoryError(err)
		}
		if actorID == id {
			if role != nil && *role != model.RoleAdmin {
				return fmt.Errorf("%w: 不能降低自己的管理员角色", ErrForbidden)
			}
			if status != nil && *status != model.UserStatusEnabled {
				return fmt.Errorf("%w: 不能禁用自己", ErrForbidden)
			}
		}
		nextRole := target.Role
		if role != nil {
			nextRole = *role
		}
		nextStatus := target.Status
		if status != nil {
			nextStatus = *status
		}
		if target.Role == model.RoleAdmin || nextRole == model.RoleAdmin {
			remaining := enabledAdminCount(admins)
			if isEnabledAdmin(target.Role, target.Status) {
				remaining--
			}
			if isEnabledAdmin(nextRole, nextStatus) {
				remaining++
			}
			if remaining < 1 {
				return fmt.Errorf("%w: 至少保留一名启用管理员", ErrConflict)
			}
		}
		if err = users.UpdateRoleStatus(ctx, id, role, status); err != nil {
			return err
		}
		target.Role = nextRole
		target.Status = nextStatus
		updated = target
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *AdminService) UpdateUserPassword(ctx context.Context, actorID, id, password string) (*model.User, error) {
	if actorID == "" {
		return nil, fmt.Errorf("%w: 操作者不能为空", ErrUnauthorized)
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}
	if err = s.users.UpdatePassword(ctx, id, passwordHash); err != nil {
		return nil, repositoryError(err)
	}
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err)
	}
	return user, nil
}

func (s *AdminService) DeleteUser(ctx context.Context, actorID, id string) error {
	if actorID == "" {
		return fmt.Errorf("%w: 操作者不能为空", ErrUnauthorized)
	}
	if actorID == id {
		return fmt.Errorf("%w: 不能删除自己", ErrForbidden)
	}
	return s.users.Transaction(ctx, func(tx *gorm.DB) error {
		users := repository.NewUserRepository(tx)
		admins, err := users.LockAdmins(ctx)
		if err != nil {
			return err
		}
		target, err := users.GetByIDForUpdate(ctx, id)
		if err != nil {
			return repositoryError(err)
		}
		if target.Role == model.RoleAdmin {
			remaining := enabledAdminCount(admins)
			if isEnabledAdmin(target.Role, target.Status) {
				remaining--
			}
			if remaining < 1 {
				return fmt.Errorf("%w: 至少保留一名启用管理员", ErrConflict)
			}
		}
		if err = repository.NewMessageRepository(tx).DeleteByUserID(ctx, id); err != nil {
			return err
		}
		if err = repository.NewSessionRepository(tx).DeleteByUserID(ctx, id); err != nil {
			return err
		}
		if s.eventAnonymizer != nil {
			if err = s.eventAnonymizer(ctx, tx, id); err != nil {
				return fmt.Errorf("anonymize user events: %w", err)
			}
		}
		if err = users.Delete(ctx, id); err != nil {
			return repositoryError(err)
		}
		return nil
	})
}

func enabledAdminCount(admins []model.User) int {
	count := 0
	for _, admin := range admins {
		if isEnabledAdmin(admin.Role, admin.Status) {
			count++
		}
	}
	return count
}

func isEnabledAdmin(role string, status int) bool {
	return role == model.RoleAdmin && status == model.UserStatusEnabled
}

func (s *AdminService) Stats(ctx context.Context) (*Stats, error) {
	userCount, err := s.users.Count(ctx)
	if err != nil {
		return nil, err
	}
	sessionCount, err := s.sessions.Count(ctx)
	if err != nil {
		return nil, err
	}
	messageCount, err := s.messages.Count(ctx)
	if err != nil {
		return nil, err
	}
	modelCount, err := s.models.Count(ctx)
	if err != nil {
		return nil, err
	}
	return &Stats{UserCount: userCount, SessionCount: sessionCount, MessageCount: messageCount, ModelCount: modelCount}, nil
}
