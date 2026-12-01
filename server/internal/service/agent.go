package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
	"github.com/redis/go-redis/v9"
)

const (
	agentCacheKeyPrefix = "agent:"
	modelCacheKeyPrefix = "model:"
	enabledAgentsKey    = "agents:enabled"
	configCacheTTL      = 60 * time.Second
)

type AgentInput struct {
	Name         string             `json:"name"`
	Description  string             `json:"description"`
	Avatar       string             `json:"avatar"`
	ModelID      string             `json:"modelId"`
	SystemPrompt string             `json:"systemPrompt"`
	Tools        []string           `json:"tools"`
	Type         string             `json:"type"`
	Enabled      *bool              `json:"enabled"`
	Config       *model.AgentConfig `json:"config"`
}

type AgentService struct {
	agents *repository.AgentRepository
	models *repository.ModelRepository
	tools  *repository.ToolRepository
	cache  *redis.Client
	logger *slog.Logger
}

func NewAgentService(
	agents *repository.AgentRepository,
	models *repository.ModelRepository,
	tools *repository.ToolRepository,
	cache *redis.Client,
	logger *slog.Logger,
) *AgentService {
	return &AgentService{agents: agents, models: models, tools: tools, cache: cache, logger: logger}
}

func (s *AgentService) GetAgent(ctx context.Context, id string) (*model.Agent, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: agentId 不能为空", ErrInvalidParameter)
	}
	key := agentCacheKeyPrefix + id
	cached, err := s.cache.Get(ctx, key).Result()
	if err == nil {
		var agent model.Agent
		if json.Unmarshal([]byte(cached), &agent) == nil {
			agent.Normalize()
			return &agent, nil
		}
		_ = s.cache.Del(ctx, key).Err()
	} else if !errors.Is(err, redis.Nil) {
		s.logger.Warn("read agent cache failed", "error", err)
	}
	agent, err := s.agents.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err)
	}
	s.cacheAgent(ctx, agent)
	return agent, nil
}

func (s *AgentService) GetEnabledAgent(ctx context.Context, id string) (*model.Agent, error) {
	agent, err := s.GetAgent(ctx, id)
	if err != nil {
		return nil, err
	}
	if !agent.Enabled {
		return nil, fmt.Errorf("%w: 智能体已停用", ErrForbidden)
	}
	return agent, nil
}

func (s *AgentService) GetModel(ctx context.Context, id string) (*model.ModelConfig, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: modelId 不能为空", ErrInvalidParameter)
	}
	key := modelCacheKeyPrefix + id
	cached, err := s.cache.Get(ctx, key).Result()
	if err == nil {
		var config model.ModelConfig
		if json.Unmarshal([]byte(cached), &config) == nil {
			return &config, nil
		}
		_ = s.cache.Del(ctx, key).Err()
	} else if !errors.Is(err, redis.Nil) {
		s.logger.Warn("read model cache failed", "error", err)
	}
	config, err := s.models.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err)
	}
	s.cacheModel(ctx, config)
	return config, nil
}

func (s *AgentService) ListEnabled(ctx context.Context) ([]model.Agent, error) {
	agents := make([]model.Agent, 0)
	cached, err := s.cache.Get(ctx, enabledAgentsKey).Result()
	if err == nil && json.Unmarshal([]byte(cached), &agents) == nil {
		for i := range agents {
			agents[i].Normalize()
			agents[i].Config = nil
		}
		return agents, s.fillModelNames(ctx, agents)
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		s.logger.Warn("read agent list cache failed", "error", err)
	}
	agents, err = s.agents.ListEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if payload, marshalErr := json.Marshal(agents); marshalErr == nil {
		if cacheErr := s.cache.Set(ctx, enabledAgentsKey, payload, configCacheTTL).Err(); cacheErr != nil {
			s.logger.Warn("write agent list cache failed", "error", cacheErr)
		}
	}
	if err = s.fillModelNames(ctx, agents); err != nil {
		return nil, err
	}
	for i := range agents {
		agents[i].Config = nil
	}
	return agents, nil
}

func (s *AgentService) ListAll(ctx context.Context) ([]model.Agent, error) {
	agents, err := s.agents.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if err = s.fillModelNames(ctx, agents); err != nil {
		return nil, err
	}
	return agents, nil
}

func (s *AgentService) Create(ctx context.Context, input AgentInput) (*model.Agent, error) {
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	agent := &model.Agent{
		Name:         strings.TrimSpace(input.Name),
		Description:  strings.TrimSpace(input.Description),
		Avatar:       strings.TrimSpace(input.Avatar),
		ModelID:      strings.TrimSpace(input.ModelID),
		SystemPrompt: input.SystemPrompt,
		Tools:        normalizeIDs(input.Tools),
		Type:         input.Type,
		Enabled:      enabled,
		Config:       input.Config,
	}
	if agent.Type == "" {
		agent.Type = model.AgentTypeBuiltin
	}
	if err := s.validateAgent(ctx, agent); err != nil {
		return nil, err
	}
	if err := s.agents.Create(ctx, agent); err != nil {
		return nil, err
	}
	s.InvalidateAgent(ctx, agent.ID)
	return s.GetAgent(ctx, agent.ID)
}

func (s *AgentService) Update(ctx context.Context, id string, input AgentInput) (*model.Agent, error) {
	agent, err := s.agents.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err)
	}
	agent.Name = strings.TrimSpace(input.Name)
	agent.Description = strings.TrimSpace(input.Description)
	agent.Avatar = strings.TrimSpace(input.Avatar)
	agent.ModelID = strings.TrimSpace(input.ModelID)
	agent.SystemPrompt = input.SystemPrompt
	agent.Tools = normalizeIDs(input.Tools)
	agent.Type = input.Type
	agent.Config = input.Config
	if input.Enabled != nil {
		agent.Enabled = *input.Enabled
	}
	if err = s.validateAgent(ctx, agent); err != nil {
		return nil, err
	}
	if err = s.agents.Update(ctx, agent); err != nil {
		return nil, err
	}
	s.InvalidateAgent(ctx, id)
	return s.GetAgent(ctx, id)
}

func (s *AgentService) Delete(ctx context.Context, id string) error {
	if _, err := s.agents.GetByID(ctx, id); err != nil {
		return repositoryError(err)
	}
	if err := s.agents.Delete(ctx, id); err != nil {
		return err
	}
	s.InvalidateAgent(ctx, id)
	return nil
}

func (s *AgentService) InvalidateAgent(ctx context.Context, id string) {
	if err := s.cache.Del(ctx, agentCacheKeyPrefix+id, enabledAgentsKey).Err(); err != nil {
		s.logger.Warn("invalidate agent cache failed", "error", err)
	}
}

func (s *AgentService) InvalidateModel(ctx context.Context, id string) {
	if err := s.cache.Del(ctx, modelCacheKeyPrefix+id, enabledAgentsKey).Err(); err != nil {
		s.logger.Warn("invalidate model cache failed", "error", err)
	}
}

func (s *AgentService) validateAgent(ctx context.Context, agent *model.Agent) error {
	if agent.Name == "" || utf8.RuneCountInString(agent.Name) > 128 {
		return fmt.Errorf("%w: 智能体名称长度须为 1-128 个字符", ErrInvalidParameter)
	}
	if utf8.RuneCountInString(agent.SystemPrompt) > 4000 {
		return fmt.Errorf("%w: systemPrompt 最多 4000 字符", ErrInvalidParameter)
	}
	switch agent.Type {
	case model.AgentTypeBuiltin:
		if agent.ModelID == "" {
			return fmt.Errorf("%w: 内置智能体必须绑定 modelId", ErrInvalidParameter)
		}
		if _, err := s.models.GetByID(ctx, agent.ModelID); err != nil {
			return repositoryError(err)
		}
	case model.AgentTypeThirdParty:
		if agent.Enabled && (agent.Config == nil || agent.Config.WebhookURL == "") {
			return fmt.Errorf("%w: 第三方智能体必须配置 webhookUrl", ErrInvalidParameter)
		}
		if agent.Config != nil && agent.Config.WebhookURL != "" {
			if err := validateHTTPURL(agent.Config.WebhookURL); err != nil {
				return err
			}
		}
	case model.AgentTypeMCP:
		if agent.Config == nil || agent.Config.ToolPlugin == "" || agent.Config.ToolName == "" {
			return fmt.Errorf("%w: MCP 智能体必须配置 toolPlugin 和 toolName", ErrInvalidParameter)
		}
		var toolPlugin *model.ToolPlugin
		toolPlugin, err := s.tools.GetByID(ctx, agent.Config.ToolPlugin)
		if err != nil {
			return repositoryError(err)
		}
		if toolPlugin.Type != "mcp" {
			return fmt.Errorf("%w: MCP 智能体只能绑定 MCP 类型的工具插件", ErrInvalidParameter)
		}
	default:
		return fmt.Errorf("%w: 智能体 type 仅支持 builtin/thirdparty/mcp", ErrInvalidParameter)
	}
	if len(agent.Tools) > 0 {
		tools, err := s.tools.GetByIDs(ctx, agent.Tools)
		if err != nil {
			return err
		}
		if len(tools) != len(agent.Tools) {
			return fmt.Errorf("%w: 包含不存在的工具插件", ErrInvalidParameter)
		}
	}
	return nil
}

func (s *AgentService) fillModelNames(ctx context.Context, agents []model.Agent) error {
	configs, err := s.models.ListAll(ctx)
	if err != nil {
		return err
	}
	names := make(map[string]string, len(configs))
	for i := range configs {
		names[configs[i].ID] = configs[i].Name
	}
	for i := range agents {
		agents[i].ModelName = names[agents[i].ModelID]
	}
	return nil
}

func (s *AgentService) cacheAgent(ctx context.Context, agent *model.Agent) {
	payload, err := json.Marshal(agent)
	if err == nil {
		if err = s.cache.Set(ctx, agentCacheKeyPrefix+agent.ID, payload, configCacheTTL).Err(); err != nil {
			s.logger.Warn("write agent cache failed", "error", err)
		}
	}
}

func (s *AgentService) cacheModel(ctx context.Context, config *model.ModelConfig) {
	payload, err := json.Marshal(config)
	if err == nil {
		if err = s.cache.Set(ctx, modelCacheKeyPrefix+config.ID, payload, configCacheTTL).Err(); err != nil {
			s.logger.Warn("write model cache failed", "error", err)
		}
	}
}

func normalizeIDs(ids []string) []string {
	result := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func validateHTTPURL(raw string) error {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%w: URL 必须是有效的 http/https 地址", ErrInvalidParameter)
	}
	return nil
}
