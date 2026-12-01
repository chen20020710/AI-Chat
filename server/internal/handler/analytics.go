package handler

import (
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/service"
	"github.com/gin-gonic/gin"
)

type AnalyticsHandler struct {
	analytics *service.AnalyticsService
}

func NewAnalyticsHandler(analytics *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics}
}

func (h *AnalyticsHandler) GetOverview(c *gin.Context) {
	days, ok := queryInt(c, "days", 7)
	if !ok {
		response.BadRequest(c, "days 格式不正确")
		return
	}
	overview, err := h.analytics.Overview(c.Request.Context(), days)
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, overview)
}

func (h *AnalyticsHandler) GetEvents(c *gin.Context) {
	days, ok := queryInt(c, "days", 7)
	if !ok {
		response.BadRequest(c, "days 格式不正确")
		return
	}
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
	events, err := h.analytics.Events(c.Request.Context(), service.EventQuery{
		UserID:   c.Query("userId"),
		Module:   c.Query("module"),
		Days:     days,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		handleError(c, err)
		return
	}
	response.OK(c, events)
}
