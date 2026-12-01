package repository

import (
	"context"
	"errors"

	"ai-chat-server/internal/model"
	"gorm.io/gorm"
)

type MessageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Create(ctx context.Context, message *model.Message) error {
	if message.ID == "" {
		message.ID = model.NewID()
	}
	return r.db.WithContext(ctx).Create(message).Error
}

func (r *MessageRepository) ListBySession(ctx context.Context, sessionID string) ([]model.Message, error) {
	messages := make([]model.Message, 0)
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).
		Order("created_at ASC, id ASC").Find(&messages).Error
	return messages, err
}

func (r *MessageRepository) Recent(ctx context.Context, sessionID string, limit int) ([]model.Message, error) {
	messages := make([]model.Message, 0)
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).
		Order("created_at DESC, id DESC").Limit(limit).Find(&messages).Error; err != nil {
		return nil, err
	}
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return messages, nil
}

func (r *MessageRepository) DeleteLastAssistant(ctx context.Context, sessionID string) error {
	var message model.Message
	err := r.db.WithContext(ctx).Where("session_id = ? AND role = ?", sessionID, model.MessageRoleAssistant).
		Order("created_at DESC, id DESC").First(&message).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Delete(&model.Message{}, "id = ?", message.ID).Error
}

func (r *MessageRepository) UpdateContentStatus(ctx context.Context, id, content, status string) error {
	return r.db.WithContext(ctx).Model(&model.Message{}).Where("id = ?", id).Updates(map[string]any{
		"content": content,
		"status":  status,
	}).Error
}

func (r *MessageRepository) UpdateExecutionResult(ctx context.Context, id, content, status string, execution *model.ExecutionSummary) error {
	return r.db.WithContext(ctx).Model(&model.Message{}).Where("id = ?", id).Updates(map[string]any{
		"content":   content,
		"status":    status,
		"execution": execution,
	}).Error
}

func (r *MessageRepository) DeleteByUserID(ctx context.Context, userID string) error {
	sessionIDs := r.db.Model(&model.Session{}).Select("id").Where("user_id = ?", userID)
	return r.db.WithContext(ctx).Where("session_id IN (?)", sessionIDs).Delete(&model.Message{}).Error
}

func (r *MessageRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Message{}).Count(&count).Error
	return count, err
}
