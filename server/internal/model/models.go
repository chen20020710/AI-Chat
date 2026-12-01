package model

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"

	UserStatusEnabled  = 1
	UserStatusDisabled = 0

	MessageRoleUser      = "user"
	MessageRoleAssistant = "assistant"
	MessageRoleSystem    = "system"

	MessageStatusDone      = "done"
	MessageStatusStreaming = "streaming"
	MessageStatusError     = "error"

	AgentTypeBuiltin    = "builtin"
	AgentTypeThirdParty = "thirdparty"
	AgentTypeMCP        = "mcp"
)

func NewID() string {
	return uuid.NewString()
}

type User struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	Nickname      string    `gorm:"type:varchar(64);not null" json:"nickname"`
	Avatar        string    `gorm:"type:varchar(512)" json:"avatar"`
	Email         *string   `gorm:"type:varchar(254);uniqueIndex" json:"email"`
	Phone         *string   `gorm:"type:varchar(32);uniqueIndex" json:"phone"`
	PasswordHash  string    `gorm:"type:varchar(255);not null;default:''" json:"-"`
	TokenVersion  uint      `gorm:"not null;default:1" json:"-"`
	Role          string    `gorm:"type:varchar(16);not null;default:user" json:"role"`
	Status        int       `gorm:"not null;default:1" json:"status"`
	WeChatOpenID  *string   `gorm:"type:varchar(128);uniqueIndex" json:"-"`
	WeChatUnionID *string   `gorm:"type:varchar(128);index" json:"-"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Session struct {
	ID        string    `gorm:"type:char(36);primaryKey" json:"id"`
	Title     string    `gorm:"type:varchar(255);not null" json:"title"`
	AgentID   string    `gorm:"type:char(36);not null;index:idx_sessions_agent;index:idx_sessions_user_updated,priority:2" json:"agentId"`
	AgentName string    `gorm:"-" json:"agentName,omitempty"`
	UserID    string    `gorm:"type:char(36);not null;index:idx_sessions_user_updated,priority:1" json:"-"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Message struct {
	ID        string            `gorm:"type:char(36);primaryKey" json:"id"`
	SessionID string            `gorm:"type:char(36);not null;index:idx_messages_session_created,priority:1" json:"sessionId"`
	Role      string            `gorm:"type:varchar(16);not null" json:"role"`
	Content   string            `gorm:"type:longtext" json:"content"`
	Status    string            `gorm:"type:varchar(16);not null;default:done" json:"status"`
	Execution *ExecutionSummary `gorm:"type:json" json:"execution,omitempty"`
	CreatedAt time.Time         `gorm:"index:idx_messages_session_created,priority:2" json:"createdAt"`
}

// ExecutionSummary contains only public, factual backend execution metadata.
type ExecutionSummary struct {
	Version           int             `json:"version"`
	RunID             string          `json:"runId"`
	OutputMode        string          `json:"outputMode"`
	Complexity        string          `json:"complexity"`
	Decision          string          `json:"decision"`
	Steps             []ExecutionStep `json:"steps"`
	ThoughtSummary    string          `json:"thoughtSummary,omitempty"`
	Sources           []WebSource     `json:"sources,omitempty"`
	SuggestedQuestions []string        `json:"suggestedQuestions,omitempty"`
}

// WebSource describes a real webpage returned by a successful tool call.
type WebSource struct {
	Title   string `json:"title,omitempty"`
	URL     string `json:"url,omitempty"`
	Snippet string `json:"snippet,omitempty"`
}

type ExecutionStep struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	Status     string `json:"status"`
	DurationMs int64  `json:"durationMs"`
}

// Scan accepts NULL and empty database values without fabricating an execution.
func (s *ExecutionSummary) Scan(value any) error {
	if s == nil {
		return fmt.Errorf("scan execution summary into nil receiver")
	}
	*s = ExecutionSummary{}
	if value == nil {
		return nil
	}
	var data []byte
	switch typed := value.(type) {
	case []byte:
		data = typed
	case string:
		data = []byte(typed)
	default:
		return fmt.Errorf("scan execution summary: unsupported type %T", value)
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}
	if err := json.Unmarshal(data, s); err != nil {
		return fmt.Errorf("scan execution summary: %w", err)
	}
	return nil
}

// Value stores the public summary as portable JSON for MySQL and SQLite.
func (s *ExecutionSummary) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("marshal execution summary: %w", err)
	}
	return string(data), nil
}

type AgentConfig struct {
	WebhookURL  string `json:"webhookUrl,omitempty"`
	ToolPlugin  string `json:"toolPlugin,omitempty"`
	ToolName    string `json:"toolName,omitempty"`
	ToolArgKey  string `json:"toolArgKey,omitempty"`
}

type Agent struct {
	ID           string       `gorm:"type:char(36);primaryKey" json:"id"`
	Name         string       `gorm:"type:varchar(128);not null" json:"name"`
	Description  string       `gorm:"type:varchar(512)" json:"description"`
	Avatar       string       `gorm:"type:varchar(512)" json:"avatar"`
	ModelID      string       `gorm:"type:char(36);index" json:"modelId"`
	ModelName    string       `gorm:"-" json:"modelName,omitempty"`
	SystemPrompt string       `gorm:"type:text" json:"systemPrompt"`
	Tools        []string     `gorm:"serializer:json;type:text" json:"tools"`
	Type         string       `gorm:"type:varchar(16);not null;default:builtin" json:"type"`
	Enabled      bool         `gorm:"not null;default:true" json:"enabled"`
	Config       *AgentConfig `gorm:"serializer:json;type:text" json:"config,omitempty"`
}

func (a *Agent) Normalize() {
	if a.Tools == nil {
		a.Tools = make([]string, 0)
	}
}

func (a *Agent) AfterFind() error {
	a.Normalize()
	return nil
}

type ModelConfig struct {
	ID          string  `gorm:"type:char(36);primaryKey" json:"id"`
	Name        string  `gorm:"type:varchar(128);not null" json:"name"`
	Provider    string  `gorm:"type:varchar(64);not null" json:"provider"`
	BaseURL     string  `gorm:"type:varchar(512);not null" json:"baseUrl"`
	APIKey      string  `gorm:"type:text" json:"apiKey"`
	Model       string  `gorm:"type:varchar(128);not null" json:"model"`
	Temperature float64 `gorm:"not null;default:0.7" json:"temperature"`
	MaxTokens   int     `gorm:"not null;default:4096" json:"maxTokens"`
	Enabled     bool    `gorm:"not null;default:true" json:"enabled"`
}

type ToolPlugin struct {
	ID          string         `gorm:"type:char(36);primaryKey" json:"id"`
	Name        string         `gorm:"type:varchar(128);not null" json:"name"`
	Description string         `gorm:"type:varchar(512)" json:"description"`
	Type        string         `gorm:"type:varchar(16);not null" json:"type"`
	Config      map[string]any `gorm:"serializer:json;type:text" json:"config"`
	Enabled     bool           `gorm:"not null;default:true" json:"enabled"`
}
