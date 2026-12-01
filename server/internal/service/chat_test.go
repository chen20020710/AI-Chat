package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/pkg/llm"
	"ai-chat-server/internal/pkg/sse"
	"ai-chat-server/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type chatEventRecorderStub struct {
	event *model.RequestEvent
	err   error
}

func (f *chatEventRecorderStub) Record(ctx context.Context, event *model.RequestEvent) error {
	f.event = event
	return f.err
}

func TestRecordLLMEventIncludesSessionModelStatusAndUsage(t *testing.T) {
	recorder := &chatEventRecorderStub{}
	service := &ChatService{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	service.SetEventRecorder(recorder)
	prepared := &PreparedChat{
		userID:  "user-1",
		session: &model.Session{ID: "session-1"},
		model:   &model.ModelConfig{Model: "test-model"},
	}
	usage := &llm.Usage{PromptTokens: 12, CompletionTokens: 8, TotalTokens: 20}

	service.recordLLMEvent(context.Background(), prepared, usage, errors.New("upstream failed"), 1250*time.Millisecond)
	event := recorder.event
	if event == nil {
		t.Fatal("expected an LLM event")
	}
	if event.Kind != model.EventKindLLM || event.UserID == nil || *event.UserID != "user-1" {
		t.Fatalf("unexpected event identity: %+v", event)
	}
	if event.SessionID != "session-1" || event.Model != "test-model" {
		t.Fatalf("session or model missing: %+v", event)
	}
	if event.StatusCode != http.StatusInternalServerError || event.DurationMs != 1250 {
		t.Fatalf("unexpected status or duration: %+v", event)
	}
	if !event.UsageReported || event.PromptTokens == nil || *event.PromptTokens != 12 ||
		event.CompletionTokens == nil || *event.CompletionTokens != 8 ||
		event.TotalTokens == nil || *event.TotalTokens != 20 {
		t.Fatalf("unexpected usage: %+v", event)
	}
}

func TestRecordLLMEventDoesNotEstimateMissingUsage(t *testing.T) {
	recorder := &chatEventRecorderStub{err: errors.New("recorder unavailable")}
	service := &ChatService{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	service.SetEventRecorder(recorder)
	prepared := &PreparedChat{userID: "user-1", session: &model.Session{ID: "session-1"}}

	service.recordLLMEvent(context.Background(), prepared, nil, nil, time.Millisecond)
	event := recorder.event
	if event == nil || event.StatusCode != http.StatusOK {
		t.Fatalf("unexpected event: %+v", event)
	}
	if event.UsageReported || event.PromptTokens != nil || event.CompletionTokens != nil || event.TotalTokens != nil {
		t.Fatalf("missing usage must remain null: %+v", event)
	}
}

func TestRecordLLMEventAllowsNilRecorder(t *testing.T) {
	service := &ChatService{}
	service.recordLLMEvent(context.Background(), nil, nil, nil, 0)
}

func TestResolveOutputPolicyDefaultsAndValidates(t *testing.T) {
	for input, expected := range map[string]string{
		"": OutputModeBalanced, "  ": OutputModeBalanced,
		OutputModeConcise: OutputModeConcise, OutputModeBalanced: OutputModeBalanced, OutputModeDetailed: OutputModeDetailed,
	} {
		policy, err := ResolveOutputPolicy(ChatRequest{Content: "汇总发布结果", OutputMode: input})
		if err != nil {
			t.Fatalf("resolve output mode %q: %v", input, err)
		}
		if policy.OutputMode != expected || policy.SystemInstruction == "" {
			t.Errorf("unexpected policy for %q: %+v", input, policy)
		}
	}
	for _, input := range []string{"verbose", "BALANCED"} {
		if _, err := ResolveOutputPolicy(ChatRequest{OutputMode: input}); !errors.Is(err, ErrInvalidParameter) {
			t.Errorf("output mode %q error = %v, want ErrInvalidParameter", input, err)
		}
	}
	_, err := (&ChatService{}).Prepare(context.Background(), "user", ChatRequest{
		SessionID: "session", AgentID: "agent", Content: "content", OutputMode: "verbose",
	})
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("Prepare invalid output mode error = %v", err)
	}
}

func TestResolveOutputPolicyComplexityHeuristics(t *testing.T) {
	standard, err := ResolveOutputPolicy(ChatRequest{Content: strings.Repeat("简", complexRequestRuneThreshold-1)})
	if err != nil || standard.Complexity != ComplexityStandard {
		t.Fatalf("short request complexity = %q, error = %v", standard.Complexity, err)
	}
	longRequest, err := ResolveOutputPolicy(ChatRequest{Content: strings.Repeat("简", complexRequestRuneThreshold)})
	if err != nil || longRequest.Complexity != ComplexityComplex {
		t.Fatalf("long request complexity = %q, error = %v", longRequest.Complexity, err)
	}
	keywordRequest, err := ResolveOutputPolicy(ChatRequest{Content: "请进行 ROOT CAUSE ANALYSIS 并给出行动项"})
	if err != nil || keywordRequest.Complexity != ComplexityComplex {
		t.Fatalf("keyword request complexity = %q, error = %v", keywordRequest.Complexity, err)
	}
	if !strings.Contains(keywordRequest.Decision, "判定依据") || !strings.Contains(keywordRequest.SystemInstruction, "核心结论") {
		t.Fatalf("complex policy is not explainable: %+v", keywordRequest)
	}
}

func TestOutputSystemInstructionDoesNotRequestPrivateReasoning(t *testing.T) {
	for _, mode := range []string{OutputModeConcise, OutputModeBalanced, OutputModeDetailed} {
		policy, err := ResolveOutputPolicy(ChatRequest{Content: "请做系统设计", OutputMode: mode})
		if err != nil {
			t.Fatal(err)
		}
		instruction := strings.ToLower(policy.SystemInstruction)
		for _, forbidden := range []string{"chain of thought", "chain-of-thought", "raw reasoning", "思维链", "思考过程", "推理过程"} {
			if strings.Contains(instruction, forbidden) {
				t.Errorf("mode %s instruction contains %q", mode, forbidden)
			}
		}
	}
}

type chatThirdPartyStub struct {
	request          llm.WebhookRequest
	auxiliaryRequest llm.WebhookRequest
	deltas           []string
	auxiliaryDeltas  []string
	usage            *llm.Usage
	auxiliaryUsage   *llm.Usage
	err              error
	auxiliaryErr     error
	calls            int
}

func (s *chatThirdPartyStub) Stream(_ context.Context, _ string, request llm.WebhookRequest, onDelta func(string) error) (*llm.Usage, error) {
	s.calls++
	if request.MaxTokens > 0 {
		s.auxiliaryRequest = request
		for _, delta := range s.auxiliaryDeltas {
			if err := onDelta(delta); err != nil {
				return s.auxiliaryUsage, err
			}
		}
		return s.auxiliaryUsage, s.auxiliaryErr
	}
	s.request = request
	for _, delta := range s.deltas {
		if err := onDelta(delta); err != nil {
			return s.usage, err
		}
	}
	return s.usage, s.err
}

func newChatStreamFixture(t *testing.T) (*ChatService, *PreparedChat, *chatThirdPartyStub, *repository.MessageRepository) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", model.NewID())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err = db.AutoMigrate(&model.Session{}, &model.Message{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	messages := repository.NewMessageRepository(db)
	sessions := repository.NewSessionRepository(db)
	session := &model.Session{Title: "新对话", AgentID: "agent-test", UserID: "user-test"}
	if err = sessions.Create(context.Background(), session); err != nil {
		t.Fatalf("create test session: %v", err)
	}
	upstream := &chatThirdPartyStub{deltas: []string{"## 结论\n", "测试通过"}}
	chat := &ChatService{
		sessions: sessions, messages: messages, thirdParty: upstream, contextWindow: 20,
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	prepared := &PreparedChat{
		userID:  "user-test",
		request: ChatRequest{Content: "给出发布检查清单", OutputMode: OutputModeBalanced},
		session: session,
		agent: &model.Agent{
			ID: "agent-test", Type: model.AgentTypeThirdParty, SystemPrompt: "保留原智能体指令",
			Config: &model.AgentConfig{WebhookURL: "https://example.invalid/chat"},
		},
	}
	return chat, prepared, upstream, messages
}

func TestChatStreamExecutionEventsAndPersistence(t *testing.T) {
	chat, prepared, upstream, messages := newChatStreamFixture(t)
	events := make([]sse.Event, 0)
	err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
		events = append(events, event)
		return nil
	})
	if err != nil {
		t.Fatalf("stream chat: %v", err)
	}
	expectedTypes := []string{
		"run.started", "step.updated", "decision.summary", "step.updated", "step.updated",
		"step.updated", "step.updated", "delta", "delta", "step.updated", "done",
	}
	if len(events) != len(expectedTypes) {
		t.Fatalf("event count = %d, want %d: %+v", len(events), len(expectedTypes), events)
	}
	var runID string
	var expectedSeq uint64
	for i, event := range events {
		if event.Type != expectedTypes[i] {
			t.Errorf("event %d type = %q, want %q", i, event.Type, expectedTypes[i])
		}
		if event.Type == "delta" {
			if event.V != 0 || event.RunID != "" || event.Seq != 0 {
				t.Errorf("delta compatibility fields changed: %+v", event)
			}
			continue
		}
		expectedSeq++
		if event.V != 1 || event.Seq != expectedSeq || event.RunID == "" {
			t.Errorf("invalid control event metadata: %+v", event)
		}
		if runID == "" {
			runID = event.RunID
		} else if event.RunID != runID {
			t.Errorf("event runId = %q, want %q", event.RunID, runID)
		}
	}
	done := events[len(events)-1]
	if done.MessageID == "" || done.Execution == nil {
		t.Fatalf("done is missing result: %+v", done)
	}
	if done.Execution.Version != 1 || done.Execution.RunID != runID || done.Execution.OutputMode != OutputModeBalanced || done.Execution.Complexity != ComplexityStandard {
		t.Fatalf("unexpected execution summary: %+v", done.Execution)
	}
	if len(done.Execution.Steps) != 3 {
		t.Fatalf("execution steps = %d, want 3", len(done.Execution.Steps))
	}
	for _, step := range done.Execution.Steps {
		if step.Status != executionStepCompleted || step.DurationMs < 0 {
			t.Errorf("step is not completed: %+v", step)
		}
	}
	if len(upstream.request.Messages) != 2 {
		t.Fatalf("upstream message count = %d, want one system and one user message: %+v", len(upstream.request.Messages), upstream.request.Messages)
	}
	policy, err := ResolveOutputPolicy(prepared.request)
	if err != nil {
		t.Fatal(err)
	}
	systemMessage := upstream.request.Messages[0]
	if systemMessage.Role != model.MessageRoleSystem ||
		!strings.Contains(systemMessage.Content, prepared.agent.SystemPrompt) ||
		!strings.Contains(systemMessage.Content, policy.SystemInstruction) {
		t.Fatalf("merged system instruction is incomplete: %+v", upstream.request.Messages)
	}
	if upstream.request.Messages[1].Role != model.MessageRoleUser {
		t.Fatalf("system message must be followed by user context: %+v", upstream.request.Messages)
	}
	storedMessages, err := messages.ListBySession(context.Background(), prepared.session.ID)
	if err != nil || len(storedMessages) != 2 {
		t.Fatalf("list persisted messages: count = %d, error = %v", len(storedMessages), err)
	}
	for _, message := range storedMessages {
		if message.Role == model.MessageRoleUser && message.Execution != nil {
			t.Errorf("NULL execution should remain empty: %+v", message.Execution)
		}
	}
	stored := persistedAssistantMessage(t, messages, prepared.session.ID)
	if stored.ID != done.MessageID || !reflect.DeepEqual(stored.Execution, done.Execution) {
		t.Fatalf("persisted execution differs: stored = %+v, done = %+v", stored.Execution, done.Execution)
	}
}

func TestChatStreamFailureAndCancellationUpdateExecution(t *testing.T) {
	for _, testCase := range []struct {
		name        string
		upstreamErr error
		wantStatus  string
	}{
		{name: "failed", upstreamErr: errors.New("synthetic upstream failure"), wantStatus: executionStepFailed},
		{name: "cancelled", upstreamErr: context.Canceled, wantStatus: executionStepCancelled},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			chat, prepared, upstream, messages := newChatStreamFixture(t)
			upstream.deltas = nil
			upstream.err = testCase.upstreamErr
			events := make([]sse.Event, 0)
			err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
				events = append(events, event)
				return nil
			})
			if !errors.Is(err, testCase.upstreamErr) {
				t.Fatalf("stream error = %v, want %v", err, testCase.upstreamErr)
			}
			last := events[len(events)-1]
			if last.Type != "step.updated" || last.Step == nil || last.Step.Status != testCase.wantStatus {
				t.Fatalf("terminal step event = %+v", last)
			}
			stored := persistedAssistantMessage(t, messages, prepared.session.ID)
			if stored.Execution == nil || stored.Execution.Steps[2].Status != testCase.wantStatus {
				t.Fatalf("persisted terminal execution = %+v", stored.Execution)
			}
			if strings.Contains(last.Step.Detail, testCase.upstreamErr.Error()) {
				t.Fatalf("provider error leaked into public step: %+v", last.Step)
			}
		})
	}
}

func TestChatStreamSingleflightReturnsMessageAndExecution(t *testing.T) {
	chat, prepared, _, messages := newChatStreamFixture(t)
	if err := messages.Create(context.Background(), &model.Message{
		SessionID: prepared.session.ID, Role: model.MessageRoleUser, Content: "重新生成检查清单", Status: model.MessageStatusDone,
	}); err != nil {
		t.Fatal(err)
	}
	chat.useSingleflight = true
	prepared.request.Regenerate = true
	prepared.request.Content = ""
	prepared.request.OutputMode = OutputModeDetailed
	events := make([]sse.Event, 0)
	if err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
		events = append(events, event)
		return nil
	}); err != nil {
		t.Fatalf("singleflight stream: %v", err)
	}
	done := events[len(events)-1]
	if done.Type != "done" || done.MessageID == "" || done.Execution == nil || done.Execution.OutputMode != OutputModeDetailed {
		t.Fatalf("singleflight done = %+v", done)
	}
}

func TestExecutionSummarySerializationAndEmptyScan(t *testing.T) {
	original := model.ExecutionSummary{
		Version: 1, RunID: "run-test", OutputMode: OutputModeBalanced, Complexity: ComplexityStandard,
		Decision: "synthetic rule decision", Steps: []model.ExecutionStep{{ID: executionStepParse, Status: executionStepCompleted}},
	}
	value, err := original.Value()
	if err != nil {
		t.Fatalf("serialize execution: %v", err)
	}
	var restored model.ExecutionSummary
	if err = restored.Scan(value); err != nil {
		t.Fatalf("scan serialized execution: %v", err)
	}
	if !reflect.DeepEqual(restored, original) {
		t.Fatalf("round trip differs: got %+v, want %+v", restored, original)
	}
	for _, empty := range []any{nil, "", "  ", []byte{}, []byte("null")} {
		restored = original
		if err = restored.Scan(empty); err != nil {
			t.Errorf("scan empty value %T: %v", empty, err)
			continue
		}
		if !reflect.DeepEqual(restored, model.ExecutionSummary{}) {
			t.Errorf("scan empty value %T retained data: %+v", empty, restored)
		}
	}
}

func persistedAssistantMessage(t *testing.T, messages *repository.MessageRepository, sessionID string) model.Message {
	t.Helper()
	stored, err := messages.ListBySession(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}
	for _, message := range stored {
		if message.Role == model.MessageRoleAssistant {
			return message
		}
	}
	t.Fatal("assistant message not found")
	return model.Message{}
}
