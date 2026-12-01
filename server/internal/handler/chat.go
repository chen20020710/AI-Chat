package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/pkg/sse"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chat   *service.ChatService
	logger *slog.Logger
}

func NewChatHandler(chat *service.ChatService, logger *slog.Logger) *ChatHandler {
	return &ChatHandler{chat: chat, logger: logger}
}

func (h *ChatHandler) Completions(c *gin.Context) {
	var request service.ChatRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	prepared, err := h.chat.Prepare(c.Request.Context(), currentUserID(c), request)
	if err != nil {
		handleError(c, err)
		return
	}
	writer, err := sse.NewWriter(c.Writer)
	if err != nil {
		handleError(c, err)
		return
	}
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Flush()
	err = h.chat.Stream(c.Request.Context(), prepared, writer.Write)
	if err != nil && !service.IsRequestCanceled(c.Request.Context(), err) {
		h.logger.Error("chat stream failed", "sessionId", request.SessionID, "error", err)
		message := "对话生成失败，请稍后重试"
		if errors.Is(err, service.ErrInvalidParameter) || errors.Is(err, service.ErrEmptyModelResponse) {
			message = err.Error()
		}
		_ = writer.Write(sse.Event{Type: "error", Message: message})
	}
}
