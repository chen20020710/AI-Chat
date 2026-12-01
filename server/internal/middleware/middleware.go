package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"ai-chat-server/internal/model"
	jwtpkg "ai-chat-server/internal/pkg/jwt"
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	UserIDKey = "userId"
	RoleKey   = "role"
)

func Auth(users *repository.UserRepository, tokens *jwtpkg.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			response.Unauthorized(c, "token 缺失或格式不正确")
			return
		}
		claims, err := tokens.ParseAccess(parts[1])
		if err != nil {
			response.Unauthorized(c, "token 无效或已过期")
			return
		}
		user, err := users.GetByID(c.Request.Context(), claims.UserID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.Unauthorized(c, "token 对应的用户不存在")
			} else {
				response.Internal(c, "用户鉴权失败")
			}
			return
		}
		if user.Status != model.UserStatusEnabled {
			response.Unauthorized(c, "用户已被禁用")
			return
		}
		if claims.TokenVersion == 0 || claims.TokenVersion != user.TokenVersion {
			response.Unauthorized(c, "token 已失效，请重新登录")
			return
		}
		c.Set(UserIDKey, user.ID)
		c.Set(RoleKey, user.Role)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(RoleKey)
		if !exists || role != model.RoleAdmin {
			response.Forbidden(c, "仅管理员可访问")
			return
		}
		c.Next()
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Writer.Header()
		header.Set("Access-Control-Allow-Origin", "*")
		header.Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		header.Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Requested-With")
		header.Set("Access-Control-Expose-Headers", "X-Accel-Buffering")
		header.Set("Access-Control-Max-Age", "43200")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

var chatRateLimitScript = redis.NewScript(`
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
redis.call("ZREMRANGEBYSCORE", KEYS[1], "-inf", now - window)
local count = redis.call("ZCARD", KEYS[1])
if count >= limit then
  redis.call("PEXPIRE", KEYS[1], window)
  return 0
end
redis.call("ZADD", KEYS[1], now, ARGV[4])
redis.call("PEXPIRE", KEYS[1], window)
return 1
`)

func ChatRateLimit(client *redis.Client, limit int) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get(UserIDKey)
		userID, ok := value.(string)
		if !exists || !ok || userID == "" {
			response.Unauthorized(c, "用户鉴权信息缺失")
			return
		}
		now := time.Now()
		window := time.Minute
		member := strconv.FormatInt(now.UnixMilli(), 10) + ":" + uuid.NewString()
		allowed, err := chatRateLimitScript.Run(
			c.Request.Context(),
			client,
			[]string{"rate:chat:" + userID},
			now.UnixMilli(),
			window.Milliseconds(),
			limit,
			member,
		).Int()
		if err != nil {
			response.Internal(c, "限流服务不可用")
			return
		}
		if allowed != 1 {
			c.Header("Retry-After", "60")
			response.Error(c, http.StatusTooManyRequests, response.CodeTooMany, "聊天请求过于频繁，请稍后重试")
			return
		}
		c.Next()
	}
}

type EventRecorder interface {
	Record(ctx context.Context, event *model.RequestEvent) error
}

func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	return accessLog(logger, nil)
}

// AccessLogWithRecorder keeps the original stdout log and additionally records
// authenticated API metadata after the business handler has finished.
func AccessLogWithRecorder(recorder EventRecorder) gin.HandlerFunc {
	return accessLog(slog.Default(), recorder)
}

func accessLog(logger *slog.Logger, recorder EventRecorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		duration := time.Since(started)
		logger.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration", duration.String(),
			"clientIp", c.ClientIP(),
		)
		if recorder == nil {
			return
		}
		route := c.FullPath()
		if route != "/api/v1" && !strings.HasPrefix(route, "/api/v1/") {
			return
		}
		value, exists := c.Get(UserIDKey)
		userID, ok := value.(string)
		if !exists || !ok || strings.TrimSpace(userID) == "" {
			return
		}
		module, action := requestEventMetadata(route, c.Request.Method)
		event := &model.RequestEvent{
			Kind:       model.EventKindHTTP,
			UserID:     &userID,
			Module:     module,
			Action:     action,
			Route:      route,
			Method:     c.Request.Method,
			StatusCode: c.Writer.Status(),
			DurationMs: duration.Milliseconds(),
		}
		recordCtx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 5*time.Second)
		defer cancel()
		if err := recorder.Record(recordCtx, event); err != nil {
			logger.Error("record http event failed", "route", route, "error", err)
		}
	}
}

func requestEventMetadata(route, method string) (string, string) {
	trimmed := strings.Trim(strings.TrimPrefix(route, "/api/v1"), "/")
	segments := make([]string, 0)
	for _, segment := range strings.Split(trimmed, "/") {
		if segment != "" && segment != "admin" {
			segments = append(segments, segment)
		}
	}
	if len(segments) == 0 {
		return "other", strings.ToLower(method)
	}
	if len(segments) >= 2 && segments[0] == "user" && segments[1] == "profile" {
		if method == http.MethodGet {
			return "profile", "detail"
		}
		return "profile", "update"
	}
	if segments[0] == "overview" || segments[0] == "events" {
		return "analytics", segments[0]
	}

	modules := map[string]string{
		"chat":     "chat",
		"sessions": "session",
		"agents":   "agent",
		"models":   "model",
		"tools":    "tool",
		"users":    "user",
	}
	module, ok := modules[segments[0]]
	if !ok {
		module = "other"
	}
	if module == "chat" && method == http.MethodPost {
		return module, "completion"
	}

	var action string
	switch method {
	case http.MethodGet:
		action = "list"
		if strings.HasPrefix(segments[len(segments)-1], ":") {
			action = "detail"
		}
	case http.MethodPost:
		action = "create"
	case http.MethodPut, http.MethodPatch:
		action = "update"
	case http.MethodDelete:
		action = "delete"
	default:
		action = strings.ToLower(method)
	}
	if len(segments) > 1 {
		last := segments[len(segments)-1]
		if !strings.HasPrefix(last, ":") && last != segments[0] {
			action = last + "." + action
		}
	}
	return module, action
}

func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("http panic", "error", recovered, "stack", string(debug.Stack()))
				if c.Writer.Written() {
					c.Abort()
					return
				}
				response.Internal(c, "服务器内部错误")
			}
		}()
		c.Next()
	}
}
