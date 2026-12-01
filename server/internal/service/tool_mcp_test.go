package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ai-chat-server/internal/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func newMCPTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := mcp.NewServer(
		&mcp.Implementation{Name: "test-server", Version: "1.0.0"},
		&mcp.ServerOptions{PageSize: 1, Logger: discardMCPLogger()},
	)
	inputSchema := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"text": map[string]any{"type": "string"}},
		"required":             []string{"text"},
		"additionalProperties": false,
	}
	server.AddTool(&mcp.Tool{Name: "echo", Description: "echo text", InputSchema: inputSchema},
		func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var arguments map[string]any
			_ = json.Unmarshal(req.Params.Arguments, &arguments)
			text, _ := arguments["text"].(string)
			return &mcp.CallToolResult{
				Content:           []mcp.Content{&mcp.TextContent{Text: "echo: " + text}},
				StructuredContent: map[string]any{"echo": text},
			}, nil
		})
	server.AddTool(&mcp.Tool{Name: "fail", InputSchema: map[string]any{"type": "object"}},
		func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "remote tool failure"}},
				IsError: true,
			}, nil
		})
	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{JSONResponse: true},
	)
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-MCP-Test") != "secret-header" {
			http.Error(w, "missing test header", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(httpServer.Close)
	return httpServer
}

func TestMCPStreamableHTTPDiscoveryPaginationAndCall(t *testing.T) {
	server := newMCPTestServer(t)
	plugin := model.ToolPlugin{
		Name: "mcp test", Description: "test MCP", Type: "mcp", Enabled: true,
		Config: map[string]any{
			"allowPrivateNetwork": true,
			"mcpServers": map[string]any{
				"local.server": map[string]any{
					"type": "streamable_http", "url": server.URL,
					"headers":   map[string]any{"X-MCP-Test": "secret-header"},
					"timeoutMs": 5000,
				},
				"unsupported": map[string]any{"type": "stdio", "command": "must-not-run"},
			},
		},
	}
	set := buildToolsetForTest(t, plugin)
	if len(set.Declarations()) != 2 {
		t.Fatalf("expected tools from all list pages, got %d (%#v)", len(set.Declarations()), set.Unavailable())
	}
	if len(set.Unavailable()) != 1 || !strings.Contains(set.Unavailable()[0].Reason, "streamable_http") {
		t.Fatalf("expected only unsupported service to be unavailable: %#v", set.Unavailable())
	}
	echoName := declarationBySuffix(t, set, "_echo")
	output, err := set.Dispatch(context.Background(), echoName, `{"text":"hello"}`)
	if err != nil {
		t.Fatalf("call MCP echo: %v", err)
	}
	var result struct {
		Content           []mcpTextResult   `json:"content"`
		StructuredContent map[string]string `json:"structuredContent"`
		IsError           bool              `json:"isError"`
	}
	if err = json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode MCP result: %v", err)
	}
	if result.IsError || len(result.Content) != 1 || result.Content[0].Text != "echo: hello" || result.StructuredContent["echo"] != "hello" {
		t.Fatalf("unexpected MCP result: %s", output)
	}
	if _, err = set.Dispatch(context.Background(), echoName, `{"text":1}`); err == nil {
		t.Fatal("expected remote input schema to reject invalid argument")
	}
	failName := declarationBySuffix(t, set, "_fail")
	errorOutput, err := set.Dispatch(context.Background(), failName, `{}`)
	if err != nil {
		t.Fatalf("tool-level MCP error should be returned as content: %v", err)
	}
	if !strings.Contains(errorOutput, `"isError":true`) || !strings.Contains(errorOutput, "remote tool failure") {
		t.Fatalf("MCP error details were not preserved: %s", errorOutput)
	}
	if err = set.Close(); err != nil {
		t.Fatalf("close MCP session: %v", err)
	}
}

func TestMCPConfigRejectsPrivateEndpointByDefault(t *testing.T) {
	config := map[string]any{
		"mcpServers": map[string]any{
			"local": map[string]any{"type": "streamable_http", "url": "http://127.0.0.1:9000/mcp"},
		},
	}
	if err := validateMCPConfig(config); err == nil {
		t.Fatal("expected private MCP endpoint to be rejected")
	}
	config["allowPrivateNetwork"] = true
	if err := validateMCPConfig(config); err != nil {
		t.Fatalf("expected explicit private MCP access to pass: %v", err)
	}
}
