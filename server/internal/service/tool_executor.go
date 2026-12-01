package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"ai-chat-server/internal/pkg/llm"
	"ai-chat-server/internal/repository"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

const (
	maxToolArgumentBytes = 64 << 10
	maxToolResultBytes   = 1 << 20
	maxToolNameLength    = 64
	defaultToolTimeout   = 60 * time.Second
	maxToolTimeout       = 120 * time.Second
)

// ToolRuntime builds the tools bound to an agent for one chat request.
type ToolRuntime interface {
	Build(context.Context, []string) (Toolset, error)
}

// Toolset exposes model declarations and dispatches model tool calls.
type Toolset interface {
	Declarations() []llm.Tool
	Unavailable() []UnavailableTool
	Dispatch(context.Context, string, string) (string, error)
	Close() error
}

// UnavailableTool describes a tool that cannot be declared or called safely.
type UnavailableTool struct {
	Name   string
	Reason string
}

type toolRuntime struct {
	repo *repository.ToolRepository
}

// NewToolRuntime creates a repository-backed runtime suitable for ChatService injection.
func NewToolRuntime(repo *repository.ToolRepository) ToolRuntime {
	return &toolRuntime{repo: repo}
}

type toolExecuteFunc func(context.Context, map[string]any, json.RawMessage) (string, error)

type pendingTool struct {
	name        string
	key         string
	description string
	parameters  json.RawMessage
	schema      *jsonschema.Schema
	execute     toolExecuteFunc
	timeout     time.Duration
}

type pendingTools struct {
	tools       []pendingTool
	unavailable []UnavailableTool
	closers     []func() error
}

type executableTool struct {
	declaration llm.Tool
	schema      *jsonschema.Schema
	execute     toolExecuteFunc
	timeout     time.Duration
}

type runtimeToolset struct {
	tools        map[string]executableTool
	declarations []llm.Tool
	unavailable  []UnavailableTool
	closers      []func() error
	closed       atomic.Bool
	closeOnce    sync.Once
	closeErr     error
}

func (r *toolRuntime) Build(ctx context.Context, ids []string) (Toolset, error) {
	result := &runtimeToolset{
		tools:        make(map[string]executableTool),
		declarations: make([]llm.Tool, 0),
		unavailable:  make([]UnavailableTool, 0),
		closers:      make([]func() error, 0),
	}
	if len(ids) == 0 {
		return result, nil
	}
	if r == nil || r.repo == nil {
		return nil, errors.New("tool repository is not configured")
	}
	plugins, err := r.repo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load tools: %w", err)
	}
	sort.Slice(plugins, func(i, j int) bool { return plugins[i].ID < plugins[j].ID })

	pending := make([]pendingTool, 0, len(plugins))
	for i := range plugins {
		plugin := &plugins[i]
		if !plugin.Enabled {
			continue
		}
		var built pendingTools
		switch plugin.Type {
		case "function":
			built = buildFunctionTool(*plugin)
		case "http":
			built = buildHTTPTool(*plugin)
		case "mcp":
			built = buildMCPTools(ctx, *plugin)
		default:
			built.unavailable = []UnavailableTool{{
				Name: sanitizeToolName(plugin.Name), Reason: "不支持的工具类型",
			}}
		}
		result.unavailable = append(result.unavailable, built.unavailable...)
		result.closers = append(result.closers, built.closers...)
		for _, tool := range built.tools {
			tool := tool
			if tool.execute == nil || tool.schema == nil || len(tool.parameters) == 0 {
				result.unavailable = append(result.unavailable, UnavailableTool{
					Name: sanitizeToolName(tool.name), Reason: "工具配置不完整",
				})
				continue
			}
			pending = append(pending, tool)
		}
	}

	sort.Slice(pending, func(i, j int) bool {
		if pending[i].key == pending[j].key {
			return pending[i].name < pending[j].name
		}
		return pending[i].key < pending[j].key
	})
	allocator := newToolNameAllocator()
	for _, tool := range pending {
		name, allocateErr := allocator.allocate(tool.name, tool.key)
		if allocateErr != nil {
			result.unavailable = append(result.unavailable, UnavailableTool{
				Name: sanitizeToolName(tool.name), Reason: "工具名称映射冲突",
			})
			continue
		}
		timeout := tool.timeout
		if timeout <= 0 {
			timeout = defaultToolTimeout
		}
		declaration := llm.Tool{
			Type: "function",
			Function: llm.FunctionSpec{
				Name:        name,
				Description: tool.description,
				Parameters:  append(json.RawMessage(nil), tool.parameters...),
			},
		}
		result.tools[name] = executableTool{
			declaration: declaration,
			schema:      tool.schema,
			execute:     tool.execute,
			timeout:     timeout,
		}
		result.declarations = append(result.declarations, declaration)
	}
	sort.Slice(result.declarations, func(i, j int) bool {
		return result.declarations[i].Function.Name < result.declarations[j].Function.Name
	})
	sort.Slice(result.unavailable, func(i, j int) bool {
		if result.unavailable[i].Name == result.unavailable[j].Name {
			return result.unavailable[i].Reason < result.unavailable[j].Reason
		}
		return result.unavailable[i].Name < result.unavailable[j].Name
	})
	return result, nil
}

func (s *runtimeToolset) Declarations() []llm.Tool {
	declarations := make([]llm.Tool, len(s.declarations))
	copy(declarations, s.declarations)
	return declarations
}

func (s *runtimeToolset) Unavailable() []UnavailableTool {
	unavailable := make([]UnavailableTool, len(s.unavailable))
	copy(unavailable, s.unavailable)
	return unavailable
}

func (s *runtimeToolset) Dispatch(ctx context.Context, name, rawArguments string) (string, error) {
	if s.closed.Load() {
		return "", errors.New("工具集已关闭")
	}
	tool, ok := s.tools[name]
	if !ok {
		return "", errors.New("工具不存在或不可用")
	}
	if len(rawArguments) > maxToolArgumentBytes {
		return "", errors.New("工具参数超过 64 KiB 限制")
	}
	arguments, raw, err := decodeToolArguments(rawArguments)
	if err != nil {
		return "", err
	}
	if err = tool.schema.Validate(arguments); err != nil {
		return "", errors.New("工具参数不符合 JSON Schema")
	}
	if tool.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, tool.timeout)
		defer cancel()
	}
	output, err := tool.execute(ctx, arguments, raw)
	if err != nil {
		return "", err
	}
	if len(output) > maxToolResultBytes {
		return "", errors.New("工具结果超过 1 MiB 限制")
	}
	if !utf8.ValidString(output) {
		return "", errors.New("工具结果不是有效 UTF-8 文本")
	}
	return output, nil
}

func (s *runtimeToolset) Close() error {
	s.closeOnce.Do(func() {
		s.closed.Store(true)
		for i := len(s.closers) - 1; i >= 0; i-- {
			if err := s.closers[i](); err != nil {
				s.closeErr = errors.Join(s.closeErr, err)
			}
		}
	})
	return s.closeErr
}

func decodeToolArguments(rawArguments string) (map[string]any, json.RawMessage, error) {
	decoder := json.NewDecoder(strings.NewReader(rawArguments))
	decoder.UseNumber()
	var arguments map[string]any
	if err := decoder.Decode(&arguments); err != nil || arguments == nil {
		return nil, nil, errors.New("工具参数必须是合法 JSON 对象")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, nil, errors.New("工具参数必须是单个 JSON 对象")
	}
	return arguments, json.RawMessage(rawArguments), nil
}

func compileParametersSchema(value any) (json.RawMessage, *jsonschema.Schema, error) {
	object, raw, err := configurationObject(value)
	if err != nil {
		return nil, nil, errors.New("parametersSchema 必须是 JSON 对象")
	}
	if schemaType, exists := object["type"]; exists {
		typeName, ok := schemaType.(string)
		if !ok || typeName != "object" {
			return nil, nil, errors.New("parametersSchema 的 type 必须为 object")
		}
	} else {
		object["type"] = "object"
		raw, err = json.Marshal(object)
		if err != nil {
			return nil, nil, errors.New("parametersSchema 无法序列化")
		}
	}
	compiler := jsonschema.NewCompiler()
	compiler.LoadURL = func(string) (io.ReadCloser, error) {
		return nil, errors.New("external schema references are disabled")
	}
	if err = compiler.AddResource("tool-schema.json", bytes.NewReader(raw)); err != nil {
		return nil, nil, errors.New("parametersSchema 不是合法 JSON Schema")
	}
	schema, err := compiler.Compile("tool-schema.json")
	if err != nil {
		return nil, nil, errors.New("parametersSchema 不是合法 JSON Schema")
	}
	return raw, schema, nil
}

func configurationObject(value any) (map[string]any, json.RawMessage, error) {
	var raw []byte
	switch typed := value.(type) {
	case json.RawMessage:
		raw = append([]byte(nil), typed...)
	case []byte:
		raw = append([]byte(nil), typed...)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, nil, err
		}
		raw = encoded
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var object map[string]any
	if err := decoder.Decode(&object); err != nil || object == nil {
		return nil, nil, errors.New("value must be an object")
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, nil, errors.New("value must contain one object")
	}
	return object, json.RawMessage(raw), nil
}

func optionalConfigBool(config map[string]any, key string) (bool, error) {
	value, exists := config[key]
	if !exists {
		return false, nil
	}
	enabled, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("%s 必须为布尔值", key)
	}
	return enabled, nil
}

func configTimeout(config map[string]any) (time.Duration, error) {
	value, exists := config["timeoutMs"]
	if !exists {
		return defaultToolTimeout, nil
	}
	var parsed int64
	var err error
	switch number := value.(type) {
	case json.Number:
		parsed, err = number.Int64()
	case int:
		parsed = int64(number)
	case int64:
		parsed = number
	case float64:
		parsed = int64(number)
		if float64(parsed) != number {
			err = errors.New("timeout is not an integer")
		}
	default:
		return 0, errors.New("timeoutMs 必须为整数")
	}
	if err != nil || parsed < 1 || parsed > maxToolTimeout.Milliseconds() {
		return 0, errors.New("timeoutMs 须为 1-60000 的整数")
	}
	return time.Duration(parsed) * time.Millisecond, nil
}

type toolNameAllocator struct {
	used map[string]struct{}
	keys map[string]struct{}
}

func newToolNameAllocator() *toolNameAllocator {
	return &toolNameAllocator{used: make(map[string]struct{}), keys: make(map[string]struct{})}
}

func (a *toolNameAllocator) allocate(rawName, key string) (string, error) {
	if _, exists := a.keys[key]; exists {
		return "", errors.New("duplicate tool key")
	}
	base := sanitizeToolName(rawName)
	if _, exists := a.used[base]; !exists {
		a.used[base] = struct{}{}
		a.keys[key] = struct{}{}
		return base, nil
	}
	for attempt := 0; attempt < 100; attempt++ {
		digest := sha256.Sum256([]byte(fmt.Sprintf("%s#%d", key, attempt)))
		suffix := "_" + hex.EncodeToString(digest[:])[:10]
		prefix := base
		if len(prefix) > maxToolNameLength-len(suffix) {
			prefix = prefix[:maxToolNameLength-len(suffix)]
		}
		candidate := prefix + suffix
		if _, exists := a.used[candidate]; exists {
			continue
		}
		a.used[candidate] = struct{}{}
		a.keys[key] = struct{}{}
		return candidate, nil
	}
	return "", errors.New("cannot allocate tool name")
}

func sanitizeToolName(raw string) string {
	var builder strings.Builder
	builder.Grow(len(raw))
	lastUnderscore := false
	for _, r := range strings.TrimSpace(raw) {
		valid := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_'
		if valid {
			builder.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			builder.WriteByte('_')
			lastUnderscore = true
		}
	}
	name := strings.Trim(builder.String(), "_")
	if name == "" {
		name = "tool"
	}
	if len(name) > maxToolNameLength {
		name = name[:maxToolNameLength]
	}
	return name
}
