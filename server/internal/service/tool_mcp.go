package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"ai-chat-server/internal/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	maxMCPListPages = 100
	maxMCPTools     = 1000
)

type mcpPluginConfig struct {
	allowPrivate bool
	servers      []mcpServerConfig
	invalid      []mcpConfigIssue
}

type mcpConfigIssue struct {
	name   string
	reason string
}

type mcpServerConfig struct {
	name         string
	endpoint     string
	headers      map[string]string
	timeout      time.Duration
	allowPrivate bool
}

func parseMCPConfig(config map[string]any) (mcpPluginConfig, error) {
	var parsed mcpPluginConfig
	if config == nil {
		return parsed, errors.New("MCP 配置不能为空")
	}
	allowPrivate, err := optionalConfigBool(config, "allowPrivateNetwork")
	if err != nil {
		return parsed, err
	}
	serverValue, exists := config["mcpServers"]
	if !exists {
		return parsed, errors.New("MCP 配置缺少 mcpServers")
	}
	serversObject, _, err := configurationObject(serverValue)
	if err != nil || len(serversObject) == 0 {
		return parsed, errors.New("mcpServers 必须是非空 JSON 对象")
	}
	parsed.allowPrivate = allowPrivate
	parsed.servers = make([]mcpServerConfig, 0, len(serversObject))
	seenNames := make(map[string]struct{}, len(serversObject))
	for rawName, rawServer := range serversObject {
		name := strings.TrimSpace(rawName)
		if _, duplicate := seenNames[name]; duplicate {
			parsed.invalid = append(parsed.invalid, mcpConfigIssue{name: name, reason: "MCP 服务名称重复"})
			continue
		}
		seenNames[name] = struct{}{}
		server, serverErr := parseMCPServer(name, rawServer, allowPrivate)
		if serverErr != nil {
			parsed.invalid = append(parsed.invalid, mcpConfigIssue{name: name, reason: serverErr.Error()})
			continue
		}
		parsed.servers = append(parsed.servers, server)
	}
	sort.Slice(parsed.servers, func(i, j int) bool { return parsed.servers[i].name < parsed.servers[j].name })
	sort.Slice(parsed.invalid, func(i, j int) bool { return parsed.invalid[i].name < parsed.invalid[j].name })
	return parsed, nil
}

func parseMCPServer(name string, value any, allowPrivate bool) (mcpServerConfig, error) {
	var parsed mcpServerConfig
	if name == "" {
		return parsed, errors.New("MCP 服务名称不能为空")
	}
	serverObject, _, err := configurationObject(value)
	if err != nil {
		return parsed, errors.New("MCP 服务配置必须是 JSON 对象")
	}
	transport, ok := serverObject["type"].(string)
	if !ok || transport != "streamable_http" {
		return parsed, errors.New("MCP 仅支持 streamable_http 传输")
	}
	endpoint, ok := serverObject["url"].(string)
	if !ok || strings.TrimSpace(endpoint) == "" {
		return parsed, errors.New("MCP 服务缺少 url")
	}
	endpointURL, err := parseToolEndpoint(endpoint, allowPrivate)
	if err != nil {
		return parsed, errors.New("MCP url 无效或被安全策略拒绝")
	}
	headers, err := parseToolHeaders(serverObject["headers"])
	if err != nil {
		return parsed, err
	}
	timeout, err := configTimeout(serverObject)
	if err != nil {
		return parsed, err
	}
	return mcpServerConfig{
		name: name, endpoint: endpointURL.String(), headers: headers, timeout: timeout, allowPrivate: allowPrivate,
	}, nil
}

func validateMCPConfig(config map[string]any) error {
	parsed, err := parseMCPConfig(config)
	if err != nil {
		return err
	}
	if len(parsed.invalid) > 0 {
		return errors.New(parsed.invalid[0].reason)
	}
	return nil
}

func buildMCPTools(ctx context.Context, plugin model.ToolPlugin) pendingTools {
	config, err := parseMCPConfig(plugin.Config)
	if err != nil {
		return pendingTools{unavailable: []UnavailableTool{{
			Name: sanitizeToolName(plugin.Name), Reason: err.Error(),
		}}}
	}
	var result pendingTools
	for _, issue := range config.invalid {
		result.unavailable = append(result.unavailable, UnavailableTool{
			Name: sanitizeToolName(plugin.Name + "_" + issue.name), Reason: issue.reason,
		})
	}
	for _, server := range config.servers {
		server := server
		serviceName := sanitizeToolName(plugin.Name + "_" + server.name)
		tools, session, client, connectErr := discoverMCPServer(ctx, server)
		if client != nil {
			result.closers = append(result.closers, func() error {
				client.CloseIdleConnections()
				return nil
			})
		}
		if connectErr != nil {
			if session != nil {
				_ = session.Close()
			}
			result.unavailable = append(result.unavailable, UnavailableTool{
				Name: serviceName, Reason: "MCP 服务初始化或工具发现失败",
			})
			continue
		}
		result.closers = append(result.closers, session.Close)
		sort.Slice(tools, func(i, j int) bool {
			if tools[i] == nil {
				return false
			}
			if tools[j] == nil {
				return true
			}
			return tools[i].Name < tools[j].Name
		})
		seenRemoteNames := make(map[string]struct{}, len(tools))
		for _, remoteTool := range tools {
			if remoteTool == nil || strings.TrimSpace(remoteTool.Name) == "" {
				result.unavailable = append(result.unavailable, UnavailableTool{
					Name: serviceName, Reason: "MCP 远端工具缺少有效名称",
				})
				continue
			}
			remoteName := remoteTool.Name
			if _, duplicate := seenRemoteNames[remoteName]; duplicate {
				result.unavailable = append(result.unavailable, UnavailableTool{
					Name: sanitizeToolName(serviceName + "_" + remoteName), Reason: "MCP 远端工具名称重复",
				})
				continue
			}
			seenRemoteNames[remoteName] = struct{}{}
			parameters, schema, schemaErr := compileParametersSchema(remoteTool.InputSchema)
			if schemaErr != nil {
				result.unavailable = append(result.unavailable, UnavailableTool{
					Name: sanitizeToolName(serviceName + "_" + remoteName), Reason: "MCP 远端工具 inputSchema 无效",
				})
				continue
			}
			description := remoteTool.Description
			if description == "" {
				description = plugin.Description
			}
			result.tools = append(result.tools, pendingTool{
				name:        plugin.Name + "_" + server.name + "_" + remoteName,
				key:         "mcp:" + plugin.ID + ":" + server.name + ":" + remoteName,
				description: description,
				parameters:  parameters,
				schema:      schema,
				timeout:     server.timeout,
				execute: func(callCtx context.Context, arguments map[string]any, _ json.RawMessage) (string, error) {
					return callMCPTool(callCtx, session, remoteName, arguments)
				},
			})
		}
	}
	return result
}

func discoverMCPServer(ctx context.Context, config mcpServerConfig) ([]*mcp.Tool, *mcp.ClientSession, *http.Client, error) {
	client := newSecureHTTPClient(config.allowPrivate)
	client.Transport = mcpHeaderTransport{base: client.Transport, headers: config.headers}
	discoveryCtx, cancel := context.WithTimeout(ctx, config.timeout)
	defer cancel()
	mcpClient := mcp.NewClient(
		&mcp.Implementation{Name: "ai-chat-server", Version: "1.0.0"},
		&mcp.ClientOptions{Logger: discardMCPLogger()},
	)
	transport := &mcp.StreamableClientTransport{
		Endpoint:             config.endpoint,
		HTTPClient:           client,
		MaxRetries:           -1,
		DisableStandaloneSSE: true,
		MaxEventSize:         maxToolResultBytes,
	}
	session, err := mcpClient.Connect(discoveryCtx, transport, nil)
	if err != nil {
		return nil, nil, client, err
	}
	tools, err := listMCPTools(discoveryCtx, session)
	if err != nil {
		return nil, session, client, err
	}
	return tools, session, client, nil
}

func listMCPTools(ctx context.Context, session *mcp.ClientSession) ([]*mcp.Tool, error) {
	tools := make([]*mcp.Tool, 0)
	cursor := ""
	seenCursors := make(map[string]struct{})
	for page := 0; page < maxMCPListPages; page++ {
		result, err := session.ListTools(ctx, &mcp.ListToolsParams{Cursor: cursor})
		if err != nil || result == nil {
			return nil, errors.New("MCP tools/list failed")
		}
		tools = append(tools, result.Tools...)
		if len(tools) > maxMCPTools {
			return nil, errors.New("MCP tool count exceeds limit")
		}
		if result.NextCursor == "" {
			return tools, nil
		}
		if _, duplicate := seenCursors[result.NextCursor]; duplicate || result.NextCursor == cursor {
			return nil, errors.New("MCP pagination cursor repeated")
		}
		seenCursors[cursor] = struct{}{}
		cursor = result.NextCursor
	}
	return nil, errors.New("MCP pagination exceeds page limit")
}

func callMCPTool(ctx context.Context, session *mcp.ClientSession, remoteName string, arguments map[string]any) (string, error) {
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: remoteName, Arguments: arguments})
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return "", ctx.Err()
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", errors.New("MCP 工具调用超时")
		}
		return "", errors.New("MCP 工具调用失败")
	}
	if result == nil {
		return "", errors.New("MCP 工具返回空结果")
	}
	output := struct {
		Content           []mcpTextResult `json:"content"`
		StructuredContent any             `json:"structuredContent,omitempty"`
		IsError           bool            `json:"isError"`
		OmittedContent    int             `json:"omittedContent,omitempty"`
	}{
		Content:           make([]mcpTextResult, 0, len(result.Content)),
		StructuredContent: result.StructuredContent,
		IsError:           result.IsError,
	}
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			output.Content = append(output.Content, mcpTextResult{Type: "text", Text: text.Text})
		} else {
			output.OmittedContent++
		}
	}
	encoded, err := json.Marshal(output)
	if err != nil {
		return "", errors.New("MCP 工具结果序列化失败")
	}
	return string(encoded), nil
}

type mcpTextResult struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type mcpHeaderTransport struct {
	base    http.RoundTripper
	headers map[string]string
}

func (t mcpHeaderTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header = req.Header.Clone()
	for name, value := range t.headers {
		clone.Header.Set(name, value)
	}
	return t.base.RoundTrip(clone)
}

func discardMCPLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
