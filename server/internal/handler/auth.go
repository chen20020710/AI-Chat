package handler

import (
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) EmailLogin(c *gin.Context) {
	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	result, err := h.auth.EmailLogin(c.Request.Context(), request.Email, request.Password)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *AuthHandler) SendSMS(c *gin.Context) {
	var request struct {
		Phone string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	expire, err := h.auth.SendSMS(c.Request.Context(), request.Phone)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"expire": expire})
}

func (h *AuthHandler) SMSLogin(c *gin.Context) {
	var request struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	result, err := h.auth.SMSLogin(c.Request.Context(), request.Phone, request.Code)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *AuthHandler) WeChatLogin(c *gin.Context) {
	var request struct {
		Code     string `json:"code"`
		Platform string `json:"platform"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	result, err := h.auth.WeChatLogin(c.Request.Context(), request.Code, request.Platform)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, result)
}
