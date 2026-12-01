package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"ai-chat-server/internal/model"
)

func TestFunctionCurrentTimeAndArgumentValidation(t *testing.T) {
	plugin := model.ToolPlugin{
		Name: "clock", Description: "current time", Type: "function", Enabled: true,
		Config: map[string]any{
			"handler": "current_time",
			"parametersSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"timezone": map[string]any{"type": "string"},
				},
				"additionalProperties": false,
			},
		},
	}
	set := buildToolsetForTest(t, plugin)
	if len(set.Declarations()) != 1 || len(set.Unavailable()) != 0 {
		t.Fatalf("unexpected build result: %#v", set.Unavailable())
	}
	output, err := set.Dispatch(context.Background(), "clock", `{"timezone":"Asia/Shanghai"}`)
	if err != nil {
		t.Fatalf("dispatch current_time: %v", err)
	}
	var result struct {
		Time     string `json:"time"`
		Timezone string `json:"timezone"`
	}
	if err = json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode function result: %v", err)
	}
	if result.Timezone != "Asia/Shanghai" {
		t.Fatalf("unexpected timezone %q", result.Timezone)
	}
	if _, err = time.Parse(time.RFC3339, result.Time); err != nil {
		t.Fatalf("time is not RFC3339: %q", result.Time)
	}
	if _, err = set.Dispatch(context.Background(), "clock", `{}`); err != nil {
		t.Fatalf("default UTC dispatch failed: %v", err)
	}
	for _, arguments := range []string{`[]`, `null`, `{"timezone":7}`, `{"unknown":true}`} {
		if _, err = set.Dispatch(context.Background(), "clock", arguments); err == nil {
			t.Fatalf("expected arguments %s to fail", arguments)
		}
	}
	if _, err = set.Dispatch(context.Background(), "clock", `{"timezone":"Not/A_Timezone"}`); err == nil {
		t.Fatal("expected invalid IANA timezone to fail")
	}
	oversized := `{"timezone":"` + strings.Repeat("a", maxToolArgumentBytes) + `"}`
	if _, err = set.Dispatch(context.Background(), "clock", oversized); err == nil || !strings.Contains(err.Error(), "64 KiB") {
		t.Fatalf("expected argument size error, got %v", err)
	}
	if err = set.Close(); err != nil {
		t.Fatalf("close toolset: %v", err)
	}
	if _, err = set.Dispatch(context.Background(), "clock", `{}`); err == nil {
		t.Fatal("expected closed toolset to reject dispatch")
	}
}

func TestFunctionRejectsUnknownHandler(t *testing.T) {
	for _, config := range []map[string]any{
		{"parametersSchema": map[string]any{"type": "object"}},
		{"handler": "exec", "parametersSchema": map[string]any{"type": "object"}},
		{"handler": "current_time"},
	} {
		plugin := model.ToolPlugin{Name: "bad", Type: "function", Enabled: true, Config: config}
		set := buildToolsetForTest(t, plugin)
		if len(set.Declarations()) != 0 || len(set.Unavailable()) != 1 {
			t.Fatalf("expected unavailable function for config %#v", config)
		}
	}
}
