package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ai-chat-server/internal/model"
	"gorm.io/gorm"
)

const businessTimeZone = "Asia/Shanghai"

type EventRepository struct {
	db       *gorm.DB
	location *time.Location
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db, location: loadBusinessLocation()}
}

func loadBusinessLocation() *time.Location {
	location, err := time.LoadLocation(businessTimeZone)
	if err != nil {
		// Asia/Shanghai has used UTC+08:00 throughout the service's supported time range.
		return time.FixedZone(businessTimeZone, 8*60*60)
	}
	return location
}

// Record persists one event and fills a display-name snapshot when possible.
func (r *EventRepository) Record(ctx context.Context, event *model.RequestEvent) error {
	if event == nil {
		return errors.New("request event is nil")
	}
	if event.Kind != model.EventKindHTTP && event.Kind != model.EventKindLLM {
		return fmt.Errorf("unsupported request event kind %q", event.Kind)
	}
	if event.ID == "" {
		event.ID = model.NewID()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().In(r.location)
	}
	event.Kind = strings.TrimSpace(event.Kind)
	event.UserName = strings.TrimSpace(event.UserName)
	event.Module = strings.TrimSpace(event.Module)
	event.Action = strings.TrimSpace(event.Action)
	event.Route = strings.TrimSpace(event.Route)
	event.Method = strings.TrimSpace(event.Method)
	event.Model = strings.TrimSpace(event.Model)
	event.SessionID = strings.TrimSpace(event.SessionID)
	if event.UserID != nil {
		userID := strings.TrimSpace(*event.UserID)
		if userID == "" {
			event.UserID = nil
		} else {
			event.UserID = &userID
		}
	}
	if event.Kind != model.EventKindLLM || !event.UsageReported {
		event.UsageReported = false
		event.PromptTokens = nil
		event.CompletionTokens = nil
		event.TotalTokens = nil
	}
	if event.UserName == "" && event.UserID != nil {
		var user model.User
		err := r.db.WithContext(ctx).Select("nickname").First(&user, "id = ?", *event.UserID).Error
		if err == nil {
			event.UserName = user.Nickname
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("find event user: %w", err)
		}
	}
	return r.db.WithContext(ctx).Create(event).Error
}

type TokenSummaryAggregate struct {
	PromptTokens       int64
	CompletionTokens   int64
	TotalTokens        int64
	ReportedRequests   int64
	UnreportedRequests int64
}

type TokenTrendAggregate struct {
	Date             string
	PromptTokens     int64
	CompletionTokens int64
	TotalTokens      int64
}

type ActivityTrendAggregate struct {
	Date         string
	ActiveUsers  int64
	RequestCount int64
}

type ModuleStatAggregate struct {
	Module string
	Count  int64
}

type OverviewAggregate struct {
	TokenSummary  TokenSummaryAggregate
	TokenTrend    []TokenTrendAggregate
	ActivityTrend []ActivityTrendAggregate
	ModuleStats   []ModuleStatAggregate
}

// Overview aggregates the half-open time range [start, end). Token metrics only
// read LLM events, while activity and module metrics only read HTTP events.
func (r *EventRepository) Overview(ctx context.Context, start, end time.Time) (*OverviewAggregate, error) {
	result := &OverviewAggregate{
		TokenTrend:    make([]TokenTrendAggregate, 0),
		ActivityTrend: make([]ActivityTrendAggregate, 0),
		ModuleStats:   make([]ModuleStatAggregate, 0),
	}
	query := func(kind string) *gorm.DB {
		return r.db.WithContext(ctx).Model(&model.RequestEvent{}).
			Where("kind = ? AND created_at >= ? AND created_at < ?", kind, start, end)
	}

	err := query(model.EventKindLLM).
		Select(`COALESCE(SUM(COALESCE(prompt_tokens, 0)), 0) AS prompt_tokens,
			COALESCE(SUM(COALESCE(completion_tokens, 0)), 0) AS completion_tokens,
			COALESCE(SUM(COALESCE(total_tokens, 0)), 0) AS total_tokens,
			COALESCE(SUM(CASE WHEN usage_reported THEN 1 ELSE 0 END), 0) AS reported_requests,
			COALESCE(SUM(CASE WHEN usage_reported THEN 0 ELSE 1 END), 0) AS unreported_requests`).
		Scan(&result.TokenSummary).Error
	if err != nil {
		return nil, err
	}

	err = query(model.EventKindLLM).
		Select(`DATE_FORMAT(created_at, '%Y-%m-%d') AS date,
			COALESCE(SUM(COALESCE(prompt_tokens, 0)), 0) AS prompt_tokens,
			COALESCE(SUM(COALESCE(completion_tokens, 0)), 0) AS completion_tokens,
			COALESCE(SUM(COALESCE(total_tokens, 0)), 0) AS total_tokens`).
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Order("date ASC").
		Scan(&result.TokenTrend).Error
	if err != nil {
		return nil, err
	}

	err = query(model.EventKindHTTP).
		Select(`DATE_FORMAT(created_at, '%Y-%m-%d') AS date,
			COUNT(DISTINCT user_id) AS active_users,
			COUNT(*) AS request_count`).
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").Order("date ASC").
		Scan(&result.ActivityTrend).Error
	if err != nil {
		return nil, err
	}

	err = query(model.EventKindHTTP).
		Select("module, COUNT(*) AS count").
		Group("module").Order("count DESC, module ASC").
		Scan(&result.ModuleStats).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

type EventFilter struct {
	UserID   string
	Module   string
	Start    time.Time
	End      time.Time
	Page     int
	PageSize int
}

func (r *EventRepository) Events(ctx context.Context, filter EventFilter) ([]model.RequestEvent, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.RequestEvent{}).
		Where("created_at >= ? AND created_at < ?", filter.Start, filter.End)
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Module != "" {
		query = query.Where("module = ?", filter.Module)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	events := make([]model.RequestEvent, 0)
	err := query.Order("created_at DESC").Order("id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&events).Error
	return events, total, err
}

// AnonymizeUser removes both the user reference and the display-name snapshot.
func (r *EventRepository) AnonymizeUser(ctx context.Context, userID string) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return errors.New("userID is required")
	}
	return r.db.WithContext(ctx).Model(&model.RequestEvent{}).
		Where("user_id = ?", userID).
		Updates(map[string]any{"user_id": nil, "user_name": ""}).Error
}
