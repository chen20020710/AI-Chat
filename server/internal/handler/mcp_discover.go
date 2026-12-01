package handler

import (
	"log/slog"

	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

// MCPDiscoverHandler exposes an introspection API that connects to an
// MCP tool plugin's declared servers and enumerates each server's tools.
type MCPDiscoverHandler struct {
	chat   *service.ChatService
	logger *slog.Logger
}

// NewMCPDiscoverHandler constructs a MCPDiscoverHandler.
func NewMCPDiscoverHandler(chat *service.ChatService, logger *slog.Logger) *MCPDiscoverHandler {
	return &MCPDiscoverHandler{chat: chat, logger: logger}
}

type mcpDiscoverRequest struct {
	ToolPluginID string `json:"toolPluginId"`
}

// Discover handles POST /api/v1/tools/mcp-discover.
//
// Request body:
//
//	{ "toolPluginId": string }
//
// Response data is a single MCPDiscoverResult describing the plugin and
// every server it declares, with per-server errors isolated from each other.
func (h *MCPDiscoverHandler) Discover(c *gin.Context) {
	var req mcpDiscoverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}

	result, err := h.chat.DiscoverMCPTools(c.Request.Context(), req.ToolPluginID)
	if err != nil {
		handleError(c, err)
		return
	}

	response.OK(c, result)
}
