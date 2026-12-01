package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

type Tool struct {
	Type     string       `json:"type"`
	Function FunctionSpec `json:"function"`
}

type FunctionSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type StreamResult struct {
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	Usage     *Usage     `json:"usage,omitempty"`
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ChatParams struct {
	BaseURL     string
	APIKey      string
	Model       string
	Temperature float64
	MaxTokens   int
	Messages    []Message
	Tools       []Tool `json:"tools,omitempty"`
	ToolChoice  string `json:"tool_choice,omitempty"`
}

type Usage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

type StreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type WebhookRequest struct {
	SessionID     string         `json:"sessionId"`
	UserID        string         `json:"userId"`
	AgentID       string         `json:"agentId"`
	Messages      []Message      `json:"messages"`
	Stream        bool           `json:"stream"`
	MaxTokens     int            `json:"maxTokens,omitempty"`
	StreamOptions *StreamOptions `json:"stream_options,omitempty"`
}

type Client struct {
	httpClient *http.Client
	timeout    time.Duration
}

func NewClient(timeout time.Duration) *Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          512,
		MaxIdleConnsPerHost:   256,
		MaxConnsPerHost:       256,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	return &Client{
		httpClient: &http.Client{Transport: transport},
		timeout:    timeout,
	}
}

func (c *Client) StreamChat(ctx context.Context, params ChatParams, onDelta func(string) error) (*StreamResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	payload := struct {
		Model         string        `json:"model"`
		Messages      []Message     `json:"messages"`
		Temperature   float64       `json:"temperature"`
		MaxTokens     int           `json:"max_tokens"`
		Stream        bool          `json:"stream"`
		StreamOptions StreamOptions `json:"stream_options"`
		Tools         []Tool        `json:"tools,omitempty"`
		ToolChoice    string        `json:"tool_choice,omitempty"`
	}{
		Model:         params.Model,
		Messages:      params.Messages,
		Temperature:   params.Temperature,
		MaxTokens:     params.MaxTokens,
		Stream:        true,
		StreamOptions: StreamOptions{IncludeUsage: true},
		Tools:         params.Tools,
		ToolChoice:    params.ToolChoice,
	}
	endpoint := strings.TrimRight(params.BaseURL, "/") + "/chat/completions"
	return c.postStream(ctx, endpoint, params.APIKey, payload, onDelta)
}

func (c *Client) StreamWebhook(ctx context.Context, endpoint string, payload WebhookRequest, onDelta func(string) error) (*Usage, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if payload.Stream {
		payload.StreamOptions = &StreamOptions{IncludeUsage: true}
	}
	result, err := c.postStream(ctx, endpoint, "", payload, onDelta)
	if result == nil {
		return nil, err
	}
	return result.Usage, err
}

func (c *Client) postStream(ctx context.Context, endpoint, apiKey string, payload any, onDelta func(string) error) (*StreamResult, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode llm request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create llm request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream, application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call llm: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("llm returned %s: %s", resp.Status, strings.TrimSpace(string(message)))
	}
	if !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		return c.readJSONCompletion(resp.Body, onDelta)
	}
	return c.readSSE(resp.Body, onDelta)
}

type toolCallDelta struct {
	Index    int          `json:"index"`
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type completionResponse struct {
	Choices []struct {
		Delta struct {
			Content   string          `json:"content"`
			ToolCalls []toolCallDelta `json:"tool_calls"`
		} `json:"delta"`
		Message struct {
			Content   string     `json:"content"`
			ToolCalls []ToolCall `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Usage *Usage `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) readJSONCompletion(reader io.Reader, onDelta func(string) error) (*StreamResult, error) {
	var completion completionResponse
	if err := json.NewDecoder(io.LimitReader(reader, 8<<20)).Decode(&completion); err != nil {
		return nil, fmt.Errorf("decode llm response: %w", err)
	}
	if completion.Error != nil {
		return &StreamResult{Usage: completion.Usage}, fmt.Errorf("llm error: %s", completion.Error.Message)
	}
	if len(completion.Choices) == 0 {
		if completion.Usage != nil {
			return &StreamResult{Usage: completion.Usage}, nil
		}
		return nil, fmt.Errorf("llm response contains no choices")
	}
	choice := completion.Choices[0]
	result := &StreamResult{
		Content:   choice.Message.Content,
		ToolCalls: choice.Message.ToolCalls,
		Usage:     completion.Usage,
	}
	if result.Content == "" {
		result.Content = choice.Delta.Content
	}
	if result.Content != "" {
		if err := onDelta(result.Content); err != nil {
			return result, err
		}
	}
	return result, nil
}

func (c *Client) readSSE(reader io.Reader, onDelta func(string) error) (*StreamResult, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	result := &StreamResult{}
	var content strings.Builder
	toolCalls := make(map[int]ToolCall)
	buildResult := func() *StreamResult {
		result.Content = content.String()
		result.ToolCalls = orderedToolCalls(toolCalls)
		return result
	}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			return buildResult(), nil
		}
		var completion completionResponse
		if err := json.Unmarshal([]byte(data), &completion); err != nil {
			return buildResult(), fmt.Errorf("decode llm stream: %w", err)
		}
		if completion.Usage != nil {
			result.Usage = completion.Usage
		}
		if completion.Error != nil {
			return buildResult(), fmt.Errorf("llm stream error: %s", completion.Error.Message)
		}
		for _, choice := range completion.Choices {
			for _, delta := range choice.Delta.ToolCalls {
				call := toolCalls[delta.Index]
				call.ID += delta.ID
				if delta.Type != "" {
					call.Type = delta.Type
				}
				call.Function.Name += delta.Function.Name
				call.Function.Arguments += delta.Function.Arguments
				toolCalls[delta.Index] = call
			}
			if choice.Delta.Content != "" {
				content.WriteString(choice.Delta.Content)
				if err := onDelta(choice.Delta.Content); err != nil {
					return buildResult(), err
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return buildResult(), fmt.Errorf("read llm stream: %w", err)
	}
	return buildResult(), fmt.Errorf("read llm stream: %w", io.ErrUnexpectedEOF)
}

func orderedToolCalls(callsByIndex map[int]ToolCall) []ToolCall {
	if len(callsByIndex) == 0 {
		return nil
	}
	indexes := make([]int, 0, len(callsByIndex))
	for index := range callsByIndex {
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)
	calls := make([]ToolCall, 0, len(indexes))
	for _, index := range indexes {
		calls = append(calls, callsByIndex[index])
	}
	return calls
}
