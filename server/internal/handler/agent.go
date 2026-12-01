package handler

import (
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type AgentHandler struct {
	agents *service.AgentService
}

func NewAgentHandler(agents *service.AgentService) *AgentHandler {
	return &AgentHandler{agents: agents}
}

func (h *AgentHandler) List(c *gin.Context) {
	agents, err := h.agents.ListEnabled(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"list": agents})
}

func (h *AgentHandler) AdminList(c *gin.Context) {
	agents, err := h.agents.ListAll(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"list": agents})
}

func (h *AgentHandler) Create(c *gin.Context) {
	var input service.AgentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	agent, err := h.agents.Create(c.Request.Context(), input)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, agent)
}

func (h *AgentHandler) Update(c *gin.Context) {
	var input service.AgentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	agent, err := h.agents.Update(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, agent)
}

func (h *AgentHandler) Delete(c *gin.Context) {
	if err := h.agents.Delete(c.Request.Context(), c.Param("id")); err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, nil)
}
