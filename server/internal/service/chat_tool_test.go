package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/pkg/llm"
	"ai-chat-server/internal/pkg/sse"
	"ai-chat-server/internal/repository"
)

type chatToolDispatchRecord struct {
	name      string
	arguments string
}

type fakeChatToolset struct {
	declarations  []llm.Tool
	unavailable   []UnavailableTool
	dispatchFn    func(context.Context, string, string) (string, error)
	dispatchCalls []chatToolDispatchRecord
	closeCount    int
}

func (f *fakeChatToolset) Declarations() []llm.Tool {
	return append([]llm.Tool(nil), f.declarations...)
}

func (f *fakeChatToolset) Unavailable() []UnavailableTool {
	return append([]UnavailableTool(nil), f.unavailable...)
}

func (f *fakeChatToolset) Dispatch(ctx context.Context, name, arguments string) (string, error) {
	f.dispatchCalls = append(f.dispatchCalls, chatToolDispatchRecord{name: name, arguments: arguments})
	if f.dispatchFn != nil {
		return f.dispatchFn(ctx, name, arguments)
	}
	return "tool-result", nil
}

func (f *fakeChatToolset) Close() error {
	f.closeCount++
	return nil
}

type fakeChatToolRuntime struct {
	toolset    *fakeChatToolset
	err        error
	buildCount int
	buildIDs   [][]string
}

func (f *fakeChatToolRuntime) Build(_ context.Context, ids []string) (Toolset, error) {
	f.buildCount++
	f.buildIDs = append(f.buildIDs, append([]string(nil), ids...))
	if f.toolset == nil {
		return nil, f.err
	}
	return f.toolset, f.err
}

type chatToolRequestPayload struct {
	Messages   []llm.Message `json:"messages"`
	Tools      []llm.Tool    `json:"tools"`
	ToolChoice string        `json:"tool_choice"`
	MaxTokens  int           `json:"max_tokens"`
}

type chatToolModelStub struct {
	server    *httptest.Server
	responses []string
	mu        sync.Mutex
	requests  []chatToolRequestPayload
}

func newChatToolModelStub(t *testing.T, responses ...string) *chatToolModelStub {
	t.Helper()
	stub := &chatToolModelStub{responses: responses}
	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload chatToolRequestPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode model request: %v", err)
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		stub.mu.Lock()
		index := len(stub.requests)
		stub.requests = append(stub.requests, payload)
		stub.mu.Unlock()
		if index >= len(stub.responses) {
			isAuxiliary := payload.MaxTokens > 0 && payload.MaxTokens <= responseExtrasMaxTokens &&
				len(payload.Messages) == 2 && strings.HasPrefix(payload.Messages[0].Content, "请根据给定的用户问题和最终回答生成公开的元信息")
			if isAuxiliary {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, chatToolJSONCompletion(t, `{"summary":"默认公开摘要","questions":["补充依据？","给出示例？","有哪些限制？"]}`, nil, llm.Usage{}))
				return
			}
			t.Errorf("unexpected model request %d", index+1)
			http.Error(w, "unexpected request", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, stub.responses[index])
	}))
	t.Cleanup(stub.server.Close)
	return stub
}

func (s *chatToolModelStub) Requests() []chatToolRequestPayload {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]chatToolRequestPayload(nil), s.requests...)
}

func newBuiltinChatToolFixture(t *testing.T, responses ...string) (*ChatService, *PreparedChat, *repository.MessageRepository, *chatToolModelStub) {
	t.Helper()
	chat, prepared, _, messages := newChatStreamFixture(t)
	upstream := newChatToolModelStub(t, responses...)
	chat.llm = llm.NewClient(2 * time.Second)
	prepared.agent.Type = model.AgentTypeBuiltin
	prepared.agent.Tools = nil
	prepared.model = &model.ModelConfig{
		BaseURL: upstream.server.URL, Model: "tool-test-model", Temperature: 0.2, MaxTokens: 4096,
	}
	return chat, prepared, messages, upstream
}

func chatToolDeclaration(name string) llm.Tool {
	return llm.Tool{
		Type: "function",
		Function: llm.FunctionSpec{
			Name: name, Description: "integration test tool", Parameters: json.RawMessage(`{"type":"object"}`),
		},
	}
}

func chatToolJSONCompletion(t *testing.T, content string, calls []llm.ToolCall, usage llm.Usage) string {
	t.Helper()
	message := map[string]any{"role": "assistant", "content": content}
	if len(calls) > 0 {
		message["tool_calls"] = calls
	}
	payload := map[string]any{
		"choices": []any{map[string]any{"message": message}},
		"usage":   usage,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("encode model response: %v", err)
	}
	return string(encoded)
}

type chatToolEventRecorder struct {
	events []model.RequestEvent
}

func (r *chatToolEventRecorder) Record(_ context.Context, event *model.RequestEvent) error {
	r.events = append(r.events, *event)
	return nil
}

func TestChatToolCallLoopBuildsProtocolAndAccumulatesUsage(t *testing.T) {
	rawArguments := ` { "query": "Go" } `
	firstCall := llm.ToolCall{Function: llm.FunctionCall{Name: "web_search", Arguments: rawArguments}}
	firstResponse := chatToolJSONCompletion(t, "先查询。", []llm.ToolCall{firstCall}, llm.Usage{
		PromptTokens: 10, CompletionTokens: 3, TotalTokens: 13,
	})
	finalResponse := chatToolJSONCompletion(t, "最终答案。", nil, llm.Usage{
		PromptTokens: 20, CompletionTokens: 7, TotalTokens: 27,
	})
	chat, prepared, messages, upstream := newBuiltinChatToolFixture(t, firstResponse, finalResponse)
	toolset := &fakeChatToolset{
		declarations: []llm.Tool{chatToolDeclaration("web_search")},
		dispatchFn: func(_ context.Context, _, _ string) (string, error) {
			return `{"result":"Go 1.25"}`, nil
		},
	}
	runtime := &fakeChatToolRuntime{toolset: toolset}
	chat.SetToolRuntime(runtime)
	recorder := &chatToolEventRecorder{}
	chat.SetEventRecorder(recorder)
	prepared.agent.Tools = []string{"tool-1"}

	events := make([]sse.Event, 0)
	if err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
		events = append(events, event)
		return nil
	}); err != nil {
		t.Fatalf("stream tool chat: %v", err)
	}

	if runtime.buildCount != 1 || !reflect.DeepEqual(runtime.buildIDs, [][]string{{"tool-1"}}) {
		t.Fatalf("unexpected tool builds: count=%d ids=%+v", runtime.buildCount, runtime.buildIDs)
	}
	if toolset.closeCount != 1 {
		t.Fatalf("toolset close count = %d, want 1", toolset.closeCount)
	}
	if len(toolset.dispatchCalls) != 1 || toolset.dispatchCalls[0].name != "web_search" ||
		toolset.dispatchCalls[0].arguments != rawArguments {
		t.Fatalf("tool arguments were not dispatched unchanged: %+v", toolset.dispatchCalls)
	}

	requests := upstream.Requests()
	if len(requests) != 3 {
		t.Fatalf("model request count = %d, want 3", len(requests))
	}
	if len(requests[0].Tools) != 1 || requests[0].ToolChoice != "auto" {
		t.Fatalf("first request is missing tool declarations: %+v", requests[0])
	}
	if len(requests[0].Messages) != 2 || !strings.Contains(requests[0].Messages[0].Content, prepared.agent.SystemPrompt) ||
		!strings.Contains(requests[0].Messages[0].Content, "可用工具使用规则") {
		t.Fatalf("original and tool system prompts were not preserved: %+v", requests[0].Messages)
	}
	if len(requests[1].Messages) != 4 || len(requests[1].Tools) != 1 || requests[1].ToolChoice != "auto" {
		t.Fatalf("unexpected second model request: %+v", requests[1])
	}
	assistant := requests[1].Messages[2]
	toolResult := requests[1].Messages[3]
	if assistant.Role != model.MessageRoleAssistant || assistant.Content != "先查询。" || len(assistant.ToolCalls) != 1 {
		t.Fatalf("assistant tool-call message is incomplete: %+v", assistant)
	}
	call := assistant.ToolCalls[0]
	if call.ID != "call_1_0" || call.Type != "function" || call.Function.Arguments != rawArguments {
		t.Fatalf("tool call was not normalized stably: %+v", call)
	}
	if toolResult.Role != "tool" || toolResult.ToolCallID != call.ID || toolResult.Content != `{"result":"Go 1.25"}` {
		t.Fatalf("tool result does not match assistant call: %+v", toolResult)
	}

	var deltas strings.Builder
	doneCount := 0
	generateUpdates := 0
	for _, event := range events {
		switch event.Type {
		case "delta":
			deltas.WriteString(event.Content)
		case "done":
			doneCount++
		case "step.updated":
			if event.Step != nil && event.Step.ID == executionStepGenerate {
				generateUpdates++
			}
		}
	}
	if deltas.String() != "先查询。最终答案。" || doneCount != 1 || generateUpdates != 2 {
		t.Fatalf("stream lifecycle changed: deltas=%q done=%d generateUpdates=%d", deltas.String(), doneCount, generateUpdates)
	}
	storedMessages, err := messages.ListBySession(context.Background(), prepared.session.ID)
	if err != nil || len(storedMessages) != 2 {
		t.Fatalf("only user and assistant messages may persist: count=%d error=%v", len(storedMessages), err)
	}
	stored := persistedAssistantMessage(t, messages, prepared.session.ID)
	if stored.Content != "先查询。最终答案。" || stored.Status != model.MessageStatusDone {
		t.Fatalf("unexpected persisted assistant message: %+v", stored)
	}
	if len(recorder.events) != 1 {
		t.Fatalf("LLM event count = %d, want 1", len(recorder.events))
	}
	event := recorder.events[0]
	if event.PromptTokens == nil || *event.PromptTokens != 30 || event.CompletionTokens == nil ||
		*event.CompletionTokens != 10 || event.TotalTokens == nil || *event.TotalTokens != 40 {
		t.Fatalf("usage was not accumulated across model rounds: %+v", event)
	}
}

func TestChatToolUnavailablePromptKeepsOtherToolsAvailable(t *testing.T) {
	response := chatToolJSONCompletion(t, "可以使用可用工具。", nil, llm.Usage{PromptTokens: 2, CompletionTokens: 2, TotalTokens: 4})
	chat, prepared, _, upstream := newBuiltinChatToolFixture(t, response)
	toolset := &fakeChatToolset{
		declarations: []llm.Tool{chatToolDeclaration("current_time")},
		unavailable: []UnavailableTool{{
			Name: "ui regression", Reason: "配置不完整\n缺少 handler",
		}},
	}
	chat.SetToolRuntime(&fakeChatToolRuntime{toolset: toolset})
	prepared.agent.Tools = []string{"bad-tool", "time-tool"}

	if err := chat.Stream(context.Background(), prepared, func(sse.Event) error { return nil }); err != nil {
		t.Fatalf("stream chat with unavailable tool: %v", err)
	}
	requests := upstream.Requests()
	if len(requests) != 2 || len(requests[0].Tools) != 1 || requests[0].Tools[0].Function.Name != "current_time" {
		t.Fatalf("available tool was blocked by unavailable tool: %+v", requests)
	}
	system := requests[0].Messages[0].Content
	for _, expected := range []string{
		"ui_regression：配置不完整 缺少 handler", "不能调用上述工具", "按需调用", "不得声称执行成功", "避免重复调用",
	} {
		if !strings.Contains(system, expected) {
			t.Errorf("system prompt does not contain %q: %s", expected, system)
		}
	}
	if strings.Contains(system, "ui regression") || strings.Contains(system, "配置不完整\n缺少 handler") {
		t.Fatalf("unsafe unavailable tool text was not normalized: %s", system)
	}
	if toolset.closeCount != 1 || len(toolset.dispatchCalls) != 0 {
		t.Fatalf("unexpected tool execution or close: dispatch=%d close=%d", len(toolset.dispatchCalls), toolset.closeCount)
	}
}

func TestChatToolDispatchErrorsAreSanitizedAndIsolated(t *testing.T) {
	calls := []llm.ToolCall{
		{ID: "call-fail", Type: "function", Function: llm.FunctionCall{Name: "fail_tool", Arguments: `{}`}},
		{ID: "call-ok", Type: "function", Function: llm.FunctionCall{Name: "ok_tool", Arguments: `{}`}},
	}
	firstResponse := chatToolJSONCompletion(t, "", calls, llm.Usage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5})
	finalResponse := chatToolJSONCompletion(t, "已完成", nil, llm.Usage{PromptTokens: 5, CompletionTokens: 2, TotalTokens: 7})
	chat, prepared, _, upstream := newBuiltinChatToolFixture(t, firstResponse, finalResponse)
	toolset := &fakeChatToolset{
		declarations: []llm.Tool{chatToolDeclaration("fail_tool"), chatToolDeclaration("ok_tool")},
		dispatchFn: func(_ context.Context, name, _ string) (string, error) {
			if name == "fail_tool" {
				return "", errors.New("dial https://user:password@example.invalid failed")
			}
			return `{"value":42}`, nil
		},
	}
	chat.SetToolRuntime(&fakeChatToolRuntime{toolset: toolset})
	prepared.agent.Tools = []string{"tools"}

	if err := chat.Stream(context.Background(), prepared, func(sse.Event) error { return nil }); err != nil {
		t.Fatalf("dispatch failure interrupted chat: %v", err)
	}
	if len(toolset.dispatchCalls) != 2 {
		t.Fatalf("one dispatch failure blocked another call: %+v", toolset.dispatchCalls)
	}
	requests := upstream.Requests()
	if len(requests) != 3 || len(requests[1].Messages) != 5 {
		t.Fatalf("unexpected requests after parallel dispatch: %+v", requests)
	}
	failedResult := requests[1].Messages[3]
	successResult := requests[1].Messages[4]
	if failedResult.ToolCallID != "call-fail" || failedResult.Content != toolDispatchErrorResult || !json.Valid([]byte(failedResult.Content)) {
		t.Fatalf("dispatch error was not converted to JSON: %+v", failedResult)
	}
	if strings.Contains(failedResult.Content, "password") || strings.Contains(failedResult.Content, "example.invalid") {
		t.Fatalf("sensitive dispatch error leaked: %s", failedResult.Content)
	}
	if successResult.ToolCallID != "call-ok" || successResult.Content != `{"value":42}` {
		t.Fatalf("successful parallel tool result was lost: %+v", successResult)
	}
}

func TestChatToolEmptyResponseAfterDispatchFails(t *testing.T) {
	call := llm.ToolCall{ID: "call-1", Type: "function", Function: llm.FunctionCall{Name: "web_search", Arguments: `{"query":"Go"}`}}
	chat, prepared, messages, upstream := newBuiltinChatToolFixture(t,
		chatToolJSONCompletion(t, "", []llm.ToolCall{call}, llm.Usage{}),
		chatToolJSONCompletion(t, "", nil, llm.Usage{}),
	)
	toolset := &fakeChatToolset{declarations: []llm.Tool{chatToolDeclaration("web_search")}}
	chat.SetToolRuntime(&fakeChatToolRuntime{toolset: toolset})
	prepared.agent.Tools = []string{"tool-1"}

	err := chat.Stream(context.Background(), prepared, func(sse.Event) error { return nil })
	if !errors.Is(err, ErrEmptyModelResponse) || err.Error() != "模型未返回有效内容，请重试" {
		t.Fatalf("empty response after tool dispatch must fail consistently, got %v", err)
	}
	if len(toolset.dispatchCalls) != 1 || toolset.closeCount != 1 || len(upstream.Requests()) != 2 {
		t.Fatalf("tool lifecycle is invalid: calls=%d close=%d requests=%d", len(toolset.dispatchCalls), toolset.closeCount, len(upstream.Requests()))
	}
	stored := persistedAssistantMessage(t, messages, prepared.session.ID)
	if stored.Content != "" || stored.Status != model.MessageStatusError {
		t.Fatalf("empty response was persisted as a successful answer: %+v", stored)
	}
}

func TestChatToolLimitsResolveCallsAndForceFinalNoToolsRequest(t *testing.T) {
	responses := make([]string, 0, maxToolInteractionRounds+1)
	for round := 1; round <= maxToolInteractionRounds; round++ {
		calls := make([]llm.ToolCall, 0, 3)
		for call := 0; call < 3; call++ {
			calls = append(calls, llm.ToolCall{
				ID: fmt.Sprintf("round-%d-call-%d", round, call), Type: "function",
				Function: llm.FunctionCall{Name: "test_tool", Arguments: `{}`},
			})
		}
		responses = append(responses, chatToolJSONCompletion(t, fmt.Sprintf("r%d", round), calls, llm.Usage{
			PromptTokens: 1, CompletionTokens: 1, TotalTokens: 2,
		}))
	}
	responses = append(responses, chatToolJSONCompletion(t, "final", nil, llm.Usage{
		PromptTokens: 1, CompletionTokens: 1, TotalTokens: 2,
	}))
	chat, prepared, messages, upstream := newBuiltinChatToolFixture(t, responses...)
	toolset := &fakeChatToolset{declarations: []llm.Tool{chatToolDeclaration("test_tool")}}
	chat.SetToolRuntime(&fakeChatToolRuntime{toolset: toolset})
	prepared.agent.Tools = []string{"tool"}

	if err := chat.Stream(context.Background(), prepared, func(sse.Event) error { return nil }); err != nil {
		t.Fatalf("stream limited tool chat: %v", err)
	}
	requests := upstream.Requests()
	if len(requests) != maxToolInteractionRounds+2 {
		t.Fatalf("model request count = %d, want %d", len(requests), maxToolInteractionRounds+2)
	}
	if len(toolset.dispatchCalls) != maxToolDispatchCalls {
		t.Fatalf("dispatch count = %d, want %d", len(toolset.dispatchCalls), maxToolDispatchCalls)
	}
	for round := 0; round < maxToolInteractionRounds; round++ {
		if len(requests[round].Tools) != 1 || requests[round].ToolChoice != "auto" {
			t.Errorf("tool round %d did not declare tools: %+v", round+1, requests[round])
		}
	}
	finalRequest := requests[maxToolInteractionRounds]
	if len(finalRequest.Tools) != 0 || finalRequest.ToolChoice != "" {
		t.Fatalf("limit did not force a no-tools final request: %+v", finalRequest)
	}
	if len(finalRequest.Messages) != 2+maxToolInteractionRounds*4 {
		t.Fatalf("final request message count = %d: %+v", len(finalRequest.Messages), finalRequest.Messages)
	}
	systemMessage := finalRequest.Messages[0]
	if systemMessage.Role != model.MessageRoleSystem || !strings.Contains(systemMessage.Content, "不得再次调用工具") || !strings.Contains(systemMessage.Content, "不要返回空内容") {
		t.Fatalf("final request is missing explicit completion instructions: %+v", systemMessage)
	}
	for _, message := range finalRequest.Messages[1:] {
		if message.Role == model.MessageRoleSystem {
			t.Fatalf("final request contains a system message after tool results: %+v", finalRequest.Messages)
		}
	}
	for round := 0; round < maxToolInteractionRounds; round++ {
		base := 2 + round*4
		assistant := finalRequest.Messages[base]
		if assistant.Role != model.MessageRoleAssistant || len(assistant.ToolCalls) != 3 {
			t.Fatalf("round %d assistant calls are incomplete: %+v", round+1, assistant)
		}
		for call := 0; call < 3; call++ {
			toolMessage := finalRequest.Messages[base+1+call]
			if toolMessage.Role != "tool" || toolMessage.ToolCallID != assistant.ToolCalls[call].ID {
				t.Errorf("round %d call %d has a dangling tool_call: %+v", round+1, call, toolMessage)
			}
		}
	}
	lastRoundLastResult := finalRequest.Messages[2+(maxToolInteractionRounds-1)*4+3]
	if lastRoundLastResult.Content != toolCallLimitResult || !json.Valid([]byte(lastRoundLastResult.Content)) {
		t.Fatalf("call above budget did not receive a limit result: %+v", lastRoundLastResult)
	}
	stored := persistedAssistantMessage(t, messages, prepared.session.ID)
	if stored.Content != "r1r2r3final" {
		t.Fatalf("text from all rounds was not aggregated: %q", stored.Content)
	}
	if toolset.closeCount != 1 {
		t.Fatalf("toolset close count = %d, want 1", toolset.closeCount)
	}
}

func TestChatToolRuntimeBuildErrorReturnsAndCloses(t *testing.T) {
	chat, prepared, messages, upstream := newBuiltinChatToolFixture(t)
	buildErr := errors.New("repository unavailable")
	toolset := &fakeChatToolset{}
	chat.SetToolRuntime(&fakeChatToolRuntime{toolset: toolset, err: buildErr})
	prepared.agent.Tools = []string{"tool"}

	err := chat.Stream(context.Background(), prepared, func(sse.Event) error { return nil })
	if !errors.Is(err, buildErr) {
		t.Fatalf("stream error = %v, want build error", err)
	}
	if len(upstream.Requests()) != 0 || toolset.closeCount != 1 {
		t.Fatalf("build failure did not return cleanly: requests=%d close=%d", len(upstream.Requests()), toolset.closeCount)
	}
	stored := persistedAssistantMessage(t, messages, prepared.session.ID)
	if stored.Status != model.MessageStatusError {
		t.Fatalf("assistant status after build failure = %q, want error", stored.Status)
	}
}

func TestChatWithoutToolsKeepsPlainModelRequest(t *testing.T) {
	response := chatToolJSONCompletion(t, "plain answer", nil, llm.Usage{PromptTokens: 2, CompletionTokens: 1, TotalTokens: 3})
	chat, prepared, _, upstream := newBuiltinChatToolFixture(t, response)
	runtime := &fakeChatToolRuntime{toolset: &fakeChatToolset{}, err: errors.New("must not build")}
	chat.SetToolRuntime(runtime)

	if err := chat.Stream(context.Background(), prepared, func(sse.Event) error { return nil }); err != nil {
		t.Fatalf("plain chat regressed: %v", err)
	}
	if runtime.buildCount != 0 || runtime.toolset.closeCount != 0 {
		t.Fatalf("plain chat built tools: builds=%d closes=%d", runtime.buildCount, runtime.toolset.closeCount)
	}
	requests := upstream.Requests()
	if len(requests) != 2 || len(requests[0].Tools) != 0 || requests[0].ToolChoice != "" {
		t.Fatalf("plain chat request changed: %+v", requests)
	}
	if strings.Contains(requests[0].Messages[0].Content, "可用工具使用规则") {
		t.Fatalf("plain chat received tool instructions: %s", requests[0].Messages[0].Content)
	}
}

func TestChatToolRuntimeDoesNotBuildForThirdParty(t *testing.T) {
	chat, prepared, _, _ := newChatStreamFixture(t)
	runtime := &fakeChatToolRuntime{toolset: &fakeChatToolset{}}
	chat.SetToolRuntime(runtime)
	prepared.agent.Tools = []string{"tool"}

	if err := chat.Stream(context.Background(), prepared, func(sse.Event) error { return nil }); err != nil {
		t.Fatalf("third-party chat regressed: %v", err)
	}
	if runtime.buildCount != 0 || runtime.toolset.closeCount != 0 {
		t.Fatalf("third-party chat built tools: builds=%d closes=%d", runtime.buildCount, runtime.toolset.closeCount)
	}
}
