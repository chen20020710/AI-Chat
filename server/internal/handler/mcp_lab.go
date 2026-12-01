package handler

import (
	"log/slog"

	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type MCPLabHandler struct {
	chat   *service.ChatService
	logger *slog.Logger
}

func NewMCPLabHandler(chat *service.ChatService, logger *slog.Logger) *MCPLabHandler {
	return &MCPLabHandler{chat: chat, logger: logger}
}

type mcpDispatchRequest struct {
	ToolPluginID string         `json:"toolPluginId"`
	ToolName     string         `json:"toolName"`
	ToolArgKey   string         `json:"toolArgKey,omitempty"`
	Content      string         `json:"content,omitempty"`
	Args         map[string]any `json:"args,omitempty"`
}

func (h *MCPLabHandler) Dispatch(c *gin.Context) {
	var req mcpDispatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}

	result, err := h.chat.DispatchMCP(c.Request.Context(), req.ToolPluginID, req.ToolName, req.ToolArgKey, req.Content, req.Args)
	if err != nil {
		handleError(c, err)
		return
	}

	response.OK(c, result)
}
