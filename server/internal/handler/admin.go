package handler

import (
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	admin *service.AdminService
}

func NewAdminHandler(admin *service.AdminService) *AdminHandler {
	return &AdminHandler{admin: admin}
}

func (h *AdminHandler) ListModels(c *gin.Context) {
	models, err := h.admin.ListModels(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"list": models})
}

func (h *AdminHandler) CreateModel(c *gin.Context) {
	var input service.ModelInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	config, err := h.admin.CreateModel(c.Request.Context(), input)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, config)
}

func (h *AdminHandler) UpdateModel(c *gin.Context) {
	var input service.ModelInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	config, err := h.admin.UpdateModel(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, config)
}

func (h *AdminHandler) DeleteModel(c *gin.Context) {
	if err := h.admin.DeleteModel(c.Request.Context(), c.Param("id")); err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *AdminHandler) ListTools(c *gin.Context) {
	tools, err := h.admin.ListTools(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"list": tools})
}

func (h *AdminHandler) CreateTool(c *gin.Context) {
	var input service.ToolInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	tool, err := h.admin.CreateTool(c.Request.Context(), input)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, tool)
}

func (h *AdminHandler) UpdateTool(c *gin.Context) {
	var input service.ToolInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	tool, err := h.admin.UpdateTool(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, tool)
}

func (h *AdminHandler) DeleteTool(c *gin.Context) {
	if err := h.admin.DeleteTool(c.Request.Context(), c.Param("id")); err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	page, ok := queryInt(c, "page", 1)
	if !ok {
		response.BadRequest(c, "page 格式不正确")
		return
	}
	pageSize, ok := queryInt(c, "pageSize", 20)
	if !ok {
		response.BadRequest(c, "pageSize 格式不正确")
		return
	}
	users, total, err := h.admin.ListUsers(c.Request.Context(), c.Query("keyword"), page, pageSize)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, gin.H{"list": users, "total": total})
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var request service.CreateUserInput
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	user, err := h.admin.CreateUser(c.Request.Context(), request)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	var request struct {
		Role   *string `json:"role"`
		Status *int    `json:"status"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	user, err := h.admin.UpdateUser(c.Request.Context(), currentUserID(c), c.Param("id"), request.Role, request.Status)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *AdminHandler) UpdateUserPassword(c *gin.Context) {
	var request struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "请求体格式不正确")
		return
	}
	user, err := h.admin.UpdateUserPassword(c.Request.Context(), currentUserID(c), c.Param("id"), request.Password)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	if err := h.admin.DeleteUser(c.Request.Context(), currentUserID(c), c.Param("id")); err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *AdminHandler) Stats(c *gin.Context) {
	stats, err := h.admin.Stats(c.Request.Context())
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, stats)
}
