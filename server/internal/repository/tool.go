package repository

import (
	"context"

	"ai-chat-server/internal/model"
	"gorm.io/gorm"
)

type ToolRepository struct {
	db *gorm.DB
}

func NewToolRepository(db *gorm.DB) *ToolRepository {
	return &ToolRepository{db: db}
}

func (r *ToolRepository) Create(ctx context.Context, tool *model.ToolPlugin) error {
	if tool.ID == "" {
		tool.ID = model.NewID()
	}
	if tool.Config == nil {
		tool.Config = make(map[string]any)
	}
	return r.db.WithContext(ctx).Create(tool).Error
}

func (r *ToolRepository) GetByID(ctx context.Context, id string) (*model.ToolPlugin, error) {
	var tool model.ToolPlugin
	if err := r.db.WithContext(ctx).First(&tool, "id = ?", id).Error; err != nil {
		return nil, err
	}
	if tool.Config == nil {
		tool.Config = make(map[string]any)
	}
	return &tool, nil
}

func (r *ToolRepository) GetByIDs(ctx context.Context, ids []string) ([]model.ToolPlugin, error) {
	tools := make([]model.ToolPlugin, 0)
	if len(ids) == 0 {
		return tools, nil
	}
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&tools).Error
	return tools, err
}

func (r *ToolRepository) ListAll(ctx context.Context) ([]model.ToolPlugin, error) {
	tools := make([]model.ToolPlugin, 0)
	err := r.db.WithContext(ctx).Order("name ASC").Find(&tools).Error
	for i := range tools {
		if tools[i].Config == nil {
			tools[i].Config = make(map[string]any)
		}
	}
	return tools, err
}

func (r *ToolRepository) Update(ctx context.Context, tool *model.ToolPlugin) error {
	if tool.Config == nil {
		tool.Config = make(map[string]any)
	}
	return r.db.WithContext(ctx).Save(tool).Error
}

func (r *ToolRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.ToolPlugin{}, "id = ?", id).Error
}
