package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ai-chat-server/internal/model"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"golang.org/x/net/http/httpguts"
)

type httpToolConfig struct {
	endpoint     *url.URL
	method       string
	headers      map[string]string
	parameters   json.RawMessage
	schema       *jsonschema.Schema
	timeout      time.Duration
	allowPrivate bool
}

func buildHTTPTool(plugin model.ToolPlugin) pendingTools {
	config, err := parseHTTPToolConfig(plugin.Config)
	if err != nil {
		return pendingTools{unavailable: []UnavailableTool{{
			Name: sanitizeToolName(plugin.Name), Reason: err.Error(),
		}}}
	}
	client := newSecureHTTPClient(config.allowPrivate)
	execute := func(ctx context.Context, arguments map[string]any, raw json.RawMessage) (string, error) {
		return executeHTTPRequest(ctx, client, config, arguments, raw)
	}
	return pendingTools{
		tools: []pendingTool{{
			name:        plugin.Name,
			key:         "http:" + plugin.ID,
			description: plugin.Description,
			parameters:  config.parameters,
			schema:      config.schema,
			timeout:     config.timeout,
			execute:     execute,
		}},
		closers: []func() error{func() error {
			client.CloseIdleConnections()
			return nil
		}},
	}
}

func parseHTTPToolConfig(config map[string]any) (httpToolConfig, error) {
	var parsed httpToolConfig
	if config == nil {
		return parsed, errors.New("HTTP 配置不能为空")
	}
	allowPrivate, err := optionalConfigBool(config, "allowPrivateNetwork")
	if err != nil {
		return parsed, err
	}
	endpointValue, ok := config["endpoint"].(string)
	if !ok || strings.TrimSpace(endpointValue) == "" {
		return parsed, errors.New("HTTP 配置缺少 endpoint")
	}
	endpoint, err := parseToolEndpoint(endpointValue, allowPrivate)
	if err != nil {
		return parsed, err
	}
	method := http.MethodPost
	if value, exists := config["method"]; exists {
		configured, valid := value.(string)
		if !valid {
			return parsed, errors.New("HTTP method 必须为 GET 或 POST")
		}
		method = strings.ToUpper(strings.TrimSpace(configured))
	}
	if method != http.MethodGet && method != http.MethodPost {
		return parsed, errors.New("HTTP method 仅支持 GET/POST")
	}
	headers, err := parseToolHeaders(config["headers"])
	if err != nil {
		return parsed, err
	}
	schemaValue, exists := config["parametersSchema"]
	if !exists {
		return parsed, errors.New("HTTP 配置缺少 parametersSchema")
	}
	parameters, schema, err := compileParametersSchema(schemaValue)
	if err != nil {
		return parsed, err
	}
	timeout, err := configTimeout(config)
	if err != nil {
		return parsed, err
	}
	return httpToolConfig{
		endpoint: endpoint, method: method, headers: headers, parameters: parameters,
		schema: schema, timeout: timeout, allowPrivate: allowPrivate,
	}, nil
}

func executeHTTPRequest(ctx context.Context, client *http.Client, config httpToolConfig, arguments map[string]any, raw json.RawMessage) (string, error) {
	endpoint := *config.endpoint
	var body io.Reader
	if config.method == http.MethodGet {
		query := endpoint.Query()
		for key, value := range arguments {
			values, err := queryValues(value)
			if err != nil {
				return "", errors.New("HTTP GET 参数仅支持标量或标量数组")
			}
			query.Del(key)
			for _, item := range values {
				query.Add(key, item)
			}
		}
		endpoint.RawQuery = query.Encode()
	} else {
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, config.method, endpoint.String(), body)
	if err != nil {
		return "", errors.New("HTTP 工具请求创建失败")
	}
	for key, value := range config.headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Accept", "application/json")
	if config.method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return "", ctx.Err()
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", errors.New("HTTP 工具请求超时")
		}
		return "", errors.New("HTTP 工具请求失败或目标地址被安全策略拒绝")
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("HTTP 工具返回非成功状态码 %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxToolResultBytes+1))
	if err != nil {
		return "", errors.New("HTTP 工具响应读取失败")
	}
	if len(data) > maxToolResultBytes {
		return "", errors.New("HTTP 工具响应超过 1 MiB 限制")
	}
	return string(data), nil
}

func queryValues(value any) ([]string, error) {
	if values, ok := value.([]any); ok {
		result := make([]string, 0, len(values))
		for _, item := range values {
			encoded, err := queryScalar(item)
			if err != nil {
				return nil, err
			}
			result = append(result, encoded)
		}
		return result, nil
	}
	encoded, err := queryScalar(value)
	if err != nil {
		return nil, err
	}
	return []string{encoded}, nil
}

func queryScalar(value any) (string, error) {
	switch typed := value.(type) {
	case string:
		return typed, nil
	case json.Number:
		return typed.String(), nil
	case bool:
		return strconv.FormatBool(typed), nil
	case float64:
		return strconv.FormatFloat(typed, 'g', -1, 64), nil
	default:
		return "", errors.New("query value must be scalar")
	}
}

func parseToolHeaders(value any) (map[string]string, error) {
	if value == nil {
		return make(map[string]string), nil
	}
	object, _, err := configurationObject(value)
	if err != nil {
		return nil, errors.New("headers 必须是 JSON 对象")
	}
	headers := make(map[string]string, len(object))
	for name, raw := range object {
		headerValue, ok := raw.(string)
		if !ok || !httpguts.ValidHeaderFieldName(name) || !httpguts.ValidHeaderFieldValue(headerValue) {
			return nil, errors.New("headers 包含无效名称或值")
		}
		switch strings.ToLower(name) {
		case "host", "content-length", "transfer-encoding", "connection", "upgrade", "trailer":
			return nil, errors.New("headers 包含禁止覆盖的传输字段")
		}
		headers[name] = headerValue
	}
	return headers, nil
}

func parseToolEndpoint(raw string, allowPrivate bool) (*url.URL, error) {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("endpoint 必须是有效的 http/https URL")
	}
	if parsed.User != nil || parsed.Fragment != "" {
		return nil, errors.New("endpoint 不允许包含用户信息或片段")
	}
	if port := parsed.Port(); port != "" {
		number, parseErr := strconv.Atoi(port)
		if parseErr != nil || number < 1 || number > 65535 {
			return nil, errors.New("endpoint 端口无效")
		}
	}
	if !allowPrivate {
		host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
		if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
			host == "metadata.google.internal" || host == "metadata.azure.internal" || host == "instance-data" {
			return nil, errors.New("endpoint 目标地址被私网安全策略拒绝")
		}
		if address, parseErr := netip.ParseAddr(host); parseErr == nil && forbiddenToolIP(address) {
			return nil, errors.New("endpoint 目标地址被私网安全策略拒绝")
		}
	}
	return parsed, nil
}

func newSecureHTTPClient(allowPrivate bool) *http.Client {
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           secureToolDialContext(allowPrivate),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   8,
		MaxConnsPerHost:       16,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: maxToolTimeout,
		ExpectContinueTimeout: time.Second,
	}
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func secureToolDialContext(allowPrivate bool) func(context.Context, string, string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		var addresses []netip.Addr
		if parsed, parseErr := netip.ParseAddr(host); parseErr == nil {
			addresses = []netip.Addr{parsed}
		} else {
			addresses, err = net.DefaultResolver.LookupNetIP(ctx, "ip", host)
			if err != nil {
				return nil, err
			}
		}
		if len(addresses) == 0 {
			return nil, errors.New("host resolved to no addresses")
		}
		var dialErrors []error
		for _, candidate := range addresses {
			if !allowPrivate && forbiddenToolIP(candidate) {
				return nil, errors.New("target address is forbidden by network policy")
			}
			connection, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(candidate.String(), port))
			if dialErr == nil {
				return connection, nil
			}
			dialErrors = append(dialErrors, dialErr)
		}
		return nil, errors.Join(dialErrors...)
	}
}

func forbiddenToolIP(address netip.Addr) bool {
	address = address.Unmap()
	if !address.IsValid() || !address.IsGlobalUnicast() || address.IsPrivate() ||
		address.IsLoopback() || address.IsLinkLocalUnicast() || address.IsUnspecified() {
		return true
	}
	if address.Is4() {
		bytes := address.As4()
		if bytes[0] == 100 && bytes[1] >= 64 && bytes[1] <= 127 {
			return true
		}
	}
	return false
}
