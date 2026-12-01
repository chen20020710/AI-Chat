package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ai-chat-server/internal/model"
)

func validFunctionToolInput() ToolInput {
	return ToolInput{
		Name: "clock", Type: "function",
		Config: map[string]any{
			"handler": "current_time", "parametersSchema": map[string]any{"type": "object"},
		},
	}
}

func TestAdminCreateAndUpdateToolValidateConfig(t *testing.T) {
	repo := newToolRepositoryForTest(t)
	admin := &AdminService{tools: repo}
	ctx := context.Background()
	created, err := admin.CreateTool(ctx, validFunctionToolInput())
	if err != nil {
		t.Fatalf("create valid function: %v", err)
	}
	invalid := validFunctionToolInput()
	invalid.Config = map[string]any{
		"handler": "shell_exec", "parametersSchema": map[string]any{"type": "object"},
	}
	if _, err = admin.CreateTool(ctx, invalid); !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected invalid handler error, got %v", err)
	}
	if _, err = admin.UpdateTool(ctx, created.ID, invalid); !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected invalid update error, got %v", err)
	}
	stored, err := repo.GetByID(ctx, created.ID)
	if err != nil || stored.Config["handler"] != "current_time" {
		t.Fatalf("invalid update changed stored tool: %#v, %v", stored, err)
	}
}

func TestAdminToolTypeConfigValidation(t *testing.T) {
	tests := []struct {
		name   string
		plugin model.ToolPlugin
		valid  bool
	}{
		{
			name: "valid HTTP",
			plugin: model.ToolPlugin{Name: "http", Type: "http", Config: map[string]any{
				"endpoint": "https://example.com", "method": "GET",
				"parametersSchema": map[string]any{"type": "object"}, "timeoutMs": 1000,
			}},
			valid: true,
		},
		{
			name: "invalid HTTP schema",
			plugin: model.ToolPlugin{Name: "http", Type: "http", Config: map[string]any{
				"endpoint": "https://example.com", "parametersSchema": map[string]any{"type": "string"},
			}},
		},
		{
			name: "valid MCP",
			plugin: model.ToolPlugin{Name: "mcp", Type: "mcp", Config: map[string]any{
				"mcpServers": map[string]any{
					"remote": map[string]any{"type": "streamable_http", "url": "https://example.com/mcp"},
				},
			}},
			valid: true,
		},
		{
			name: "reject SSE",
			plugin: model.ToolPlugin{Name: "mcp", Type: "mcp", Config: map[string]any{
				"mcpServers": map[string]any{
					"remote": map[string]any{"type": "sse", "url": "https://example.com/sse"},
				},
			}},
		},
		{
			name: "one bad MCP service invalidates admin write",
			plugin: model.ToolPlugin{Name: "mcp", Type: "mcp", Config: map[string]any{
				"mcpServers": map[string]any{
					"good": map[string]any{"type": "streamable_http", "url": "https://example.com/mcp"},
					"bad":  map[string]any{"type": "stdio"},
				},
			}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateTool(&test.plugin)
			if test.valid && err != nil {
				t.Fatalf("expected valid config: %v", err)
			}
			if !test.valid && !errors.Is(err, ErrInvalidParameter) {
				t.Fatalf("expected invalid parameter error, got %v", err)
			}
		})
	}
}

func TestAdminReadsHistoricalInvalidToolWithoutBlocking(t *testing.T) {
	repo := newToolRepositoryForTest(t)
	admin := &AdminService{tools: repo}
	legacy := &model.ToolPlugin{
		Name: "legacy", Type: "function", Enabled: true,
		Config: map[string]any{"test": true, "version": "old"},
	}
	if err := repo.Create(context.Background(), legacy); err != nil {
		t.Fatal(err)
	}
	tools, err := admin.ListTools(context.Background())
	if err != nil || len(tools) != 1 || tools[0].ID != legacy.ID {
		t.Fatalf("historical tool read was blocked: %#v, %v", tools, err)
	}
}

func TestAdminDisableHistoricalInvalidTool(t *testing.T) {
	repo := newToolRepositoryForTest(t)
	admin := &AdminService{tools: repo}
	ctx := context.Background()
	legacy := &model.ToolPlugin{
		Name: "legacy", Description: "historical", Type: "function", Enabled: true,
		Config: map[string]any{"test": true, "version": "old"},
	}
	if err := repo.Create(ctx, legacy); err != nil {
		t.Fatal(err)
	}

	disabled := false
	updated, err := admin.UpdateTool(ctx, legacy.ID, ToolInput{Enabled: &disabled})
	if err != nil {
		t.Fatalf("disable historical invalid tool: %v", err)
	}
	if updated.Enabled || updated.Name != legacy.Name || updated.Description != legacy.Description || updated.Type != legacy.Type || updated.Config["version"] != "old" {
		t.Fatalf("disable changed historical configuration: %#v", updated)
	}

	enabled := true
	if _, err = admin.UpdateTool(ctx, legacy.ID, ToolInput{
		Name: legacy.Name, Description: legacy.Description, Type: legacy.Type,
		Config: legacy.Config, Enabled: &enabled,
	}); !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected enabling invalid configuration to fail, got %v", err)
	}
}

func TestAgentSystemPromptRuneLimit(t *testing.T) {
	service := &AgentService{}
	agent := &model.Agent{
		Name: "agent", Type: "thirdparty", Enabled: false,
		SystemPrompt: strings.Repeat("界", 4000),
	}
	if err := service.validateAgent(context.Background(), agent); err != nil {
		t.Fatalf("4000 Unicode characters should be accepted: %v", err)
	}
	agent.SystemPrompt += "界"
	if err := service.validateAgent(context.Background(), agent); !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected 4001 Unicode characters to fail, got %v", err)
	}
}
