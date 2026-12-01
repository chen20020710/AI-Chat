package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"ai-chat-server/internal/middleware"
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

func currentUserID(c *gin.Context) string {
	value, _ := c.Get(middleware.UserIDKey)
	userID, _ := value.(string)
	return userID
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidParameter):
		message := strings.TrimPrefix(err.Error(), service.ErrInvalidParameter.Error()+": ")
		response.BadRequest(c, message)
	case errors.Is(err, service.ErrUnauthorized):
		response.Unauthorized(c, "登录状态无效")
	case errors.Is(err, service.ErrForbidden):
		message := strings.TrimPrefix(err.Error(), service.ErrForbidden.Error()+": ")
		response.Forbidden(c, message)
	case errors.Is(err, service.ErrNotFound):
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "资源不存在")
	case errors.Is(err, service.ErrConflict):
		message := strings.TrimPrefix(err.Error(), service.ErrConflict.Error()+": ")
		response.Error(c, http.StatusConflict, response.CodeConflict, message)
	case errors.Is(err, service.ErrRateLimited):
		response.Error(c, http.StatusTooManyRequests, response.CodeTooMany, "操作过于频繁，请稍后重试")
	case errors.Is(err, service.ErrExternal):
		response.Error(c, http.StatusBadGateway, response.CodeError, "上游服务不可用")
	default:
		slog.Error("request failed", "path", c.Request.URL.Path, "error", err)
		response.Internal(c, "服务器内部错误")
	}
}

func queryInt(c *gin.Context, key string, defaultValue int) (int, bool) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return defaultValue, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	return value, true
}
