package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestStreamChatSSEUsage(t *testing.T) {
	type requestPayload struct {
		Stream        bool `json:"stream"`
		StreamOptions struct {
			IncludeUsage bool `json:"include_usage"`
		} `json:"stream_options"`
		Tools      []Tool `json:"tools"`
		ToolChoice string `json:"tool_choice"`
	}
	payloadChannel := make(chan requestPayload, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload requestPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		payloadChannel <- payload
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"你\"}}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"好\"}}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":11,\"completion_tokens\":7,\"total_tokens\":18}}\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	var deltas []string
	result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{
		BaseURL: server.URL,
		Model:   "test-model",
	}, func(delta string) error {
		deltas = append(deltas, delta)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamChat returned error: %v", err)
	}
	if strings.Join(deltas, "") != "你好" {
		t.Fatalf("unexpected deltas: %q", strings.Join(deltas, ""))
	}
	if result == nil || result.Content != "你好" {
		t.Fatalf("unexpected content result: %+v", result)
	}
	if len(result.ToolCalls) != 0 {
		t.Fatalf("unexpected tool calls: %+v", result.ToolCalls)
	}
	if result.Usage == nil || result.Usage.PromptTokens != 11 || result.Usage.CompletionTokens != 7 || result.Usage.TotalTokens != 18 {
		t.Fatalf("unexpected usage: %+v", result.Usage)
	}
	payload := <-payloadChannel
	if !payload.Stream || !payload.StreamOptions.IncludeUsage {
		t.Fatalf("stream usage was not requested: %+v", payload)
	}
	if len(payload.Tools) != 0 || payload.ToolChoice != "" {
		t.Fatalf("tool fields changed a request without tools: %+v", payload)
	}
}

func TestStreamChatSSEWithoutUsage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[],\"usage\":null}\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{BaseURL: server.URL}, func(string) error {
		return nil
	})
	if err != nil {
		t.Fatalf("StreamChat returned error: %v", err)
	}
	if result.Usage != nil {
		t.Fatalf("expected unreported usage, got %+v", result.Usage)
	}
}

func TestStreamChatJSONUsageAndEmptyChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[],"usage":{"prompt_tokens":3,"completion_tokens":0,"total_tokens":3}}`)
	}))
	defer server.Close()

	result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{BaseURL: server.URL}, func(string) error {
		return nil
	})
	if err != nil {
		t.Fatalf("StreamChat returned error: %v", err)
	}
	if result == nil || result.Usage == nil || result.Usage.TotalTokens != 3 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestStreamChatPreservesUsageAndErrors(t *testing.T) {
	t.Run("upstream error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
			_, _ = fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":1,\"total_tokens\":3},\"error\":{\"message\":\"upstream failed\"}}\n\n")
		}))
		defer server.Close()

		var deltas []string
		result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{BaseURL: server.URL}, func(delta string) error {
			deltas = append(deltas, delta)
			return nil
		})
		if err == nil || !strings.Contains(err.Error(), "upstream failed") {
			t.Fatalf("expected upstream error, got %v", err)
		}
		if strings.Join(deltas, "") != "partial" {
			t.Fatalf("delta was lost: %q", strings.Join(deltas, ""))
		}
		if result == nil || result.Content != "partial" {
			t.Fatalf("content was lost: %+v", result)
		}
		if result.Usage == nil || result.Usage.TotalTokens != 3 {
			t.Fatalf("usage was lost: %+v", result.Usage)
		}
	})

	t.Run("delta callback error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
		}))
		defer server.Close()

		callbackErr := errors.New("write delta")
		_, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{BaseURL: server.URL}, func(string) error {
			return callbackErr
		})
		if !errors.Is(err, callbackErr) {
			t.Fatalf("expected callback error, got %v", err)
		}
	})
}

func TestStreamChatSSEUnexpectedEOF(t *testing.T) {
	tests := []struct {
		name            string
		chunks          []string
		wantContent     string
		wantCalls       []ToolCall
		wantTotalTokens int64
	}{
		{
			name: "truncated text retains content and usage",
			chunks: []string{
				`{"choices":[{"delta":{"content":"partial"}}]}`,
				`{"choices":[],"usage":{"prompt_tokens":2,"completion_tokens":1,"total_tokens":3}}`,
			},
			wantContent: "partial", wantTotalTokens: 3,
		},
		{
			name: "truncated tool arguments are not accepted as complete",
			chunks: []string{
				`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_0","type":"function","function":{"name":"web_search","arguments":"{\"query\":"}}]}}]}`,
			},
			wantCalls: []ToolCall{{
				ID: "call_0", Type: "function",
				Function: FunctionCall{Name: "web_search", Arguments: `{"query":`},
			}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				for _, chunk := range test.chunks {
					_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
				}
			}))
			defer server.Close()

			result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{BaseURL: server.URL}, func(string) error {
				return nil
			})
			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("expected unexpected EOF, got %v", err)
			}
			if result == nil || result.Content != test.wantContent || !reflect.DeepEqual(result.ToolCalls, test.wantCalls) {
				t.Fatalf("partial result was not preserved: %+v", result)
			}
			if test.wantTotalTokens > 0 && (result.Usage == nil || result.Usage.TotalTokens != test.wantTotalTokens) {
				t.Fatalf("partial usage was not preserved: %+v", result.Usage)
			}
		})
	}
}

func TestStreamChatToolDeclarations(t *testing.T) {
	type requestPayload struct {
		Messages   []Message `json:"messages"`
		Tools      []Tool    `json:"tools"`
		ToolChoice string    `json:"tool_choice"`
	}
	payloadChannel := make(chan requestPayload, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload requestPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		payloadChannel <- payload
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	schema := json.RawMessage(`{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`)
	toolCall := ToolCall{
		ID:   "call_previous",
		Type: "function",
		Function: FunctionCall{
			Name:      "web_search",
			Arguments: `{"query":"previous"}`,
		},
	}
	result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{
		BaseURL:    server.URL,
		ToolChoice: "auto",
		Tools: []Tool{{
			Type: "function",
			Function: FunctionSpec{
				Name:        "web_search",
				Description: "Search the web",
				Parameters:  schema,
			},
		}},
		Messages: []Message{
			{Role: "assistant", ToolCalls: []ToolCall{toolCall}},
			{Role: "tool", ToolCallID: "call_previous", Content: "previous result"},
		},
	}, func(string) error {
		t.Fatal("unexpected content delta")
		return nil
	})
	if err != nil {
		t.Fatalf("StreamChat returned error: %v", err)
	}
	if result == nil || result.Content != "" || len(result.ToolCalls) != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}

	payload := <-payloadChannel
	if payload.ToolChoice != "auto" {
		t.Fatalf("unexpected tool_choice: %q", payload.ToolChoice)
	}
	if len(payload.Tools) != 1 {
		t.Fatalf("unexpected tools: %+v", payload.Tools)
	}
	tool := payload.Tools[0]
	if tool.Type != "function" || tool.Function.Name != "web_search" || tool.Function.Description != "Search the web" {
		t.Fatalf("unexpected tool declaration: %+v", tool)
	}
	if string(tool.Function.Parameters) != string(schema) {
		t.Fatalf("unexpected parameters schema: %s", tool.Function.Parameters)
	}
	if len(payload.Messages) != 2 || !reflect.DeepEqual(payload.Messages[0].ToolCalls, []ToolCall{toolCall}) {
		t.Fatalf("assistant tool calls were not preserved: %+v", payload.Messages)
	}
	if payload.Messages[1].ToolCallID != "call_previous" {
		t.Fatalf("tool call ID was not preserved: %+v", payload.Messages[1])
	}
}

func TestStreamChatSSEParallelToolCallFragments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		chunks := []string{
			`{"choices":[{"delta":{"content":"我来"}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":1,"id":"call_1","type":"function","function":{"name":"web_","arguments":""}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_","type":"function","function":{"name":"get_","arguments":""}}]}}]}`,
			`{"choices":[{"delta":{"content":"查询","tool_calls":[{"index":1,"function":{"name":"search","arguments":"{\"query\":\""}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"0","function":{"name":"weather","arguments":"{\"city\":\""}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":1,"function":{"arguments":"Go\"}"}},{"index":0,"function":{"arguments":"上海\"}"}}]}}]}`,
			`{"choices":[],"usage":{"prompt_tokens":9,"completion_tokens":5,"total_tokens":14}}`,
		}
		for _, chunk := range chunks {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
		}
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	var deltas []string
	result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{BaseURL: server.URL}, func(delta string) error {
		deltas = append(deltas, delta)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamChat returned error: %v", err)
	}
	if !reflect.DeepEqual(deltas, []string{"我来", "查询"}) {
		t.Fatalf("tool arguments leaked into content deltas: %q", deltas)
	}
	if result.Content != "我来查询" {
		t.Fatalf("unexpected content: %q", result.Content)
	}
	expectedCalls := []ToolCall{
		{
			ID:   "call_0",
			Type: "function",
			Function: FunctionCall{
				Name:      "get_weather",
				Arguments: `{"city":"上海"}`,
			},
		},
		{
			ID:   "call_1",
			Type: "function",
			Function: FunctionCall{
				Name:      "web_search",
				Arguments: `{"query":"Go"}`,
			},
		},
	}
	if !reflect.DeepEqual(result.ToolCalls, expectedCalls) {
		t.Fatalf("unexpected ordered tool calls:\n got: %+v\nwant: %+v", result.ToolCalls, expectedCalls)
	}
	if result.Usage == nil || result.Usage.TotalTokens != 14 {
		t.Fatalf("unexpected usage: %+v", result.Usage)
	}
}

func TestStreamChatJSONToolCalls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"需要查询","tool_calls":[{"id":"call_json","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"Go\"}"}}]}}],"usage":{"prompt_tokens":4,"completion_tokens":6,"total_tokens":10}}`)
	}))
	defer server.Close()

	var deltas []string
	result, err := NewClient(time.Second).StreamChat(context.Background(), ChatParams{BaseURL: server.URL}, func(delta string) error {
		deltas = append(deltas, delta)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamChat returned error: %v", err)
	}
	if result.Content != "需要查询" || strings.Join(deltas, "") != "需要查询" {
		t.Fatalf("unexpected JSON content: result=%q deltas=%q", result.Content, deltas)
	}
	expectedCalls := []ToolCall{{
		ID:   "call_json",
		Type: "function",
		Function: FunctionCall{
			Name:      "web_search",
			Arguments: `{"query":"Go"}`,
		},
	}}
	if !reflect.DeepEqual(result.ToolCalls, expectedCalls) {
		t.Fatalf("unexpected JSON tool calls: %+v", result.ToolCalls)
	}
	if result.Usage == nil || result.Usage.TotalTokens != 10 {
		t.Fatalf("unexpected usage: %+v", result.Usage)
	}
}
