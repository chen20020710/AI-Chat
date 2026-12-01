package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/pkg/llm"
)

const (
	responseExtrasMaxTokens       = 384
	responseExtrasMaxSummaryRunes = 240
	responseExtrasQuestionRunes   = 100
	responseExtrasQuestionCount   = 3
	responseExtrasQuestionInput   = 4000
	responseExtrasAnswerInput     = 8000
)

var responseExtrasFallbackQuestions = [...]string{
	"能进一步解释这个结论的关键依据吗？",
	"可以给出一些具体示例吗？",
	"接下来我应该关注哪些注意事项？",
	"能否补充说明适用条件和限制？",
	"如果需要继续深入，建议从哪个方面开始？",
}

type responseExtrasPayload struct {
	Summary   string   `json:"summary"`
	Questions []string `json:"questions"`
}

func fallbackResponseExtras() (string, []string) {
	questions := append([]string(nil), responseExtrasFallbackQuestions[:responseExtrasQuestionCount]...)
	return "已根据你的问题整理关键信息，并给出结论与相关说明。", questions
}

func parseResponseExtras(raw string) (string, []string, error) {
	var payload responseExtrasPayload
	decoder := json.NewDecoder(strings.NewReader(stripResponseExtrasCodeFence(raw)))
	if err := decoder.Decode(&payload); err != nil {
		return "", nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return "", nil, errors.New("response extras must contain one JSON object")
	}
	summary := cleanResponseExtrasText(payload.Summary, responseExtrasMaxSummaryRunes)
	if summary == "" {
		return "", nil, errors.New("response extras summary is empty")
	}
	questions := cleanResponseExtrasQuestions(payload.Questions)
	return summary, questions, nil
}

func stripResponseExtrasCodeFence(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "```") {
		return trimmed
	}
	firstLine, remainder, found := strings.Cut(trimmed, "\n")
	if !found {
		return trimmed
	}
	language := strings.TrimSpace(strings.TrimPrefix(firstLine, "```"))
	if language != "" && !strings.EqualFold(language, "json") {
		return trimmed
	}
	remainder = strings.TrimSpace(remainder)
	if !strings.HasSuffix(remainder, "```") {
		return trimmed
	}
	return strings.TrimSpace(strings.TrimSuffix(remainder, "```"))
}

func cleanResponseExtrasQuestions(raw []string) []string {
	questions := make([]string, 0, responseExtrasQuestionCount)
	seen := make(map[string]struct{}, responseExtrasQuestionCount)
	appendQuestion := func(candidate string) {
		if len(questions) >= responseExtrasQuestionCount {
			return
		}
		candidate = cleanResponseExtrasText(candidate, responseExtrasQuestionRunes)
		if candidate == "" {
			return
		}
		key := strings.ToLower(candidate)
		if _, duplicate := seen[key]; duplicate {
			return
		}
		seen[key] = struct{}{}
		questions = append(questions, candidate)
	}
	for _, question := range raw {
		appendQuestion(question)
	}
	for _, question := range responseExtrasFallbackQuestions {
		appendQuestion(question)
	}
	return questions
}

func cleanResponseExtrasText(raw string, limit int) string {
	cleaned := strings.Join(strings.Fields(raw), " ")
	runes := []rune(cleaned)
	if len(runes) <= limit {
		return cleaned
	}
	if limit <= 1 {
		return string(runes[:limit])
	}
	return string(runes[:limit-1]) + "…"
}

func (s *ChatService) generateResponseExtras(
	ctx context.Context,
	prepared *PreparedChat,
	question string,
	answer string,
) (string, []string, *llm.Usage) {
	fallbackSummary, fallbackQuestions := fallbackResponseExtras()
	if ctx.Err() != nil {
		return fallbackSummary, fallbackQuestions, nil
	}
	messages := buildResponseExtrasMessages(question, answer)
	raw, usage, err := s.streamResponseExtras(ctx, prepared, messages)
	if err != nil {
		s.logResponseExtrasFailure(prepared, "call")
		return fallbackSummary, fallbackQuestions, usage
	}
	summary, questions, err := parseResponseExtras(raw)
	if err != nil {
		s.logResponseExtrasFailure(prepared, "parse")
		return fallbackSummary, fallbackQuestions, usage
	}
	return summary, questions, usage
}

func buildResponseExtrasMessages(question, answer string) []llm.Message {
	question = cleanResponseExtrasText(question, responseExtrasQuestionInput)
	answer = cleanResponseExtrasText(answer, responseExtrasAnswerInput)
	return []llm.Message{
		{
			Role: model.MessageRoleSystem,
			Content: "请根据给定的用户问题和最终回答生成公开的元信息，不要回答原问题。" +
				"只返回一个严格 JSON 对象，格式为 {\"summary\":\"...\",\"questions\":[\"...\",\"...\",\"...\"]}。" +
				"summary 用简洁中文概括回答所依据的公开信息、问题理解和回答策略，不得输出或虚构隐性推理链。" +
				"questions 必须是恰好 3 条与回答相关、可继续追问的中文问题，彼此不重复。不要输出 Markdown 或额外字段。",
		},
		{
			Role:    model.MessageRoleUser,
			Content: fmt.Sprintf("用户问题：\n%s\n\n最终回答：\n%s", question, answer),
		},
	}
}

func (s *ChatService) streamResponseExtras(
	ctx context.Context,
	prepared *PreparedChat,
	messages []llm.Message,
) (string, *llm.Usage, error) {
	var content strings.Builder
	onDelta := func(delta string) error {
		content.WriteString(delta)
		return nil
	}
	if prepared.agent.Type == model.AgentTypeThirdParty {
		usage, err := s.thirdParty.Stream(ctx, prepared.agent.Config.WebhookURL, llm.WebhookRequest{
			SessionID: prepared.session.ID,
			UserID:    prepared.userID,
			AgentID:   prepared.agent.ID,
			Messages:  messages,
			Stream:    true,
			MaxTokens: responseExtrasMaxTokens,
		}, onDelta)
		return content.String(), usage, err
	}
	if prepared.model == nil || s.llm == nil {
		return "", nil, errors.New("response extras model is not configured")
	}
	maxTokens := responseExtrasMaxTokens
	if prepared.model.MaxTokens > 0 && prepared.model.MaxTokens < maxTokens {
		maxTokens = prepared.model.MaxTokens
	}
	result, err := s.llm.StreamChat(ctx, llm.ChatParams{
		BaseURL:     prepared.model.BaseURL,
		APIKey:      prepared.model.APIKey,
		Model:       prepared.model.Model,
		Temperature: 0.2,
		MaxTokens:   maxTokens,
		Messages:    messages,
	}, onDelta)
	if result == nil {
		if err == nil {
			err = errors.New("response extras returned an empty stream result")
		}
		return content.String(), nil, err
	}
	return content.String(), result.Usage, err
}

func (s *ChatService) logResponseExtrasFailure(prepared *PreparedChat, stage string) {
	logger := s.logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.Warn("response extras generation failed", "sessionId", prepared.session.ID, "stage", stage)
}
