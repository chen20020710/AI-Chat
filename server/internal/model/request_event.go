package model

import "time"

const (
	EventKindHTTP = "http"
	EventKindLLM  = "llm"
)

// RequestEvent stores request metadata only. Request bodies, credentials and chat content
// must never be added to this model.
type RequestEvent struct {
	ID               string    `gorm:"type:char(36);primaryKey" json:"id"`
	Kind             string    `gorm:"type:varchar(16);not null;index:idx_request_events_kind_created,priority:1" json:"kind"`
	UserID           *string   `gorm:"type:char(36);index:idx_request_events_user_created,priority:1" json:"userId"`
	UserName         string    `gorm:"type:varchar(64);not null;default:''" json:"userName"`
	SessionID        string    `gorm:"type:char(36);index" json:"sessionId,omitempty"`
	Module           string    `gorm:"type:varchar(32);not null;default:'';index:idx_request_events_module_created,priority:1" json:"module"`
	Action           string    `gorm:"type:varchar(64);not null;default:''" json:"action"`
	Route            string    `gorm:"type:varchar(255);not null;default:''" json:"route"`
	Method           string    `gorm:"type:varchar(10);not null;default:''" json:"method"`
	StatusCode       int       `gorm:"not null;default:0" json:"statusCode"`
	DurationMs       int64     `gorm:"type:bigint;not null;default:0" json:"durationMs"`
	Model            string    `gorm:"type:varchar(128);not null;default:''" json:"model"`
	UsageReported    bool      `gorm:"not null;default:false" json:"usageReported"`
	PromptTokens     *int64    `gorm:"type:bigint" json:"promptTokens"`
	CompletionTokens *int64    `gorm:"type:bigint" json:"completionTokens"`
	TotalTokens      *int64    `gorm:"type:bigint" json:"totalTokens"`
	CreatedAt        time.Time `gorm:"not null;index:idx_request_events_created_at;index:idx_request_events_kind_created,priority:2;index:idx_request_events_user_created,priority:2;index:idx_request_events_module_created,priority:2" json:"createdAt"`
}
