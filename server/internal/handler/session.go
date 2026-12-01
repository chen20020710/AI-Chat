package handler

import (
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type SessionHandler struct {
	sessions *service.SessionService
}

func NewSessionHandler(sessions *service.SessionService) *SessionHandler {
	return &SessionHandler{sessions: sessions}
}

func (h *SessionHandler) List(c *gin.Context) {
	page, ok := queryInt(c, "page", 1)
	if !ok {
		response.BadRequest(c, "page 格式不正确")
		return
	}
	pageSize, ok := queryInt(c, "pageSize", 50)
	if !ok {
		response.BadRequest(c, "pageSize 格式不正确")
		return
	}
	sessions, total, err := h.sessions.List(c.Request.Context(), currentUserID(c), c.Query("keyword"), c.Query("agentId"), page, pageSize)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"list": sessions, "total": total})
}

func (h *SessionHandler) Create(c *gin.Context) {
	var request struct {
		AgentID string `json:"agentId"`
		Title   string `json:"title"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	session, err := h.sessions.Create(c.Request.Context(), currentUserID(c), request.AgentID, request.Title)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, session)
}

func (h *SessionHandler) Update(c *gin.Context) {
	var request struct {
		Title string `json:"title"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	session, err := h.sessions.UpdateTitle(c.Request.Context(), currentUserID(c), c.Param("id"), request.Title)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, session)
}

func (h *SessionHandler) Delete(c *gin.Context) {
	if err := h.sessions.Delete(c.Request.Context(), currentUserID(c), c.Param("id")); err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *SessionHandler) Messages(c *gin.Context) {
	messages, err := h.sessions.Messages(c.Request.Context(), currentUserID(c), c.Param("id"))
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"list": messages})
}
