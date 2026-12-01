package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
)

type fakeAnalyticsReader struct {
	overview     *repository.OverviewAggregate
	overviewErr  error
	start        time.Time
	end          time.Time
	events       []model.RequestEvent
	total        int64
	eventsErr    error
	eventFilter  repository.EventFilter
	overviewCall int
}

func (f *fakeAnalyticsReader) Overview(ctx context.Context, start, end time.Time) (*repository.OverviewAggregate, error) {
	f.overviewCall++
	f.start, f.end = start, end
	return f.overview, f.overviewErr
}

func (f *fakeAnalyticsReader) Events(ctx context.Context, filter repository.EventFilter) ([]model.RequestEvent, int64, error) {
	f.eventFilter = filter
	return f.events, f.total, f.eventsErr
}

func TestAnalyticsOverviewFillsShanghaiDates(t *testing.T) {
	location, err := time.LoadLocation(analyticsTimeZone)
	if err != nil {
		location = time.FixedZone(analyticsTimeZone, 8*60*60)
	}
	reader := &fakeAnalyticsReader{overview: &repository.OverviewAggregate{
		TokenSummary: repository.TokenSummaryAggregate{
			PromptTokens:       20,
			CompletionTokens:   10,
			TotalTokens:        30,
			ReportedRequests:   1,
			UnreportedRequests: 2,
		},
		TokenTrend: []repository.TokenTrendAggregate{
			{Date: "2026-11-06", PromptTokens: 20, CompletionTokens: 10, TotalTokens: 30},
		},
		ActivityTrend: []repository.ActivityTrendAggregate{
			{Date: "2026-11-01", ActiveUsers: 2, RequestCount: 5},
		},
		ModuleStats: []repository.ModuleStatAggregate{{Module: "chat", Count: 5}},
	}}
	service := NewAnalyticsService(reader)
	service.now = func() time.Time { return time.Date(2026, 11, 6, 23, 30, 0, 0, location) }

	overview, err := service.Overview(context.Background(), 7)
	if err != nil {
		t.Fatalf("Overview returned error: %v", err)
	}
	if len(overview.TokenTrend) != 7 || len(overview.ActivityTrend) != 7 {
		t.Fatalf("missing dates: token=%d activity=%d", len(overview.TokenTrend), len(overview.ActivityTrend))
	}
	if overview.TokenTrend[0].Date != "2026-10-31" || overview.TokenTrend[6].Date != "2026-11-06" {
		t.Fatalf("unexpected date range: %+v", overview.TokenTrend)
	}
	if overview.TokenTrend[0].TotalTokens != 0 || overview.TokenTrend[6].TotalTokens != 30 {
		t.Fatalf("token dates were not filled correctly: %+v", overview.TokenTrend)
	}
	if overview.ActivityTrend[1].RequestCount != 5 || overview.ActivityTrend[2].RequestCount != 0 {
		t.Fatalf("activity dates were not filled correctly: %+v", overview.ActivityTrend)
	}
	if overview.TokenSummary.UnreportedRequests != 2 || overview.TokenSummary.TotalTokens != 30 {
		t.Fatalf("unexpected token summary: %+v", overview.TokenSummary)
	}
	if len(overview.ModuleStats) != 1 || overview.ModuleStats[0].Label != "聊天" {
		t.Fatalf("unexpected module stats: %+v", overview.ModuleStats)
	}
	expectedStart := time.Date(2026, 10, 31, 0, 0, 0, 0, location)
	expectedEnd := time.Date(2026, 11, 7, 0, 0, 0, 0, location)
	if !reader.start.Equal(expectedStart) || !reader.end.Equal(expectedEnd) {
		t.Fatalf("unexpected query range: %s to %s", reader.start, reader.end)
	}
}

func TestAnalyticsOverviewRejectsUnsupportedDays(t *testing.T) {
	reader := &fakeAnalyticsReader{}
	service := NewAnalyticsService(reader)
	_, err := service.Overview(context.Background(), 8)
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected invalid parameter error, got %v", err)
	}
	if reader.overviewCall != 0 {
		t.Fatal("repository should not be called for invalid days")
	}
}

func TestAnalyticsEventsFiltersAndAnonymizedDisplay(t *testing.T) {
	userID := "user-1"
	reader := &fakeAnalyticsReader{
		events: []model.RequestEvent{
			{ID: "deleted", UserID: nil},
			{ID: "active", UserID: &userID, UserName: "测试用户"},
		},
		total: 2,
	}
	service := NewAnalyticsService(reader)
	service.now = func() time.Time { return time.Date(2026, 11, 6, 12, 0, 0, 0, service.location) }

	page, err := service.Events(context.Background(), EventQuery{
		UserID:   " user-1 ",
		Module:   " chat ",
		Days:     30,
		Page:     2,
		PageSize: 1000,
	})
	if err != nil {
		t.Fatalf("Events returned error: %v", err)
	}
	if reader.eventFilter.UserID != "user-1" || reader.eventFilter.Module != "chat" {
		t.Fatalf("filters were not trimmed: %+v", reader.eventFilter)
	}
	if reader.eventFilter.Page != 2 || reader.eventFilter.PageSize != 100 {
		t.Fatalf("pagination was not normalized: %+v", reader.eventFilter)
	}
	if page.Page != 2 || page.PageSize != 100 || page.Total != 2 {
		t.Fatalf("unexpected page: %+v", page)
	}
	if page.List[0].UserName != "已删除用户" || page.List[1].UserName != "测试用户" {
		t.Fatalf("unexpected user display names: %+v", page.List)
	}
}
