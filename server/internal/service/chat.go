package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/pkg/llm"
	"ai-chat-server/internal/pkg/sse"
	"ai-chat-server/internal/repository"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
)

type ChatRequest struct {
	SessionID  string `json:"sessionId"`
	AgentID    string `json:"agentId"`
	Content    string `json:"content"`
	OutputMode string `json:"outputMode"`
	Regenerate bool   `json:"regenerate"`
}

type PreparedChat struct {
	userID  string
	request ChatRequest
	session *model.Session
	agent   *model.Agent
	model   *model.ModelConfig
}

// ToolExecutor is the extension point for function, MCP and HTTP tool execution.
// A future tool-call loop can resolve Agent.Tools and dispatch to this interface.
type ToolExecutor interface {
	Execute(ctx context.Context, tool model.ToolPlugin, arguments string) (string, error)
}

// ThirdPartyAdapter isolates the webhook protocol from the built-in OpenAI flow.
type ThirdPartyAdapter interface {
	Stream(ctx context.Context, webhookURL string, request llm.WebhookRequest, onDelta func(string) error) (*llm.Usage, error)
}

type openAIWebhookAdapter struct {
	client *llm.Client
}

func (a *openAIWebhookAdapter) Stream(ctx context.Context, webhookURL string, request llm.WebhookRequest, onDelta func(string) error) (*llm.Usage, error) {
	// Extension point: replace this adapter when a third party uses another protocol.
	return a.client.StreamWebhook(ctx, webhookURL, request, onDelta)
}

type EventRecorder interface {
	Record(ctx context.Context, event *model.RequestEvent) error
}

type ChatService struct {
	sessions        *repository.SessionRepository
	messages        *repository.MessageRepository
	agents          *AgentService
	llm             *llm.Client
	thirdParty      ThirdPartyAdapter
	toolRuntime     ToolRuntime
	toolRepo        *repository.ToolRepository
	eventRecorder   EventRecorder
	contextWindow   int
	useSingleflight bool
	regenerations   singleflight.Group
	logger          *slog.Logger
}

func NewChatService(
	sessions *repository.SessionRepository,
	messages *repository.MessageRepository,
	agents *AgentService,
	llmClient *llm.Client,
	contextWindow int,
	useSingleflight bool,
	logger *slog.Logger,
) *ChatService {
	return &ChatService{
		sessions:        sessions,
		messages:        messages,
		agents:          agents,
		llm:             llmClient,
		thirdParty:      &openAIWebhookAdapter{client: llmClient},
		contextWindow:   contextWindow,
		useSingleflight: useSingleflight,
		logger:          logger,
	}
}

// SetToolRuntime enables repository-backed tools for built-in OpenAI-compatible agents.
// A nil runtime preserves the plain chat behavior.
func (s *ChatService) SetToolRuntime(runtime ToolRuntime) {
	s.toolRuntime = runtime
}

// SetEventRecorder is an optional integration point. A nil recorder disables LLM events.
func (s *ChatService) SetEventRecorder(recorder EventRecorder) {
	s.eventRecorder = recorder
}

// SetToolRepo injects the tool plugin repository for MCP lab dispatch lookups.
func (s *ChatService) SetToolRepo(repo *repository.ToolRepository) {
	s.toolRepo = repo
}

func (s *ChatService) Prepare(ctx context.Context, userID string, request ChatRequest) (*PreparedChat, error) {
	request.SessionID = strings.TrimSpace(request.SessionID)
	request.AgentID = strings.TrimSpace(request.AgentID)
	outputMode, err := normalizeOutputMode(request.OutputMode)
	if err != nil {
		return nil, err
	}
	request.OutputMode = outputMode
	if request.SessionID == "" || request.AgentID == "" {
		return nil, fmt.Errorf("%w: sessionId 和 agentId 不能为空", ErrInvalidParameter)
	}
	if !request.Regenerate && strings.TrimSpace(request.Content) == "" {
		return nil, fmt.Errorf("%w: content 不能为空", ErrInvalidParameter)
	}
	if utf8.RuneCountInString(request.Content) > 20000 {
		return nil, fmt.Errorf("%w: content 不能超过 20000 字", ErrInvalidParameter)
	}
	session, err := s.sessions.GetByIDForUser(ctx, request.SessionID, userID)
	if err != nil {
		return nil, repositoryError(err)
	}
	if session.AgentID != request.AgentID {
		return nil, fmt.Errorf("%w: agentId 与会话绑定的智能体不一致", ErrInvalidParameter)
	}
	agent, err := s.agents.GetEnabledAgent(ctx, request.AgentID)
	if err != nil {
		return nil, err
	}
	prepared := &PreparedChat{userID: userID, request: request, session: session, agent: agent}
	switch agent.Type {
	case model.AgentTypeBuiltin:
		modelConfig, modelErr := s.agents.GetModel(ctx, agent.ModelID)
		if modelErr != nil {
			return nil, modelErr
		}
		if !modelConfig.Enabled {
			return nil, fmt.Errorf("%w: 模型已停用", ErrForbidden)
		}
		prepared.model = modelConfig
	case model.AgentTypeThirdParty:
		if agent.Config == nil || agent.Config.WebhookURL == "" {
			return nil, fmt.Errorf("%w: 第三方智能体未配置 webhookUrl", ErrInvalidParameter)
		}
	case model.AgentTypeMCP:
		if agent.Config == nil || agent.Config.ToolPlugin == "" || agent.Config.ToolName == "" {
			return nil, fmt.Errorf("%w: MCP 智能体未配置 toolPlugin/toolName", ErrInvalidParameter)
		}
	default:
		return nil, fmt.Errorf("%w: 不支持的智能体类型", ErrInvalidParameter)
	}
	return prepared, nil
}

type chatRunResult struct {
	messageID string
	execution *model.ExecutionSummary
	done      sse.Event
}

func (s *ChatService) Stream(ctx context.Context, prepared *PreparedChat, emit func(sse.Event) error) error {
	var runResult chatRunResult
	if prepared.request.Regenerate && s.useSingleflight {
		key := "regenerate:" + prepared.session.ID
		resultChannel := s.regenerations.DoChan(key, func() (any, error) {
			return s.run(ctx, prepared, emit)
		})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case shared := <-resultChannel:
			if shared.Err != nil {
				return shared.Err
			}
			var ok bool
			runResult, ok = shared.Val.(chatRunResult)
			if !ok || runResult.messageID == "" || runResult.execution == nil {
				return fmt.Errorf("invalid regenerate result")
			}
		}
	} else {
		var err error
		runResult, err = s.run(ctx, prepared, emit)
		if err != nil {
			return err
		}
	}
	return emit(runResult.done)
}

func (s *ChatService) run(ctx context.Context, prepared *PreparedChat, emit func(sse.Event) error) (chatRunResult, error) {
	// MCP passthrough path: bypass LLM entirely, directly dispatch one MCP tool.
	if prepared.agent.Type == model.AgentTypeMCP {
		return s.runMCPPassthrough(ctx, prepared, emit)
	}

	reporter := newRunReporter(prepared.request.OutputMode, emit)
	if err := reporter.start(); err != nil {
		return chatRunResult{}, err
	}
	if err := reporter.startStep(executionStepParse, "应用输出模式与复杂度规则"); err != nil {
		return chatRunResult{}, err
	}
	policy, err := ResolveOutputPolicy(prepared.request)
	if err != nil {
		_ = reporter.finishStep(executionStepParse, false)
		return chatRunResult{}, err
	}
	if err = reporter.applyPolicy(policy); err != nil {
		_ = reporter.finishStep(executionStepParse, false)
		return chatRunResult{}, err
	}
	if err = reporter.completeStep(executionStepParse, fmt.Sprintf("输出模式：%s；任务层级：%s", outputModeLabel(policy.OutputMode), complexityLabel(policy.Complexity))); err != nil {
		return chatRunResult{}, err
	}

	if err = reporter.startStep(executionStepContext, "整理会话消息与模型指令"); err != nil {
		return chatRunResult{}, err
	}
	newTitle := ""
	if prepared.request.Regenerate {
		if err = s.messages.DeleteLastAssistant(ctx, prepared.session.ID); err != nil {
			_ = reporter.finishStep(executionStepContext, IsRequestCanceled(ctx, err))
			return chatRunResult{}, err
		}
	} else {
		userMessage := &model.Message{
			SessionID: prepared.session.ID,
			Role:      model.MessageRoleUser,
			Content:   prepared.request.Content,
			Status:    model.MessageStatusDone,
		}
		if err = s.messages.Create(ctx, userMessage); err != nil {
			_ = reporter.finishStep(executionStepContext, IsRequestCanceled(ctx, err))
			return chatRunResult{}, err
		}
		if prepared.session.Title == "新对话" {
			newTitle = titleFromContent(prepared.request.Content)
		}
	}

	history, err := s.messages.Recent(ctx, prepared.session.ID, s.contextWindow)
	if err != nil {
		_ = reporter.finishStep(executionStepContext, IsRequestCanceled(ctx, err))
		return chatRunResult{}, err
	}
	if len(history) == 0 {
		err = fmt.Errorf("%w: 没有可用于重新生成的上下文", ErrInvalidParameter)
		_ = reporter.finishStep(executionStepContext, false)
		return chatRunResult{}, err
	}
	systemParts := make([]string, 0, 2)
	if strings.TrimSpace(prepared.agent.SystemPrompt) != "" {
		systemParts = append(systemParts, prepared.agent.SystemPrompt)
	}
	systemParts = append(systemParts, policy.SystemInstruction)
	llmMessages := make([]llm.Message, 0, len(history)+1)
	llmMessages = append(llmMessages, llm.Message{
		Role: model.MessageRoleSystem, Content: strings.Join(systemParts, "\n\n"),
	})
	for i := range history {
		llmMessages = append(llmMessages, llm.Message{Role: history[i].Role, Content: history[i].Content})
	}
	if err = reporter.completeStep(executionStepContext, fmt.Sprintf("上下文消息：%d 条", len(history))); err != nil {
		return chatRunResult{}, err
	}

	modelDetail := "接入：第三方智能体"
	if prepared.model != nil {
		modelDetail = "模型：" + prepared.model.Model
	}
	if err = reporter.startStep(executionStepGenerate, modelDetail); err != nil {
		return chatRunResult{}, err
	}
	assistant := &model.Message{
		SessionID: prepared.session.ID,
		Role:      model.MessageRoleAssistant,
		Status:    model.MessageStatusStreaming,
	}
	if err = s.messages.Create(ctx, assistant); err != nil {
		_ = reporter.finishStep(executionStepGenerate, IsRequestCanceled(ctx, err))
		return chatRunResult{}, err
	}

	var content strings.Builder
	onDelta := func(delta string) error {
		content.WriteString(delta)
		return emit(sse.Event{Type: "delta", Content: delta})
	}
	llmStarted := time.Now()
	var sources []model.WebSource
	usage, streamErr := s.streamUpstream(ctx, prepared, llmMessages, onDelta, &sources)
	llmErr := streamErr
	llmDuration := time.Since(llmStarted)
	status := model.MessageStatusDone
	if streamErr != nil {
		status = model.MessageStatusError
		cancelled := IsRequestCanceled(ctx, streamErr)
		_ = reporter.finishStep(executionStepGenerate, cancelled)
		if cancelled && content.Len() > 0 {
			status = model.MessageStatusDone
		}
	} else if strings.TrimSpace(content.String()) == "" {
		streamErr = ErrEmptyModelResponse
		llmErr = streamErr
		status = model.MessageStatusError
		_ = reporter.finishStep(executionStepGenerate, false)
	} else if err = reporter.completeStep(executionStepGenerate, modelDetail); err != nil {
		streamErr = err
		status = model.MessageStatusError
	}

	if streamErr == nil && status == model.MessageStatusDone {
		question := latestUserQuestion(history, prepared.request.Content)
		thoughtSummary, suggestedQuestions, extraUsage := s.generateResponseExtras(ctx, prepared, question, content.String())
		usage = accumulateUsage(usage, extraUsage)
		reporter.setResponseMetadata(sources, thoughtSummary, suggestedQuestions)
	}
	execution := reporter.snapshot()
	// The request context may already be canceled; persistence must still finish.
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err = s.messages.UpdateExecutionResult(persistCtx, assistant.ID, content.String(), status, execution); err != nil {
		s.logger.Error("persist assistant message failed", "messageId", assistant.ID, "error", err)
		if streamErr == nil {
			streamErr = err
		}
	}
	if err = s.sessions.Touch(persistCtx, prepared.session.ID, newTitle); err != nil {
		s.logger.Error("touch session failed", "sessionId", prepared.session.ID, "error", err)
		if streamErr == nil {
			streamErr = err
		}
	}
	s.recordLLMEvent(persistCtx, prepared, usage, llmErr, llmDuration)
	result := chatRunResult{messageID: assistant.ID, execution: execution}
	if streamErr == nil {
		result.done = reporter.doneEvent(assistant.ID)
	}
	return result, streamErr
}

// runMCPPassthrough bypasses the LLM and directly dispatches one MCP tool
// whose result is streamed back as the assistant's reply. The tool is looked
// up by namespaced name (plugin_server_tool) and called once per user turn.
func (s *ChatService) runMCPPassthrough(ctx context.Context, prepared *PreparedChat, emit func(sse.Event) error) (chatRunResult, error) {
	if s.toolRuntime == nil {
		return chatRunResult{}, fmt.Errorf("%w: 服务未启用工具运行时", ErrInvalidParameter)
	}
	if prepared.request.Regenerate {
		if err := s.messages.DeleteLastAssistant(ctx, prepared.session.ID); err != nil {
			return chatRunResult{}, err
		}
	} else {
		userMessage := &model.Message{
			SessionID: prepared.session.ID,
			Role:      model.MessageRoleUser,
			Content:   prepared.request.Content,
			Status:    model.MessageStatusDone,
		}
		if err := s.messages.Create(ctx, userMessage); err != nil {
			return chatRunResult{}, err
		}
	}

	assistant := &model.Message{
		SessionID: prepared.session.ID,
		Role:      model.MessageRoleAssistant,
		Status:    model.MessageStatusStreaming,
	}
	if err := s.messages.Create(ctx, assistant); err != nil {
		return chatRunResult{}, err
	}

	args, err := buildMCPPassthroughArguments(prepared.agent.Config.ToolArgKey, prepared.request.Content)
	if err != nil {
		_ = s.messages.UpdateExecutionResult(context.Background(), assistant.ID, "", model.MessageStatusError, nil)
		return chatRunResult{}, err
	}

	toolset, buildErr := s.toolRuntime.Build(ctx, []string{prepared.agent.Config.ToolPlugin})
	if toolset != nil {
		defer func() { _ = toolset.Close() }()
	}
	if buildErr != nil || toolset == nil {
		msg := "MCP 工具插件初始化失败"
		if buildErr != nil {
			msg = buildErr.Error()
		}
		_ = s.messages.UpdateExecutionResult(context.Background(), assistant.ID, msg, model.MessageStatusError, nil)
		return chatRunResult{}, fmt.Errorf("%w: %s", ErrInvalidParameter, msg)
	}

	fullToolName, matchErr := findToolName(toolset.Declarations(), prepared.agent.Config.ToolName)
	if matchErr != nil {
		_ = s.messages.UpdateExecutionResult(context.Background(), assistant.ID, matchErr.Error(), model.MessageStatusError, nil)
		return chatRunResult{}, matchErr
	}

	var content strings.Builder
	start := time.Now()
	raw, dispatchErr := toolset.Dispatch(ctx, fullToolName, args)
	duration := time.Since(start)
	if dispatchErr != nil {
		streamErr := dispatchErr
		_ = s.messages.UpdateExecutionResult(context.Background(), assistant.ID, "", model.MessageStatusError, nil)
		return chatRunResult{}, streamErr
	}
	text := extractMCPPassthroughText(raw)
	content.WriteString(text)

	status := model.MessageStatusDone
	if strings.TrimSpace(text) == "" {
		status = model.MessageStatusError
	}

	execution := &model.ExecutionSummary{
		Version:    1,
		RunID:      newRunID(),
		OutputMode: prepared.request.OutputMode,
		Complexity: "standard",
		Decision:   "mcp-passthrough",
		Steps: []model.ExecutionStep{
			{
				ID:         "dispatch-mcp",
				Title:      "调用 MCP 工具",
				Detail:     fullToolName,
				Status:     executionStepCompleted,
				DurationMs: duration.Milliseconds(),
			},
		},
	}

	if err := emit(sse.Event{Type: "run.started", MessageID: assistant.ID, RunID: execution.RunID}); err != nil {
		return chatRunResult{}, err
	}
	if err := emit(sse.Event{Type: "run.completed", MessageID: assistant.ID, RunID: execution.RunID}); err != nil {
		return chatRunResult{}, err
	}
	if text != "" {
		chunks := splitTextIntoChunks(text, 500)
		for _, chunk := range chunks {
			if err := emit(sse.Event{Type: "delta", Content: chunk, MessageID: assistant.ID}); err != nil {
				return chatRunResult{}, err
			}
		}
	}

	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.messages.UpdateExecutionResult(persistCtx, assistant.ID, content.String(), status, execution); err != nil {
		s.logger.Error("persist mcp passthrough message failed", "messageId", assistant.ID, "error", err)
	}
	if err := s.sessions.Touch(persistCtx, prepared.session.ID, ""); err != nil {
		s.logger.Error("touch session failed", "sessionId", prepared.session.ID, "error", err)
	}

	return chatRunResult{
		messageID: assistant.ID,
		execution: execution,
		done: sse.Event{Type: "done", MessageID: assistant.ID, Execution: execution},
	}, nil
}

// DispatchMCPResult is the synchronous response returned by the MCP lab endpoint.
type DispatchMCPResult struct {
	Content    string `json:"content"`
	ToolName   string `json:"toolName"`
	DurationMs int64  `json:"durationMs"`
	RawResult  any    `json:"rawResult,omitempty"`
}

// DispatchMCP is a synchronous (non-streaming) dispatch entry point used by
// the MCP lab API. It validates the tool plugin, builds a toolset, dispatches
// the requested tool once, and returns the extracted text result.
func (s *ChatService) DispatchMCP(ctx context.Context, toolPluginID, toolName, toolArgKey, content string, extraArgs map[string]any) (*DispatchMCPResult, error) {
	if s.toolRuntime == nil {
		return nil, fmt.Errorf("%w: 服务未启用工具运行时", ErrInvalidParameter)
	}
	if s.toolRepo == nil {
		return nil, fmt.Errorf("%w: 服务未启用工具仓库", ErrInvalidParameter)
	}
	if strings.TrimSpace(toolPluginID) == "" {
		return nil, fmt.Errorf("%w: toolPluginId 不能为空", ErrInvalidParameter)
	}

	// Validate tool plugin exists, is of type "mcp", and is enabled.
	plugin, err := s.toolRepo.GetByID(ctx, toolPluginID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: 工具插件不存在", ErrInvalidParameter)
		}
		return nil, err
	}
	if plugin.Type != "mcp" {
		return nil, fmt.Errorf("%w: 工具插件类型不是 mcp", ErrInvalidParameter)
	}
	if !plugin.Enabled {
		return nil, fmt.Errorf("%w: 工具插件已停用", ErrInvalidParameter)
	}

	// 构造 args：优先用完整 args 对象（来自表单）；否则 fallback 到旧单参数模式
	var args string
	if len(extraArgs) > 0 {
		args, err = marshalToolArguments(extraArgs)
	} else if strings.TrimSpace(content) != "" {
		args, err = buildMCPPassthroughArguments(toolArgKey, content)
	} else {
		return nil, fmt.Errorf("%w: 请提供参数 args 或 content", ErrInvalidParameter)
	}
	if err != nil {
		return nil, err
	}

	toolset, buildErr := s.toolRuntime.Build(ctx, []string{toolPluginID})
	if toolset != nil {
		defer func() { _ = toolset.Close() }()
	}
	if buildErr != nil || toolset == nil {
		msg := "MCP 工具插件初始化失败"
		if buildErr != nil {
			msg = buildErr.Error()
		}
		return nil, fmt.Errorf("%w: %s", ErrInvalidParameter, msg)
	}

	fullToolName, matchErr := findToolName(toolset.Declarations(), toolName)
	if matchErr != nil {
		return nil, matchErr
	}

	start := time.Now()
	raw, dispatchErr := toolset.Dispatch(ctx, fullToolName, args)
	duration := time.Since(start)
	if dispatchErr != nil {
		return nil, dispatchErr
	}
	text := extractMCPPassthroughText(raw)

	var rawResult any
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &rawResult); err != nil {
			rawResult = raw
		}
	}

	return &DispatchMCPResult{
		Content:    text,
		ToolName:   fullToolName,
		DurationMs: duration.Milliseconds(),
		RawResult:  rawResult,
	}, nil
}

func findToolName(declarations []llm.Tool, rawToolName string) (string, error) {
	if rawToolName == "" {
		return "", fmt.Errorf("%w: MCP 智能体未配置 toolName", ErrInvalidParameter)
	}
	for _, declaration := range declarations {
		if declaration.Function.Name == rawToolName {
			return rawToolName, nil
		}
	}
	// Fallback: allow matching either the raw name (e.g. "chat") as a suffix of
	// the namespaced tool name (e.g. "myplugin_myserver_chat") or exact.
	suffix := "_" + rawToolName
	for _, declaration := range declarations {
		if strings.HasSuffix(declaration.Function.Name, suffix) {
			return declaration.Function.Name, nil
		}
	}
	return "", fmt.Errorf("%w: 工具插件中找不到名为 %q 的工具", ErrInvalidParameter, rawToolName)
}

func buildMCPPassthroughArguments(argKey, content string) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return "", fmt.Errorf("%w: 发送内容不能为空", ErrInvalidParameter)
	}
	key := strings.TrimSpace(argKey)
	if key == "" {
		key = "message"
	}
	payload := map[string]any{key: content}
	return marshalToolArguments(payload)
}

func extractMCPPassthroughText(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	value, ok := decodeToolJSON(raw)
	if !ok {
		return raw
	}
	return extractMCPTextResult(value)
}

func extractMCPTextResult(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []any:
		var parts []string
		for _, item := range typed {
			parts = append(parts, extractMCPTextResult(item))
		}
		return strings.Join(parts, "\n")
	case map[string]any:
		if texts, ok := typed["content"].([]any); ok {
			var parts []string
			for _, item := range texts {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				if text, ok := m["text"].(string); ok {
					parts = append(parts, text)
				}
			}
			if len(parts) > 0 {
				return strings.Join(parts, "\n")
			}
		}
		if structured, ok := typed["structuredContent"]; ok {
			return extractMCPTextResult(structured)
		}
		return ""
	default:
		return ""
	}
}

func splitTextIntoChunks(text string, maxSize int) []string {
	if len(text) <= maxSize {
		return []string{text}
	}
	var chunks []string
	for len(text) > 0 {
		cut := maxSize
		if len(text) < cut {
			cut = len(text)
		}
		chunks = append(chunks, text[:cut])
		text = text[cut:]
	}
	return chunks
}

func marshalToolArguments(payload map[string]any) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func newRunID() string {
	return model.NewID()
}

const (
	OutputModeConcise  = "concise"
	OutputModeBalanced = "balanced"
	OutputModeDetailed = "detailed"

	ComplexityStandard = "standard"
	ComplexityComplex  = "complex"

	complexRequestRuneThreshold = 800

	executionStepParse    = "parse-request"
	executionStepContext  = "organize-context"
	executionStepGenerate = "generate-answer"

	executionStepPending   = "pending"
	executionStepRunning   = "running"
	executionStepCompleted = "completed"
	executionStepFailed    = "failed"
	executionStepCancelled = "cancelled"
)

var complexTaskKeywords = [...]string{
	"系统设计", "架构设计", "根因分析", "对比分析", "竞品分析", "复杂度分析",
	"性能优化", "代码审查", "重构方案", "多步骤", "分步骤", "设计并实现", "调研报告",
	"system design", "architecture design", "root cause analysis", "comparative analysis",
	"performance optimization", "code review", "refactoring plan", "step by step",
}

type OutputPolicy struct {
	OutputMode        string
	Complexity        string
	SystemInstruction string
	Decision          string
}

func normalizeOutputMode(mode string) (string, error) {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return OutputModeBalanced, nil
	}
	switch mode {
	case OutputModeConcise, OutputModeBalanced, OutputModeDetailed:
		return mode, nil
	default:
		return "", fmt.Errorf("%w: outputMode 仅支持 concise、balanced、detailed", ErrInvalidParameter)
	}
}

// ResolveOutputPolicy uses only request length and explicit keywords, not semantic inference.
func ResolveOutputPolicy(request ChatRequest) (OutputPolicy, error) {
	mode, err := normalizeOutputMode(request.OutputMode)
	if err != nil {
		return OutputPolicy{}, err
	}
	runeCount := utf8.RuneCountInString(request.Content)
	complexity := ComplexityStandard
	matchedKeyword := ""
	lowerContent := strings.ToLower(request.Content)
	for _, keyword := range complexTaskKeywords {
		if strings.Contains(lowerContent, keyword) {
			complexity = ComplexityComplex
			matchedKeyword = keyword
			break
		}
	}
	if runeCount >= complexRequestRuneThreshold {
		complexity = ComplexityComplex
	}
	keywordDecision := "未命中复杂任务关键词"
	if matchedKeyword != "" {
		keywordDecision = fmt.Sprintf("命中复杂任务关键词“%s”", matchedKeyword)
	}
	policy := OutputPolicy{
		OutputMode: mode,
		Complexity: complexity,
		Decision: fmt.Sprintf(
			"输出策略：%s；任务层级：%s。判定依据：请求 %d 字，%s。",
			outputModeLabel(mode), complexityLabel(complexity), runeCount, keywordDecision,
		),
	}
	policy.SystemInstruction = buildOutputSystemInstruction(mode, complexity)
	return policy, nil
}

func outputModeLabel(mode string) string {
	switch mode {
	case OutputModeConcise:
		return "简洁"
	case OutputModeDetailed:
		return "详细"
	default:
		return "均衡"
	}
}

func complexityLabel(complexity string) string {
	if complexity == ComplexityComplex {
		return "复杂任务"
	}
	return "标准任务"
}

func buildOutputSystemInstruction(mode, complexity string) string {
	var instruction strings.Builder
	instruction.WriteString("【严格输出规范，必须遵守】\n")
	instruction.WriteString("1. 结论优先：首行直接给出核心结论或答案；如果是问答，第一句话必须直接回答，不能先铺垫。\n")
	instruction.WriteString("2. 长度控制：优先用短句、列表而非长段落。删除所有客套话（如“好的，让我来分析一下”、“希望对你有帮助”、“如果还有问题请随时问我”等），删除所有“下面我将从几个方面介绍”这类过渡句。\n")
	instruction.WriteString("3. 及时停止：当用户问题已经被完整回答时，立刻停止输出，不要追加任何额外内容（如示例、免责声明、相关建议、引申话题等）。\n")
	instruction.WriteString("4. 工具结果直出：如果调用了工具，直接用工具返回的数据回答用户问题，不要复述工具调用过程或解释工具的工作原理。\n")
	instruction.WriteString("5. 不伪造：不臆造事实、数据、来源或执行过程；不确定时如实说明“不确定”或“信息不足”，不要编造。\n")
	switch mode {
	case OutputModeConcise:
		instruction.WriteString("6. 简洁模式：回答控制在 100-200 字，只保留结论 + 2-3 个关键点，不用 Markdown 标题（直接用项目符号或换行）。\n")
	case OutputModeDetailed:
		instruction.WriteString("6. 详细模式：结论之后补充关键依据、边界条件和执行步骤，但仍须避免冗长，信息完整即停止。\n")
	default:
		instruction.WriteString("6. 均衡模式：结论之后补充支撑结论的关键依据，控制在 300-500 字，信息充分即停止。\n")
	}
	if complexity == ComplexityComplex {
		instruction.WriteString("7. 复杂任务：按“核心结论 → 关键依据/可执行步骤 → 可选附录”组织，附录仅在确有补充价值时提供。\n")
	}
	instruction.WriteString("8. 回答完成后立即停止，不要追加任何内容。\n")
	return instruction.String()
}

type runReporter struct {
	mu      sync.Mutex
	emit    func(sse.Event) error
	summary model.ExecutionSummary
	seq     uint64
	started map[string]time.Time
}

func newRunReporter(outputMode string, emit func(sse.Event) error) *runReporter {
	if strings.TrimSpace(outputMode) == "" {
		outputMode = OutputModeBalanced
	}
	runID := model.NewID()
	return &runReporter{
		emit: emit,
		summary: model.ExecutionSummary{
			Version:    1,
			RunID:      runID,
			OutputMode: outputMode,
			Steps: []model.ExecutionStep{
				{ID: executionStepParse, Title: "解析请求", Status: executionStepPending},
				{ID: executionStepContext, Title: "组织上下文", Status: executionStepPending},
				{ID: executionStepGenerate, Title: "生成回答", Status: executionStepPending},
			},
		},
		started: make(map[string]time.Time, 3),
	}
}

func (r *runReporter) nextEventLocked(eventType string) sse.Event {
	r.seq++
	return sse.Event{Type: eventType, V: 1, RunID: r.summary.RunID, Seq: r.seq}
}

func (r *runReporter) start() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	event := r.nextEventLocked("run.started")
	event.OutputMode = r.summary.OutputMode
	return r.emit(event)
}

func (r *runReporter) applyPolicy(policy OutputPolicy) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.summary.OutputMode = policy.OutputMode
	r.summary.Complexity = policy.Complexity
	r.summary.Decision = policy.Decision
	event := r.nextEventLocked("decision.summary")
	event.OutputMode = policy.OutputMode
	event.Complexity = policy.Complexity
	event.Decision = policy.Decision
	return r.emit(event)
}

func (r *runReporter) startStep(id, detail string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	step, err := r.stepLocked(id)
	if err != nil {
		return err
	}
	if step.Status != executionStepPending {
		return fmt.Errorf("execution step %s cannot start from %s", id, step.Status)
	}
	step.Status = executionStepRunning
	step.Detail = detail
	step.DurationMs = 0
	r.started[id] = time.Now()
	return r.emitStepLocked(*step)
}

func (r *runReporter) completeStep(id, detail string) error {
	return r.endStep(id, executionStepCompleted, detail)
}

func (r *runReporter) finishStep(id string, cancelled bool) error {
	status := executionStepFailed
	detail := "阶段执行失败"
	if cancelled {
		status = executionStepCancelled
		detail = "阶段执行已取消"
	}
	return r.endStep(id, status, detail)
}

func (r *runReporter) endStep(id, status, detail string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	step, err := r.stepLocked(id)
	if err != nil {
		return err
	}
	if step.Status != executionStepRunning {
		return fmt.Errorf("execution step %s cannot finish from %s", id, step.Status)
	}
	startedAt, ok := r.started[id]
	if !ok {
		return fmt.Errorf("execution step %s has no start time", id)
	}
	step.Status = status
	step.Detail = detail
	step.DurationMs = time.Since(startedAt).Milliseconds()
	return r.emitStepLocked(*step)
}

func (r *runReporter) stepLocked(id string) (*model.ExecutionStep, error) {
	for i := range r.summary.Steps {
		if r.summary.Steps[i].ID == id {
			return &r.summary.Steps[i], nil
		}
	}
	return nil, fmt.Errorf("unknown execution step %s", id)
}

func (r *runReporter) emitStepLocked(step model.ExecutionStep) error {
	event := r.nextEventLocked("step.updated")
	stepCopy := step
	event.Step = &stepCopy
	return r.emit(event)
}

func (r *runReporter) setResponseMetadata(sources []model.WebSource, thoughtSummary string, suggestedQuestions []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.summary.Sources = append([]model.WebSource(nil), sources...)
	r.summary.ThoughtSummary = thoughtSummary
	r.summary.SuggestedQuestions = append([]string(nil), suggestedQuestions...)
}

func (r *runReporter) snapshot() *model.ExecutionSummary {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneExecutionSummary(r.summary)
}

func (r *runReporter) doneEvent(messageID string) sse.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	event := r.nextEventLocked("done")
	event.MessageID = messageID
	event.Execution = cloneExecutionSummary(r.summary)
	return event
}

func cloneExecutionSummary(summary model.ExecutionSummary) *model.ExecutionSummary {
	cloned := summary
	cloned.Steps = append([]model.ExecutionStep(nil), summary.Steps...)
	cloned.Sources = append([]model.WebSource(nil), summary.Sources...)
	cloned.SuggestedQuestions = append([]string(nil), summary.SuggestedQuestions...)
	return &cloned
}

func (s *ChatService) recordLLMEvent(ctx context.Context, prepared *PreparedChat, usage *llm.Usage, streamErr error, duration time.Duration) {
	if s.eventRecorder == nil {
		return
	}
	statusCode := http.StatusOK
	if streamErr != nil {
		statusCode = http.StatusInternalServerError
	}
	userID := prepared.userID
	event := &model.RequestEvent{
		Kind:          model.EventKindLLM,
		UserID:        &userID,
		SessionID:     prepared.session.ID,
		Module:        "chat",
		Action:        "completion",
		Route:         "/api/v1/chat/completions",
		Method:        http.MethodPost,
		StatusCode:    statusCode,
		DurationMs:    duration.Milliseconds(),
		UsageReported: usage != nil,
	}
	if prepared.model != nil {
		event.Model = prepared.model.Model
	}
	if usage != nil {
		promptTokens := usage.PromptTokens
		completionTokens := usage.CompletionTokens
		totalTokens := usage.TotalTokens
		event.PromptTokens = &promptTokens
		event.CompletionTokens = &completionTokens
		event.TotalTokens = &totalTokens
	}
	if err := s.eventRecorder.Record(ctx, event); err != nil {
		logger := s.logger
		if logger == nil {
			logger = slog.Default()
		}
		logger.Error("record llm event failed", "sessionId", prepared.session.ID, "error", err)
	}
}

const (
	maxToolInteractionRounds = 3
	maxToolDispatchCalls     = 8

	toolDispatchErrorResult = `{"ok":false,"error":"工具调用失败"}`
	toolCallLimitResult     = `{"ok":false,"error":"工具调用次数已达上限，本次调用未执行"}`
)

func (s *ChatService) streamUpstream(
	ctx context.Context,
	prepared *PreparedChat,
	messages []llm.Message,
	onDelta func(string) error,
	sources *[]model.WebSource,
) (*llm.Usage, error) {
	if prepared.agent.Type == model.AgentTypeThirdParty {
		return s.thirdParty.Stream(ctx, prepared.agent.Config.WebhookURL, llm.WebhookRequest{
			SessionID: prepared.session.ID,
			UserID:    prepared.userID,
			AgentID:   prepared.agent.ID,
			Messages:  messages,
			Stream:    true,
		}, onDelta)
	}
	maxTokens := prepared.model.MaxTokens
	switch prepared.request.OutputMode {
	case OutputModeConcise:
		if maxTokens > 1024 {
			maxTokens = 1024
		}
	case OutputModeBalanced:
		if maxTokens > 2048 {
			maxTokens = 2048
		}
	default:
		if maxTokens > 4096 {
			maxTokens = 4096
		}
	}
	params := llm.ChatParams{
		BaseURL:     prepared.model.BaseURL,
		APIKey:      prepared.model.APIKey,
		Model:       prepared.model.Model,
		Temperature: prepared.model.Temperature,
		MaxTokens:   maxTokens,
		Messages:    messages,
	}
	if s.toolRuntime == nil || len(prepared.agent.Tools) == 0 {
		return s.streamBuiltInOnce(ctx, params, onDelta)
	}
	return s.streamBuiltInWithTools(ctx, prepared, params, onDelta, sources)
}

func (s *ChatService) streamBuiltInOnce(ctx context.Context, params llm.ChatParams, onDelta func(string) error) (*llm.Usage, error) {
	result, err := s.llm.StreamChat(ctx, params, onDelta)
	if result == nil {
		if err == nil {
			err = errors.New("llm returned an empty stream result")
		}
		return nil, err
	}
	return result.Usage, err
}

func (s *ChatService) streamBuiltInWithTools(
	ctx context.Context,
	prepared *PreparedChat,
	params llm.ChatParams,
	onDelta func(string) error,
	sources *[]model.WebSource,
) (*llm.Usage, error) {
	toolset, buildErr := s.toolRuntime.Build(ctx, prepared.agent.Tools)
	if toolset != nil {
		defer s.closeToolset(toolset)
	}
	if buildErr != nil {
		return nil, buildErr
	}
	if toolset == nil {
		return nil, errors.New("tool runtime returned an empty toolset")
	}

	declarations := toolset.Declarations()
	unavailable := toolset.Unavailable()
	params.Messages = append([]llm.Message(nil), params.Messages...)
	params.Messages = appendToolSystemInstruction(params.Messages, len(declarations) > 0, unavailable)
	if len(declarations) == 0 {
		return s.streamBuiltInOnce(ctx, params, onDelta)
	}
	params.Tools = declarations
	params.ToolChoice = "auto"

	var totalUsage *llm.Usage
	toolRound := 0
	dispatchCount := 0
	toolsEnabled := true
	for {
		result, streamErr := s.llm.StreamChat(ctx, params, onDelta)
		if result != nil {
			totalUsage = accumulateUsage(totalUsage, result.Usage)
		}
		if streamErr != nil {
			return totalUsage, streamErr
		}
		if result == nil {
			return totalUsage, errors.New("llm returned an empty stream result")
		}
		if !toolsEnabled || len(result.ToolCalls) == 0 {
			if toolRound > 0 && strings.TrimSpace(result.Content) == "" {
				return totalUsage, ErrEmptyModelResponse
			}
			return totalUsage, nil
		}

		toolRound++
		calls := normalizeToolCalls(result.ToolCalls, toolRound)
		params.Messages = append(params.Messages, llm.Message{
			Role:      model.MessageRoleAssistant,
			Content:   result.Content,
			ToolCalls: calls,
		})
		for _, call := range calls {
			if err := ctx.Err(); err != nil {
				return totalUsage, err
			}
			toolContent := toolCallLimitResult
			if dispatchCount < maxToolDispatchCalls {
				dispatchCount++
				output, dispatchErr := toolset.Dispatch(ctx, call.Function.Name, call.Function.Arguments)
				if dispatchErr != nil {
					if err := ctx.Err(); err != nil {
						return totalUsage, err
					}
					toolContent = toolDispatchErrorResult
				} else {
					toolContent = output
					if sources != nil {
						*sources = appendExtractedWebSources(*sources, output)
					}
				}
			}
			params.Messages = append(params.Messages, llm.Message{
				Role:       "tool",
				ToolCallID: call.ID,
				Content:    toolContent,
			})
		}

		if toolRound >= maxToolInteractionRounds || dispatchCount >= maxToolDispatchCalls {
			// A final no-tools request must resolve every preceding tool_call without
			// allowing an unbounded tool conversation.
			params.Tools = nil
			params.ToolChoice = ""
			toolsEnabled = false
			// Some OpenAI-compatible providers reject system messages after tool results.
			params.Messages[0].Content += "\n\n工具交互已达到本次上限。请仅根据已经返回的工具结果直接回答用户，不得再次调用工具；信息不足时如实说明，不要返回空内容。"
		}
	}
}

func (s *ChatService) closeToolset(toolset Toolset) {
	if err := toolset.Close(); err != nil {
		logger := s.logger
		if logger == nil {
			logger = slog.Default()
		}
		logger.Error("close chat toolset failed", "error", err)
	}
}

func normalizeToolCalls(calls []llm.ToolCall, round int) []llm.ToolCall {
	normalized := append([]llm.ToolCall(nil), calls...)
	for i := range normalized {
		if strings.TrimSpace(normalized[i].ID) == "" {
			normalized[i].ID = fmt.Sprintf("call_%d_%d", round, i)
		}
		if normalized[i].Type == "" {
			normalized[i].Type = "function"
		}
	}
	return normalized
}

func accumulateUsage(total *llm.Usage, current *llm.Usage) *llm.Usage {
	if current == nil {
		return total
	}
	if total == nil {
		total = &llm.Usage{}
	}
	total.PromptTokens += current.PromptTokens
	total.CompletionTokens += current.CompletionTokens
	total.TotalTokens += current.TotalTokens
	return total
}

func appendToolSystemInstruction(messages []llm.Message, hasAvailableTools bool, unavailable []UnavailableTool) []llm.Message {
	var instruction strings.Builder
	if hasAvailableTools {
		instruction.WriteString("可用工具使用规则：\n")
		instruction.WriteString("- 仅在完成用户任务确有需要时按需调用，不要强制或为了展示能力而调用。\n")
		instruction.WriteString("- 只能使用已声明且可用的工具，不虚构工具、调用过程或结果。\n")
		instruction.WriteString("- 工具失败或结果不足时如实说明，不得声称执行成功。\n")
		instruction.WriteString("- 避免重复调用：已有结果足以回答时不要再次调用，相同或实质等价的失败调用不要无意义重试。")
	}
	if len(unavailable) > 0 {
		if instruction.Len() > 0 {
			instruction.WriteString("\n\n")
		}
		instruction.WriteString("以下工具当前不可用：\n")
		for _, tool := range unavailable {
			instruction.WriteString("- ")
			instruction.WriteString(sanitizeToolName(tool.Name))
			instruction.WriteString("：")
			instruction.WriteString(safeUnavailableToolReason(tool.Reason))
			instruction.WriteString("\n")
		}
		instruction.WriteString("不能调用上述工具，也不能声称已经调用、执行成功或获得其结果；如用户需要，说明工具不可用及上述原因。")
	}
	if instruction.Len() == 0 {
		return messages
	}
	for i := range messages {
		if messages[i].Role != model.MessageRoleSystem {
			continue
		}
		if strings.TrimSpace(messages[i].Content) == "" {
			messages[i].Content = instruction.String()
		} else {
			messages[i].Content += "\n\n" + instruction.String()
		}
		return messages
	}
	return append([]llm.Message{{Role: model.MessageRoleSystem, Content: instruction.String()}}, messages...)
}

func safeUnavailableToolReason(reason string) string {
	reason = strings.Join(strings.Fields(reason), " ")
	if reason == "" {
		return "工具配置不可用"
	}
	const maxReasonRunes = 160
	runes := []rune(reason)
	if len(runes) > maxReasonRunes {
		reason = string(runes[:maxReasonRunes]) + "…"
	}
	return reason
}

func latestUserQuestion(history []model.Message, fallback string) string {
	for index := len(history) - 1; index >= 0; index-- {
		if history[index].Role == model.MessageRoleUser && strings.TrimSpace(history[index].Content) != "" {
			return history[index].Content
		}
	}
	return fallback
}

func titleFromContent(content string) string {
	runes := []rune(strings.TrimSpace(content))
	if len(runes) > 20 {
		runes = runes[:20]
	}
	return string(runes)
}

func IsRequestCanceled(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled)
}

// ---------- MCP Introspection ----------

// MCPToolInfo describes one tool exposed by a remote MCP server.
type MCPToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema any    `json:"inputSchema"`
}

// MCPServerInfo describes one MCP server discovered from a tool plugin.
type MCPServerInfo struct {
	ServerName string        `json:"serverName"`
	Endpoint   string        `json:"endpoint"`
	Tools      []MCPToolInfo `json:"tools"`
	Error      string        `json:"error,omitempty"`
}

// MCPDiscoverResult is the aggregate response of DiscoverMCPTools.
type MCPDiscoverResult struct {
	PluginName string          `json:"pluginName"`
	PluginID   string          `json:"pluginId"`
	Servers    []MCPServerInfo `json:"servers"`
}

// DiscoverMCPTools validates a tool plugin, parses its MCP configuration,
// and connects to each declared MCP server to enumerate available tools.
// A single server failure does not block other servers; the error is
// recorded in MCPServerInfo.Error.
func (s *ChatService) DiscoverMCPTools(ctx context.Context, toolPluginID string) (*MCPDiscoverResult, error) {
	if s.toolRepo == nil {
		return nil, fmt.Errorf("%w: 服务未启用工具仓库", ErrInvalidParameter)
	}
	if strings.TrimSpace(toolPluginID) == "" {
		return nil, fmt.Errorf("%w: toolPluginId 不能为空", ErrInvalidParameter)
	}

	plugin, err := s.toolRepo.GetByID(ctx, toolPluginID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: 工具插件不存在", ErrInvalidParameter)
		}
		return nil, err
	}
	if plugin.Type != "mcp" {
		return nil, fmt.Errorf("%w: 工具插件类型不是 mcp", ErrInvalidParameter)
	}

	cfg, err := parseMCPConfig(plugin.Config)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidParameter, err.Error())
	}

	result := &MCPDiscoverResult{
		PluginName: plugin.Name,
		PluginID:   plugin.ID,
		Servers:    make([]MCPServerInfo, 0, len(cfg.servers)+len(cfg.invalid)),
	}

	for _, issue := range cfg.invalid {
		result.Servers = append(result.Servers, MCPServerInfo{
			ServerName: issue.name,
			Error:      issue.reason,
		})
	}

	// Discover each server sequentially so one server's timeout doesn't
	// consume another's budget; session and client are closed per-server.
	for _, server := range cfg.servers {
		info := MCPServerInfo{
			ServerName: server.name,
			Endpoint:   server.endpoint,
			Tools:      make([]MCPToolInfo, 0),
		}

		discoverTimeout := server.timeout
		if discoverTimeout <= 0 {
			discoverTimeout = 15 * time.Second
		}
		discoverCtx, cancel := context.WithTimeout(ctx, discoverTimeout)

		tools, session, client, discoverErr := discoverMCPServer(discoverCtx, server)
		// Close everything per server, regardless of outcome.
		if client != nil {
			client.CloseIdleConnections()
		}
		if session != nil {
			_ = session.Close()
		}
		cancel()

		if discoverErr != nil {
			info.Error = discoverErr.Error()
			result.Servers = append(result.Servers, info)
			continue
		}

		for _, t := range tools {
			if t == nil {
				continue
			}
			info.Tools = append(info.Tools, MCPToolInfo{
				Name:        t.Name,
				Description: t.Description,
				InputSchema: t.InputSchema,
			})
		}
		result.Servers = append(result.Servers, info)
	}

	return result, nil
}
