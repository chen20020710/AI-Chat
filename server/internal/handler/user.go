package handler

import (
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users *service.UserService
}

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) Profile(c *gin.Context) {
	user, err := h.users.Profile(c.Request.Context(), currentUserID(c))
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	var request struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	user, err := h.users.UpdateProfile(c.Request.Context(), currentUserID(c), request.Nickname, request.Avatar)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, user)
}
