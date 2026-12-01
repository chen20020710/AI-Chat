package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"ai-chat-server/internal/model"
)

func TestExtractWebSourcesParsesStructuredContentAndTextJSON(t *testing.T) {
	output := `{
		"structuredContent":{"results":[
			{"title":"  <b>Go &amp; Go</b>  ","url":"HTTPS://EXAMPLE.COM:443/search?q=go#section","description":"<p>Hello <strong>world</strong></p>"},
			{"ok":false,"title":"failure","url":"https://failed.example"}
		]},
		"content":[{"type":"text","text":"{\"items\":[{\"title\":\"duplicate\",\"link\":\"https://example.com/search?q=go#other\"},{\"title\":\"invalid\",\"url\":\"javascript:alert(1)\"},{\"title\":\"Example\",\"link\":\"http://Example.org:80\",\"content\":\" text   content \"}]}"}]
	}`

	sources := extractWebSources(output)
	if len(sources) != 2 {
		t.Fatalf("source count = %d, want 2: %+v", len(sources), sources)
	}
	if sources[0].Title != "Go & Go" || sources[0].URL != "https://example.com/search?q=go" || sources[0].Snippet != "Hello world" {
		t.Fatalf("structured source was not cleaned: %+v", sources[0])
	}
	if sources[1].Title != "Example" || sources[1].URL != "http://example.org/" || sources[1].Snippet != "text content" {
		t.Fatalf("text JSON source was not parsed: %+v", sources[1])
	}
}

func TestExtractWebSourcesRejectsInvalidFailedAndPlaceholderResults(t *testing.T) {
	tests := []string{
		"",
		"not json",
		toolCallLimitResult,
		toolDispatchErrorResult,
		`{"isError":true,"results":[{"title":"failed","url":"https://failed.example"}]}`,
		`{"error":"search unavailable","results":[{"title":"stale","url":"https://failed.example"}]}`,
		`{"error":{"message":"search unavailable"},"results":[{"title":"stale","url":"https://failed.example"}]}`,
		`{"data":{"items":[{"title":"relative","url":"/relative"},{"title":"file","url":"file:///tmp/a"},{"title":"credentials","url":"https://user:pass@example.com"},{"title":"missing host","url":"https:///path"}]}}`,
		`{"results":[{"title":"missing URL"}]}`,
	}
	for _, output := range tests {
		if sources := extractWebSources(output); len(sources) != 0 {
			t.Errorf("extractWebSources(%q) = %+v, want no sources", output, sources)
		}
	}
}

func TestExtractWebSourcesSupportsNestedDataAndFallsBackToHostTitle(t *testing.T) {
	output := `{"data":{"results":[{"url":"https://Example.com","snippet":"  first   snippet  "}]}}`
	sources := extractWebSources(output)
	if len(sources) != 1 || sources[0].Title != "example.com" || sources[0].URL != "https://example.com/" || sources[0].Snippet != "first snippet" {
		t.Fatalf("unexpected nested source: %+v", sources)
	}
}

func TestExtractWebSourcesSkipsOnlyNestedErrorResults(t *testing.T) {
	output := `{"results":[{"error":"stale result","title":"failed","url":"https://failed.example"},{"error":"","title":"valid","url":"https://example.com"}]}`
	sources := extractWebSources(output)
	if len(sources) != 1 || sources[0].Title != "valid" {
		t.Fatalf("nested error result was not isolated: %+v", sources)
	}
}

func TestExtractWebSourcesDeduplicatesTruncatesAndLimits(t *testing.T) {
	items := make([]map[string]any, 0, maxWebSources+3)
	for index := 0; index < maxWebSources+2; index++ {
		items = append(items, map[string]any{
			"title":   strings.Repeat("题", maxSourceTitleRunes+20),
			"url":     fmt.Sprintf("https://example.com/%d#fragment", index),
			"snippet": strings.Repeat("文", maxSourceTextRunes+20),
		})
	}
	items = append(items, map[string]any{"title": "duplicate", "url": "https://example.com/0#another"})
	encoded, err := json.Marshal(map[string]any{"items": items})
	if err != nil {
		t.Fatal(err)
	}
	sources := extractWebSources(string(encoded))
	if len(sources) != maxWebSources {
		t.Fatalf("source count = %d, want %d", len(sources), maxWebSources)
	}
	for _, source := range sources {
		if len([]rune(source.Title)) != maxSourceTitleRunes || len([]rune(source.Snippet)) != maxSourceTextRunes {
			t.Fatalf("source length was not limited: %+v", source)
		}
		if strings.Contains(source.URL, "#") {
			t.Fatalf("fragment was not removed: %s", source.URL)
		}
	}

	merged := appendExtractedWebSources(sources[:1], string(encoded))
	if len(merged) != maxWebSources {
		t.Fatalf("merged source count = %d, want %d", len(merged), maxWebSources)
	}
	if merged[0] != sources[0] {
		t.Fatalf("existing source changed: %+v", merged[0])
	}
}

func TestExecutionSummaryDeepCopyAndOptionalMetadata(t *testing.T) {
	original := model.ExecutionSummary{
		Version: 1, Steps: []model.ExecutionStep{{ID: "generate"}},
		Sources:            []model.WebSource{{Title: "source", URL: "https://example.com"}},
		SuggestedQuestions: []string{"question"},
	}
	cloned := cloneExecutionSummary(original)
	cloned.Steps[0].ID = "changed"
	cloned.Sources[0].URL = "https://changed.example"
	cloned.SuggestedQuestions[0] = "changed"
	if original.Steps[0].ID != "generate" || original.Sources[0].URL != "https://example.com" || original.SuggestedQuestions[0] != "question" {
		t.Fatalf("execution summary was shallow copied: %+v", original)
	}

	encoded, err := json.Marshal(model.ExecutionSummary{Version: 1, Steps: []model.ExecutionStep{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"thoughtSummary", "sources", "suggestedQuestions"} {
		if strings.Contains(string(encoded), field) {
			t.Errorf("empty optional metadata %q was serialized: %s", field, encoded)
		}
	}
}
