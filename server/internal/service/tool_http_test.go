package service

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"ai-chat-server/internal/model"
)

func httpPluginForTest(endpoint, method string, schema map[string]any) model.ToolPlugin {
	return model.ToolPlugin{
		Name: "http_tool", Type: "http", Enabled: true,
		Config: map[string]any{
			"endpoint": endpoint, "method": method, "allowPrivateNetwork": true,
			"headers":          map[string]any{"X-Test": "test-secret"},
			"parametersSchema": schema, "timeoutMs": 5000,
		},
	}
}

func TestHTTPToolPostJSONAndHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-Test") != "test-secret" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != `{"value":"hello","count":2}` {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"value": map[string]any{"type": "string"},
			"count": map[string]any{"type": "integer"},
		},
		"required": []any{"value", "count"},
	}
	set := buildToolsetForTest(t, httpPluginForTest(server.URL, http.MethodPost, schema))
	output, err := set.Dispatch(context.Background(), "http_tool", `{"value":"hello","count":2}`)
	if err != nil {
		t.Fatalf("dispatch POST: %v", err)
	}
	if output != `{"ok":true}` {
		t.Fatalf("unexpected output %q", output)
	}
}

func TestHTTPToolGetQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Method != http.MethodGet || query.Get("fixed") != "1" || query.Get("q") != "hello world" ||
			len(query["tag"]) != 2 || query["tag"][0] != "a" || query["tag"][1] != "2" {
			http.Error(w, "bad query", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"q":   map[string]any{"type": "string"},
			"tag": map[string]any{"type": "array", "items": map[string]any{"type": []any{"string", "integer"}}},
		},
	}
	set := buildToolsetForTest(t, httpPluginForTest(server.URL+"?fixed=1", http.MethodGet, schema))
	output, err := set.Dispatch(context.Background(), "http_tool", `{"q":"hello world","tag":["a",2]}`)
	if err != nil || output != "ok" {
		t.Fatalf("dispatch GET: output=%q err=%v", output, err)
	}
}

func TestHTTPToolRejectsRedirectAndSanitizesHTTPError(t *testing.T) {
	var finalCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/final", http.StatusFound)
		case "/final":
			finalCalls.Add(1)
			_, _ = w.Write([]byte("should not follow"))
		default:
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("secret-response-body"))
		}
	}))
	defer server.Close()
	schema := map[string]any{"type": "object"}
	redirectSet := buildToolsetForTest(t, httpPluginForTest(server.URL+"/redirect", http.MethodGet, schema))
	if _, err := redirectSet.Dispatch(context.Background(), "http_tool", `{}`); err == nil || !strings.Contains(err.Error(), "302") {
		t.Fatalf("expected redirect status error, got %v", err)
	}
	if finalCalls.Load() != 0 {
		t.Fatal("redirect target was called")
	}
	errorSet := buildToolsetForTest(t, httpPluginForTest(server.URL+"/error", http.MethodGet, schema))
	_, err := errorSet.Dispatch(context.Background(), "http_tool", `{}`)
	if err == nil || strings.Contains(err.Error(), "secret-response-body") || !strings.Contains(err.Error(), "502") {
		t.Fatalf("HTTP error leaked body or omitted status: %v", err)
	}
}

func TestHTTPToolResultLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", maxToolResultBytes+1)))
	}))
	defer server.Close()
	set := buildToolsetForTest(t, httpPluginForTest(server.URL, http.MethodGet, map[string]any{"type": "object"}))
	_, err := set.Dispatch(context.Background(), "http_tool", `{}`)
	if err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("expected result size error, got %v", err)
	}
}

func TestHTTPPrivateNetworkPolicyAndDNSCheck(t *testing.T) {
	config := map[string]any{
		"endpoint": "http://127.0.0.1:8080", "method": "GET",
		"parametersSchema": map[string]any{"type": "object"},
	}
	if _, err := parseHTTPToolConfig(config); err == nil {
		t.Fatal("expected loopback endpoint to be rejected")
	}
	config["allowPrivateNetwork"] = true
	if _, err := parseHTTPToolConfig(config); err != nil {
		t.Fatalf("private endpoint should be explicitly allowed: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	dial := secureToolDialContext(false)
	if connection, dialErr := dial(ctx, "tcp", net.JoinHostPort("localhost", port)); dialErr == nil {
		_ = connection.Close()
		t.Fatal("expected DNS-resolved loopback address to be rejected")
	}
	allowDial := secureToolDialContext(true)
	connection, err := allowDial(ctx, "tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatalf("explicit private access failed: %v", err)
	}
	_ = connection.Close()
}

func TestHTTPConfigValidation(t *testing.T) {
	valid := map[string]any{
		"endpoint": "https://example.com", "parametersSchema": map[string]any{"type": "object"},
	}
	parsed, err := parseHTTPToolConfig(valid)
	if err != nil || parsed.method != http.MethodPost || parsed.timeout != defaultToolTimeout {
		t.Fatalf("unexpected default config: %#v, %v", parsed, err)
	}
	for name, mutate := range map[string]func(map[string]any){
		"method":       func(c map[string]any) { c["method"] = "DELETE" },
		"timeout":      func(c map[string]any) { c["timeoutMs"] = 60001 },
		"schema":       func(c map[string]any) { c["parametersSchema"] = map[string]any{"type": "array"} },
		"header":       func(c map[string]any) { c["headers"] = map[string]any{"Host": "evil.example"} },
		"private type": func(c map[string]any) { c["allowPrivateNetwork"] = "true" },
	} {
		t.Run(name, func(t *testing.T) {
			candidate := map[string]any{"endpoint": "https://example.com", "parametersSchema": map[string]any{"type": "object"}}
			mutate(candidate)
			if _, configErr := parseHTTPToolConfig(candidate); configErr == nil {
				t.Fatal("expected configuration error")
			}
		})
	}
}

func TestHTTPToolTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(30 * time.Millisecond)
		_, _ = fmt.Fprint(w, "late")
	}))
	defer server.Close()
	plugin := httpPluginForTest(server.URL, http.MethodGet, map[string]any{"type": "object"})
	plugin.Config["timeoutMs"] = 1
	set := buildToolsetForTest(t, plugin)
	if _, err := set.Dispatch(context.Background(), "http_tool", `{}`); err == nil || !strings.Contains(err.Error(), "超时") {
		t.Fatalf("expected timeout, got %v", err)
	}
}
