package repository

import (
	"context"
	"errors"
	"fmt"

	"ai-chat-server/internal/model"
	"gorm.io/gorm"
)

func SeedDemo(ctx context.Context, models *ModelRepository, agents *AgentRepository, apiKey string) error {
	const modelName = "DeepSeek 演示模型"
	demoModel, err := models.GetByName(ctx, modelName)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		demoModel = &model.ModelConfig{
			Name:        modelName,
			Provider:    "openai-compatible",
			BaseURL:     "https://api.deepseek.com",
			APIKey:      apiKey,
			Model:       "deepseek-chat",
			Temperature: 0.7,
			MaxTokens:   4096,
			Enabled:     true,
		}
		if err = models.Create(ctx, demoModel); err != nil {
			return fmt.Errorf("seed model: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("find seed model: %w", err)
	}

	seeds := []model.Agent{
		{
			Name:        "通用助手",
			Description: "适用于日常问答、写作和翻译等任务",
			ModelID:     demoModel.ID,
			SystemPrompt: "你是一名可靠、清晰、乐于助人的 AI 助手。" +
				"回答时先给出核心结论，再补充必要依据；语言简洁准确，避免套话和重复。" +
				"当用户问题已被完整回答后立即停止，不要续写无关内容。",
			Tools:   []string{},
			Type:    model.AgentTypeBuiltin,
			Enabled: true,
		},
		{
			Name:        "深度思考",
			Description: "适用于分析、推理和复杂问题拆解",
			ModelID:     demoModel.ID,
			SystemPrompt: "你是一名擅长严谨分析的 AI 助手。" +
				"请先理解问题本质，再按“核心结论 → 关键依据/可执行步骤”的结构输出；" +
				"推理链必须可验证，不编造数据或来源；完成必要分析后立即结束，不追加冗余解释。",
			Tools:   []string{},
			Type:    model.AgentTypeBuiltin,
			Enabled: true,
		},
	}
	for i := range seeds {
		_, err = agents.GetByName(ctx, seeds[i].Name)
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("find seed agent: %w", err)
		}
		if err = agents.Create(ctx, &seeds[i]); err != nil {
			return fmt.Errorf("seed agent: %w", err)
		}
	}
	return nil
}
