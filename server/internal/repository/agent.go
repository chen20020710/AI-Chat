package repository

import (
	"context"

	"ai-chat-server/internal/model"
	"gorm.io/gorm"
)

type AgentRepository struct {
	db *gorm.DB
}

func NewAgentRepository(db *gorm.DB) *AgentRepository {
	return &AgentRepository{db: db}
}

func (r *AgentRepository) Create(ctx context.Context, agent *model.Agent) error {
	if agent.ID == "" {
		agent.ID = model.NewID()
	}
	agent.Normalize()
	return r.db.WithContext(ctx).Create(agent).Error
}

func (r *AgentRepository) GetByID(ctx context.Context, id string) (*model.Agent, error) {
	var agent model.Agent
	if err := r.db.WithContext(ctx).First(&agent, "id = ?", id).Error; err != nil {
		return nil, err
	}
	agent.Normalize()
	return &agent, nil
}

func (r *AgentRepository) GetByName(ctx context.Context, name string) (*model.Agent, error) {
	var agent model.Agent
	if err := r.db.WithContext(ctx).First(&agent, "name = ?", name).Error; err != nil {
		return nil, err
	}
	agent.Normalize()
	return &agent, nil
}

func (r *AgentRepository) GetByIDs(ctx context.Context, ids []string) ([]model.Agent, error) {
	agents := make([]model.Agent, 0)
	if len(ids) == 0 {
		return agents, nil
	}
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&agents).Error
	for i := range agents {
		agents[i].Normalize()
	}
	return agents, err
}

func (r *AgentRepository) ListEnabled(ctx context.Context) ([]model.Agent, error) {
	agents := make([]model.Agent, 0)
	err := r.db.WithContext(ctx).Where("enabled = ?", true).Order("name ASC").Find(&agents).Error
	for i := range agents {
		agents[i].Normalize()
	}
	return agents, err
}

func (r *AgentRepository) ListAll(ctx context.Context) ([]model.Agent, error) {
	agents := make([]model.Agent, 0)
	err := r.db.WithContext(ctx).Order("name ASC").Find(&agents).Error
	for i := range agents {
		agents[i].Normalize()
	}
	return agents, err
}

func (r *AgentRepository) Update(ctx context.Context, agent *model.Agent) error {
	agent.Normalize()
	return r.db.WithContext(ctx).Save(agent).Error
}

func (r *AgentRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.Agent{}, "id = ?", id).Error
}
