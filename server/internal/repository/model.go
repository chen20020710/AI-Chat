package repository

import (
	"context"

	"ai-chat-server/internal/model"
	"gorm.io/gorm"
)

type ModelRepository struct {
	db *gorm.DB
}

func NewModelRepository(db *gorm.DB) *ModelRepository {
	return &ModelRepository{db: db}
}

func (r *ModelRepository) Create(ctx context.Context, config *model.ModelConfig) error {
	if config.ID == "" {
		config.ID = model.NewID()
	}
	return r.db.WithContext(ctx).Create(config).Error
}

func (r *ModelRepository) GetByID(ctx context.Context, id string) (*model.ModelConfig, error) {
	var config model.ModelConfig
	if err := r.db.WithContext(ctx).First(&config, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *ModelRepository) GetByName(ctx context.Context, name string) (*model.ModelConfig, error) {
	var config model.ModelConfig
	if err := r.db.WithContext(ctx).First(&config, "name = ?", name).Error; err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *ModelRepository) ListAll(ctx context.Context) ([]model.ModelConfig, error) {
	configs := make([]model.ModelConfig, 0)
	err := r.db.WithContext(ctx).Order("name ASC").Find(&configs).Error
	return configs, err
}

func (r *ModelRepository) Update(ctx context.Context, config *model.ModelConfig) error {
	return r.db.WithContext(ctx).Save(config).Error
}

func (r *ModelRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.ModelConfig{}, "id = ?", id).Error
}

func (r *ModelRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.ModelConfig{}).Count(&count).Error
	return count, err
}
