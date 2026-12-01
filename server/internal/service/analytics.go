package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
)

const analyticsTimeZone = "Asia/Shanghai"

type AnalyticsReader interface {
	Overview(ctx context.Context, start, end time.Time) (*repository.OverviewAggregate, error)
	Events(ctx context.Context, filter repository.EventFilter) ([]model.RequestEvent, int64, error)
}

type TokenSummary struct {
	PromptTokens       int64 `json:"promptTokens"`
	CompletionTokens   int64 `json:"completionTokens"`
	TotalTokens        int64 `json:"totalTokens"`
	ReportedRequests   int64 `json:"reportedRequests"`
	UnreportedRequests int64 `json:"unreportedRequests"`
}

type TokenTrendPoint struct {
	Date             string `json:"date"`
	PromptTokens     int64  `json:"promptTokens"`
	CompletionTokens int64  `json:"completionTokens"`
	TotalTokens      int64  `json:"totalTokens"`
}

type ActivityTrendPoint struct {
	Date         string `json:"date"`
	ActiveUsers  int64  `json:"activeUsers"`
	RequestCount int64  `json:"requestCount"`
}

type ModuleStat struct {
	Module string `json:"module"`
	Label  string `json:"label"`
	Count  int64  `json:"count"`
}

type AnalyticsOverview struct {
	Days          int                  `json:"days"`
	TokenSummary  TokenSummary         `json:"tokenSummary"`
	TokenTrend    []TokenTrendPoint    `json:"tokenTrend"`
	ActivityTrend []ActivityTrendPoint `json:"activityTrend"`
	ModuleStats   []ModuleStat         `json:"moduleStats"`
}

type EventQuery struct {
	UserID   string
	Module   string
	Days     int
	Page     int
	PageSize int
}

type EventPage struct {
	List     []model.RequestEvent `json:"list"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
}

type AnalyticsService struct {
	events   AnalyticsReader
	location *time.Location
	now      func() time.Time
}

func NewAnalyticsService(events AnalyticsReader) *AnalyticsService {
	location, err := time.LoadLocation(analyticsTimeZone)
	if err != nil {
		location = time.FixedZone(analyticsTimeZone, 8*60*60)
	}
	return &AnalyticsService{events: events, location: location, now: time.Now}
}

func (s *AnalyticsService) Overview(ctx context.Context, days int) (*AnalyticsOverview, error) {
	if days != 7 && days != 30 {
		return nil, fmt.Errorf("%w: days 仅支持 7 或 30", ErrInvalidParameter)
	}
	start, end, dates := analyticsDateRange(s.now(), s.location, days)
	aggregate, err := s.events.Overview(ctx, start, end)
	if err != nil {
		return nil, err
	}
	overview := &AnalyticsOverview{
		Days: days,
		TokenSummary: TokenSummary{
			PromptTokens:       aggregate.TokenSummary.PromptTokens,
			CompletionTokens:   aggregate.TokenSummary.CompletionTokens,
			TotalTokens:        aggregate.TokenSummary.TotalTokens,
			ReportedRequests:   aggregate.TokenSummary.ReportedRequests,
			UnreportedRequests: aggregate.TokenSummary.UnreportedRequests,
		},
		TokenTrend:    make([]TokenTrendPoint, 0, days),
		ActivityTrend: make([]ActivityTrendPoint, 0, days),
		ModuleStats:   make([]ModuleStat, 0, len(aggregate.ModuleStats)),
	}
	tokenByDate := make(map[string]repository.TokenTrendAggregate, len(aggregate.TokenTrend))
	for _, point := range aggregate.TokenTrend {
		tokenByDate[point.Date] = point
	}
	activityByDate := make(map[string]repository.ActivityTrendAggregate, len(aggregate.ActivityTrend))
	for _, point := range aggregate.ActivityTrend {
		activityByDate[point.Date] = point
	}
	for _, date := range dates {
		token := tokenByDate[date]
		overview.TokenTrend = append(overview.TokenTrend, TokenTrendPoint{
			Date:             date,
			PromptTokens:     token.PromptTokens,
			CompletionTokens: token.CompletionTokens,
			TotalTokens:      token.TotalTokens,
		})
		activity := activityByDate[date]
		overview.ActivityTrend = append(overview.ActivityTrend, ActivityTrendPoint{
			Date:         date,
			ActiveUsers:  activity.ActiveUsers,
			RequestCount: activity.RequestCount,
		})
	}
	for _, stat := range aggregate.ModuleStats {
		overview.ModuleStats = append(overview.ModuleStats, ModuleStat{
			Module: stat.Module,
			Label:  moduleLabel(stat.Module),
			Count:  stat.Count,
		})
	}
	return overview, nil
}

func (s *AnalyticsService) Events(ctx context.Context, query EventQuery) (*EventPage, error) {
	if query.Days == 0 {
		query.Days = 7
	}
	if query.Days < 1 || query.Days > 365 {
		return nil, fmt.Errorf("%w: days 须在 1-365 之间", ErrInvalidParameter)
	}
	query.Page, query.PageSize = normalizePage(query.Page, query.PageSize, 20)
	start, end, _ := analyticsDateRange(s.now(), s.location, query.Days)
	events, total, err := s.events.Events(ctx, repository.EventFilter{
		UserID:   strings.TrimSpace(query.UserID),
		Module:   strings.TrimSpace(query.Module),
		Start:    start,
		End:      end,
		Page:     query.Page,
		PageSize: query.PageSize,
	})
	if err != nil {
		return nil, err
	}
	if events == nil {
		events = make([]model.RequestEvent, 0)
	}
	for i := range events {
		if events[i].UserID == nil {
			events[i].UserName = "已删除用户"
		}
	}
	return &EventPage{List: events, Total: total, Page: query.Page, PageSize: query.PageSize}, nil
}

func analyticsDateRange(now time.Time, location *time.Location, days int) (time.Time, time.Time, []string) {
	localNow := now.In(location)
	start := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, location).
		AddDate(0, 0, -(days - 1))
	end := start.AddDate(0, 0, days)
	dates := make([]string, 0, days)
	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		dates = append(dates, day.Format("2006-01-02"))
	}
	return start, end, dates
}

func moduleLabel(module string) string {
	labels := map[string]string{
		"chat":      "聊天",
		"session":   "会话",
		"agent":     "智能体",
		"model":     "模型",
		"tool":      "工具",
		"user":      "用户",
		"profile":   "个人资料",
		"analytics": "统计分析",
		"auth":      "认证",
		"other":     "其他",
	}
	if label, ok := labels[module]; ok {
		return label
	}
	if strings.TrimSpace(module) == "" {
		return "其他"
	}
	return module
}
