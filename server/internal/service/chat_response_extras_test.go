package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/pkg/llm"
	"ai-chat-server/internal/pkg/sse"
)

func TestParseResponseExtrasAllowsCodeFenceAndNormalizesQuestions(t *testing.T) {
	raw := "```json\n" + `{"summary":"  根据回答整理   公开摘要  ","questions":[" 第一个   问题？ ","第一个 问题？","","给出示例？"]}` + "\n```"
	summary, questions, err := parseResponseExtras(raw)
	if err != nil {
		t.Fatalf("parse fenced response extras: %v", err)
	}
	if summary != "根据回答整理 公开摘要" {
		t.Fatalf("unexpected summary: %q", summary)
	}
	if len(questions) != responseExtrasQuestionCount || questions[0] != "第一个 问题？" || questions[1] != "给出示例？" {
		t.Fatalf("questions were not cleaned and deduplicated: %+v", questions)
	}
	if questions[2] != responseExtrasFallbackQuestions[0] {
		t.Fatalf("missing question was not filled deterministically: %+v", questions)
	}
}

func TestParseResponseExtrasLimitsLengthAndRejectsInvalidJSON(t *testing.T) {
	longSummary := strings.Repeat("摘", responseExtrasMaxSummaryRunes+20)
	longQuestion := strings.Repeat("问", responseExtrasQuestionRunes+20)
	summary, questions, err := parseResponseExtras(`{"summary":"` + longSummary + `","questions":["` + longQuestion + `"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len([]rune(summary)) != responseExtrasMaxSummaryRunes || len(questions) != responseExtrasQuestionCount {
		t.Fatalf("response extras were not limited: summary=%d questions=%d", len([]rune(summary)), len(questions))
	}
	if len([]rune(questions[0])) != responseExtrasQuestionRunes {
		t.Fatalf("question length = %d", len([]rune(questions[0])))
	}
	for _, raw := range []string{"", "not json", `{"questions":["一？","二？","三？"]}`, `{"summary":"x","questions":[1,2,3]}`, `{"summary":"x"} trailing`} {
		if _, _, err := parseResponseExtras(raw); err == nil {
			t.Errorf("parseResponseExtras(%q) unexpectedly succeeded", raw)
		}
	}
	fallbackSummary, fallbackQuestions := fallbackResponseExtras()
	if fallbackSummary == "" || len(fallbackQuestions) != responseExtrasQuestionCount {
		t.Fatalf("invalid fallback: %q %+v", fallbackSummary, fallbackQuestions)
	}
	seen := make(map[string]struct{}, len(fallbackQuestions))
	for _, question := range fallbackQuestions {
		if _, duplicate := seen[question]; duplicate {
			t.Fatalf("fallback questions are not unique: %+v", fallbackQuestions)
		}
		seen[question] = struct{}{}
	}
}

func TestChatBuiltInResponseExtrasUsageAndPersistence(t *testing.T) {
	auxiliaryAnswer := "```json\n" + `{"summary":"内置模型公开摘要","questions":["继续依据？","继续依据？","给出示例？"]}` + "\n```"
	chat, prepared, messages, upstream := newBuiltinChatToolFixture(t,
		chatToolJSONCompletion(t, "最终答案", nil, llm.Usage{PromptTokens: 10, CompletionTokens: 2, TotalTokens: 12}),
		chatToolJSONCompletion(t, auxiliaryAnswer, nil, llm.Usage{PromptTokens: 5, CompletionTokens: 3, TotalTokens: 8}),
	)
	recorder := &chatToolEventRecorder{}
	chat.SetEventRecorder(recorder)
	events := make([]sse.Event, 0)
	if err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
		events = append(events, event)
		return nil
	}); err != nil {
		t.Fatalf("stream built-in chat: %v", err)
	}

	done := requireResponseExtrasDone(t, events)
	if done.ThoughtSummary != "内置模型公开摘要" || len(done.SuggestedQuestions) != 3 || done.SuggestedQuestions[2] != responseExtrasFallbackQuestions[0] {
		t.Fatalf("unexpected response extras in done: %+v", done)
	}
	stored := persistedAssistantMessage(t, messages, prepared.session.ID)
	if stored.Execution == nil || stored.Execution.ThoughtSummary != done.ThoughtSummary ||
		strings.Join(stored.Execution.SuggestedQuestions, "|") != strings.Join(done.SuggestedQuestions, "|") {
		t.Fatalf("persisted response extras differ from done: stored=%+v done=%+v", stored.Execution, done)
	}
	for _, event := range events {
		if event.Type == "delta" && event.Content != "最终答案" {
			t.Fatalf("auxiliary content leaked to main delta: %+v", event)
		}
	}
	requests := upstream.Requests()
	if len(requests) != 2 {
		t.Fatalf("request count = %d, want main and auxiliary", len(requests))
	}
	auxiliary := requests[1]
	if auxiliary.MaxTokens != responseExtrasMaxTokens || len(auxiliary.Tools) != 0 || auxiliary.ToolChoice != "" || len(auxiliary.Messages) != 2 {
		t.Fatalf("auxiliary request is not independent and tool-free: %+v", auxiliary)
	}
	if !strings.Contains(auxiliary.Messages[1].Content, prepared.request.Content) || !strings.Contains(auxiliary.Messages[1].Content, "最终答案") {
		t.Fatalf("auxiliary input is missing question or answer: %+v", auxiliary.Messages)
	}
	if len(recorder.events) != 1 || recorder.events[0].TotalTokens == nil || *recorder.events[0].TotalTokens != 20 {
		t.Fatalf("main and auxiliary usage were not merged: %+v", recorder.events)
	}
}

func TestChatThirdPartyResponseExtrasAndAuxiliaryFailureFallback(t *testing.T) {
	t.Run("third party adapter returns valid extras", func(t *testing.T) {
		chat, prepared, upstream, messages := newChatStreamFixture(t)
		upstream.deltas = []string{"第三方答案"}
		upstream.usage = &llm.Usage{PromptTokens: 1, CompletionTokens: 2, TotalTokens: 3}
		upstream.auxiliaryDeltas = []string{`{"summary":"第三方公开摘要","questions":["一？","二？","三？"]}`}
		upstream.auxiliaryUsage = &llm.Usage{PromptTokens: 4, CompletionTokens: 5, TotalTokens: 9}
		history := []model.Message{
			{ID: "history-1", Role: model.MessageRoleUser, Content: "敏感历史不应进入辅助输入", Status: model.MessageStatusDone},
			{ID: "history-2", Role: model.MessageRoleAssistant, Content: "旧回答", Status: model.MessageStatusDone},
			{ID: "history-3", Role: model.MessageRoleUser, Content: "当前问题", Status: model.MessageStatusDone},
		}
		for index := range history {
			history[index].SessionID = prepared.session.ID
			history[index].CreatedAt = time.Now().Add(time.Duration(index) * time.Millisecond)
			if err := messages.Create(context.Background(), &history[index]); err != nil {
				t.Fatalf("create chat history: %v", err)
			}
		}
		prepared.request.Content = ""
		prepared.request.Regenerate = true
		recorder := &chatToolEventRecorder{}
		chat.SetEventRecorder(recorder)
		events := make([]sse.Event, 0)
		if err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
			events = append(events, event)
			return nil
		}); err != nil {
			t.Fatalf("stream third-party chat: %v", err)
		}
		done := requireResponseExtrasDone(t, events)
		if done.ThoughtSummary != "第三方公开摘要" || len(done.SuggestedQuestions) != 3 {
			t.Fatalf("unexpected third-party extras: %+v", done)
		}
		if upstream.calls != 2 || upstream.auxiliaryRequest.MaxTokens != responseExtrasMaxTokens || len(upstream.auxiliaryRequest.Messages) != 2 {
			t.Fatalf("unexpected third-party auxiliary request: calls=%d request=%+v", upstream.calls, upstream.auxiliaryRequest)
		}
		auxiliaryInput := upstream.auxiliaryRequest.Messages[1].Content
		if !strings.Contains(auxiliaryInput, "当前问题") || !strings.Contains(auxiliaryInput, "第三方答案") || strings.Contains(auxiliaryInput, "敏感历史") {
			t.Fatalf("auxiliary input contains wrong history: %q", auxiliaryInput)
		}
		stored := persistedAssistantMessage(t, messages, prepared.session.ID)
		if stored.Execution == nil || stored.Execution.ThoughtSummary != "第三方公开摘要" {
			t.Fatalf("third-party extras were not persisted: %+v", stored.Execution)
		}
		allMessages, err := messages.ListBySession(context.Background(), prepared.session.ID)
		if err != nil || len(allMessages) != 3 {
			t.Fatalf("auxiliary call wrote chat history: messages=%d err=%v", len(allMessages), err)
		}
		if len(recorder.events) != 1 || recorder.events[0].TotalTokens == nil || *recorder.events[0].TotalTokens != 12 {
			t.Fatalf("third-party usage was not merged: %+v", recorder.events)
		}
	})

	t.Run("auxiliary failure falls back without failing main answer", func(t *testing.T) {
		chat, prepared, upstream, messages := newChatStreamFixture(t)
		upstream.deltas = []string{"主回答仍然成功"}
		upstream.auxiliaryErr = errors.New("sensitive auxiliary response must not be logged")
		upstream.auxiliaryUsage = &llm.Usage{PromptTokens: 2, CompletionTokens: 1, TotalTokens: 3}
		recorder := &chatToolEventRecorder{}
		chat.SetEventRecorder(recorder)
		events := make([]sse.Event, 0)
		if err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
			events = append(events, event)
			return nil
		}); err != nil {
			t.Fatalf("auxiliary failure failed main answer: %v", err)
		}
		done := requireResponseExtrasDone(t, events)
		fallbackSummary, fallbackQuestions := fallbackResponseExtras()
		if done.ThoughtSummary != fallbackSummary || strings.Join(done.SuggestedQuestions, "|") != strings.Join(fallbackQuestions, "|") {
			t.Fatalf("deterministic fallback was not used: %+v", done)
		}
		stored := persistedAssistantMessage(t, messages, prepared.session.ID)
		if stored.Status != model.MessageStatusDone || stored.Content != "主回答仍然成功" {
			t.Fatalf("main answer changed after auxiliary failure: %+v", stored)
		}
		if len(recorder.events) != 1 || recorder.events[0].StatusCode != 200 ||
			recorder.events[0].TotalTokens == nil || *recorder.events[0].TotalTokens != 3 {
			t.Fatalf("auxiliary failure overwrote main event: %+v", recorder.events)
		}
	})
}

func TestChatEmptyResponsesReturnConsistentErrorWithoutDone(t *testing.T) {
	t.Run("built-in without tools", func(t *testing.T) {
		chat, prepared, messages, upstream := newBuiltinChatToolFixture(t,
			chatToolJSONCompletion(t, " \n\t ", nil, llm.Usage{}),
		)
		events := make([]sse.Event, 0)
		err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
			events = append(events, event)
			return nil
		})
		assertEmptyModelResponse(t, err, events, len(upstream.Requests()), 1)
		stored := persistedAssistantMessage(t, messages, prepared.session.ID)
		if stored.Status != model.MessageStatusError {
			t.Fatalf("empty built-in response status = %q", stored.Status)
		}
	})

	t.Run("third party", func(t *testing.T) {
		chat, prepared, upstream, messages := newChatStreamFixture(t)
		upstream.deltas = []string{" ", "\n\t"}
		events := make([]sse.Event, 0)
		err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
			events = append(events, event)
			return nil
		})
		assertEmptyModelResponse(t, err, events, upstream.calls, 1)
		stored := persistedAssistantMessage(t, messages, prepared.session.ID)
		if stored.Status != model.MessageStatusError {
			t.Fatalf("empty third-party response status = %q", stored.Status)
		}
	})
}

func TestChatSuccessfulToolSourcesPersistWithDone(t *testing.T) {
	call := llm.ToolCall{ID: "search-1", Type: "function", Function: llm.FunctionCall{Name: "search", Arguments: `{"query":"Go"}`}}
	chat, prepared, messages, upstream := newBuiltinChatToolFixture(t,
		chatToolJSONCompletion(t, "", []llm.ToolCall{call}, llm.Usage{}),
		chatToolJSONCompletion(t, "联网回答", nil, llm.Usage{}),
	)
	toolset := &fakeChatToolset{
		declarations: []llm.Tool{chatToolDeclaration("search")},
		dispatchFn: func(context.Context, string, string) (string, error) {
			return `{"structuredContent":{"results":[{"title":"<b>Go 官网</b>","url":"https://GO.dev:443/doc/#effective","snippet":"<p>Go   文档</p>"}]}}`, nil
		},
	}
	chat.SetToolRuntime(&fakeChatToolRuntime{toolset: toolset})
	prepared.agent.Tools = []string{"search"}
	events := make([]sse.Event, 0)
	if err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
		events = append(events, event)
		return nil
	}); err != nil {
		t.Fatalf("stream sourced chat: %v", err)
	}
	if len(upstream.Requests()) != 3 {
		t.Fatalf("request count = %d, want tool rounds and auxiliary", len(upstream.Requests()))
	}
	done := requireResponseExtrasDone(t, events)
	if len(done.Sources) != 1 || done.Sources[0].Title != "Go 官网" || done.Sources[0].URL != "https://go.dev/doc/" || done.Sources[0].Snippet != "Go 文档" {
		t.Fatalf("unexpected sources in done: %+v", done.Sources)
	}
	stored := persistedAssistantMessage(t, messages, prepared.session.ID)
	if stored.Execution == nil || len(stored.Execution.Sources) != 1 || stored.Execution.Sources[0] != done.Sources[0] {
		t.Fatalf("sources were not persisted with execution: %+v", stored.Execution)
	}
}

func TestChatFailedToolResultDoesNotProduceSources(t *testing.T) {
	call := llm.ToolCall{ID: "search-1", Type: "function", Function: llm.FunctionCall{Name: "search", Arguments: `{}`}}
	chat, prepared, _, _ := newBuiltinChatToolFixture(t,
		chatToolJSONCompletion(t, "", []llm.ToolCall{call}, llm.Usage{}),
		chatToolJSONCompletion(t, "搜索失败后的回答", nil, llm.Usage{}),
	)
	toolset := &fakeChatToolset{
		declarations: []llm.Tool{chatToolDeclaration("search")},
		dispatchFn: func(context.Context, string, string) (string, error) {
			return `{"results":[{"title":"failed","url":"https://failed.example"}]}`, errors.New("upstream failed")
		},
	}
	chat.SetToolRuntime(&fakeChatToolRuntime{toolset: toolset})
	prepared.agent.Tools = []string{"search"}
	events := make([]sse.Event, 0)
	if err := chat.Stream(context.Background(), prepared, func(event sse.Event) error {
		events = append(events, event)
		return nil
	}); err != nil {
		t.Fatalf("tool dispatch failure should remain isolated: %v", err)
	}
	if done := requireResponseExtrasDone(t, events); len(done.Sources) != 0 {
		t.Fatalf("failed dispatch produced sources: %+v", done.Sources)
	}
}

func assertEmptyModelResponse(t *testing.T, err error, events []sse.Event, calls, expectedCalls int) {
	t.Helper()
	if !errors.Is(err, ErrEmptyModelResponse) || err.Error() != "模型未返回有效内容，请重试" {
		t.Fatalf("empty response error = %v", err)
	}
	if calls != expectedCalls {
		t.Fatalf("upstream calls = %d, want %d; auxiliary must be skipped", calls, expectedCalls)
	}
	for _, event := range events {
		if event.Type == "done" {
			t.Fatalf("empty response emitted done: %+v", event)
		}
	}
}

func requireResponseExtrasDone(t *testing.T, events []sse.Event) *model.ExecutionSummary {
	t.Helper()
	for _, event := range events {
		if event.Type == "done" {
			if event.Execution == nil {
				t.Fatal("done event has no execution summary")
			}
			return event.Execution
		}
	}
	t.Fatal("done event not found")
	return nil
}
