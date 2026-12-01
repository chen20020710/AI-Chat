package service

import (
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"sort"
	"strings"

	"ai-chat-server/internal/model"
	htmlstd "golang.org/x/net/html"
)

const (
	maxWebSources       = 10
	maxSourceTitleRunes = 160
	maxSourceTextRunes  = 400
	maxSourceDepth      = 16
	maxSourceNodes      = 4096
)

type webSourceCollector struct {
	sources []model.WebSource
	seen    map[string]struct{}
	nodes   int
}

func extractWebSources(output string) []model.WebSource {
	value, ok := decodeToolJSON(output)
	if !ok {
		return nil
	}
	collector := webSourceCollector{seen: make(map[string]struct{})}
	collector.walk(value, 0)
	if len(collector.sources) == 0 {
		return nil
	}
	return collector.sources
}

func appendExtractedWebSources(existing []model.WebSource, output string) []model.WebSource {
	extracted := extractWebSources(output)
	if len(extracted) == 0 || len(existing) >= maxWebSources {
		return existing
	}
	seen := make(map[string]struct{}, len(existing)+len(extracted))
	for _, source := range existing {
		seen[source.URL] = struct{}{}
	}
	for _, source := range extracted {
		if len(existing) >= maxWebSources {
			break
		}
		if _, duplicate := seen[source.URL]; duplicate {
			continue
		}
		seen[source.URL] = struct{}{}
		existing = append(existing, source)
	}
	return existing
}

func decodeToolJSON(raw string) (any, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, false
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, false
	}
	return value, true
}

func (c *webSourceCollector) walk(value any, depth int) {
	if value == nil || depth > maxSourceDepth || c.nodes >= maxSourceNodes || len(c.sources) >= maxWebSources {
		return
	}
	c.nodes++
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			c.walk(item, depth+1)
			if len(c.sources) >= maxWebSources || c.nodes >= maxSourceNodes {
				return
			}
		}
	case map[string]any:
		if failedToolResult(typed) {
			return
		}
		c.add(typed)
		walkToolObjectValues(c, typed, depth)
	case string:
		trimmed := strings.TrimSpace(typed)
		if len(trimmed) < 2 || trimmed[0] != '{' && trimmed[0] != '[' {
			return
		}
		nested, ok := decodeToolJSON(trimmed)
		if ok {
			c.walk(nested, depth+1)
		}
	}
}

func failedToolResult(object map[string]any) bool {
	if value, exists := object["error"]; exists {
		switch errorValue := value.(type) {
		case string:
			if strings.TrimSpace(errorValue) != "" {
				return true
			}
		case bool:
			if errorValue {
				return true
			}
		case nil:
		default:
			return true
		}
	}
	for _, key := range []string{"isError", "is_error", "success", "ok"} {
		value, exists := object[key]
		if !exists {
			continue
		}
		flag, ok := value.(bool)
		if !ok {
			continue
		}
		if key == "success" || key == "ok" {
			flag = !flag
		}
		if flag {
			return true
		}
	}
	return false
}

func walkToolObjectValues(c *webSourceCollector, object map[string]any, depth int) {
	preferred := []string{"structuredContent", "results", "items", "data", "content", "text"}
	visited := make(map[string]struct{}, len(object))
	for _, key := range preferred {
		value, exists := object[key]
		if !exists {
			continue
		}
		visited[key] = struct{}{}
		c.walk(value, depth+1)
		if len(c.sources) >= maxWebSources || c.nodes >= maxSourceNodes {
			return
		}
	}
	keys := make([]string, 0, len(object))
	for key := range object {
		if _, exists := visited[key]; !exists {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		c.walk(object[key], depth+1)
		if len(c.sources) >= maxWebSources || c.nodes >= maxSourceNodes {
			return
		}
	}
}

func (c *webSourceCollector) add(object map[string]any) {
	if len(c.sources) >= maxWebSources {
		return
	}
	rawURL := firstToolString(object, "url", "link")
	normalizedURL, err := normalizeWebSourceURL(rawURL)
	if err != nil {
		return
	}
	if _, duplicate := c.seen[normalizedURL]; duplicate {
		return
	}
	title := truncateSourceText(firstToolString(object, "title"), maxSourceTitleRunes)
	if title == "" {
		parsed, _ := url.Parse(normalizedURL)
		title = parsed.Hostname()
	}
	snippet := truncateSourceText(firstToolString(object, "snippet", "description", "content"), maxSourceTextRunes)
	c.seen[normalizedURL] = struct{}{}
	c.sources = append(c.sources, model.WebSource{Title: title, URL: normalizedURL, Snippet: snippet})
}

func firstToolString(object map[string]any, keys ...string) string {
	for _, key := range keys {
		value, exists := object[key]
		if !exists {
			continue
		}
		text, ok := value.(string)
		if ok && strings.TrimSpace(text) != "" {
			return text
		}
	}
	return ""
}

func normalizeWebSourceURL(raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.User != nil || parsed.Hostname() == "" {
		return "", errors.New("invalid web source URL")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("unsupported web source scheme")
	}
	hostname := strings.ToLower(parsed.Hostname())
	port := parsed.Port()
	if parsed.Scheme == "http" && port == "80" || parsed.Scheme == "https" && port == "443" {
		port = ""
	}
	switch {
	case strings.Contains(hostname, ":") && port != "":
		parsed.Host = "[" + hostname + "]:" + port
	case strings.Contains(hostname, ":"):
		parsed.Host = "[" + hostname + "]"
	case port != "":
		parsed.Host = hostname + ":" + port
	default:
		parsed.Host = hostname
	}
	parsed.Fragment = ""
	parsed.RawFragment = ""
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	return parsed.String(), nil
}

func truncateSourceText(raw string, limit int) string {
	cleaned := cleanSourceText(raw)
	runes := []rune(cleaned)
	if len(runes) <= limit {
		return cleaned
	}
	if limit <= 1 {
		return string(runes[:limit])
	}
	return string(runes[:limit-1]) + "…"
}

func cleanSourceText(raw string) string {
	tokenizer := htmlstd.NewTokenizer(strings.NewReader(raw))
	var text strings.Builder
	for {
		tokenType := tokenizer.Next()
		switch tokenType {
		case htmlstd.ErrorToken:
			return strings.Join(strings.Fields(text.String()), " ")
		case htmlstd.TextToken:
			text.Write(tokenizer.Text())
			text.WriteByte(' ')
		}
	}
}
