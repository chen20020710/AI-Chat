package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"ai-chat-server/internal/model"
)

type functionHandler func(context.Context, map[string]any) (any, error)

var functionHandlers = map[string]functionHandler{
	"current_time": currentTimeHandler,
}

func buildFunctionTool(plugin model.ToolPlugin) pendingTools {
	tool, err := parseFunctionTool(plugin)
	if err != nil {
		return pendingTools{unavailable: []UnavailableTool{{
			Name: sanitizeToolName(plugin.Name), Reason: err.Error(),
		}}}
	}
	return pendingTools{tools: []pendingTool{tool}}
}

func parseFunctionTool(plugin model.ToolPlugin) (pendingTool, error) {
	if plugin.Config == nil {
		return pendingTool{}, errors.New("Function 配置不能为空")
	}
	handlerName, ok := plugin.Config["handler"].(string)
	handlerName = strings.TrimSpace(handlerName)
	if !ok || handlerName == "" {
		return pendingTool{}, errors.New("Function 配置缺少 handler")
	}
	handler, allowed := functionHandlers[handlerName]
	if !allowed {
		return pendingTool{}, errors.New("Function handler 不在服务端白名单")
	}
	schemaValue, exists := plugin.Config["parametersSchema"]
	if !exists {
		return pendingTool{}, errors.New("Function 配置缺少 parametersSchema")
	}
	parameters, schema, err := compileParametersSchema(schemaValue)
	if err != nil {
		return pendingTool{}, err
	}
	return pendingTool{
		name:        plugin.Name,
		key:         "function:" + plugin.ID,
		description: plugin.Description,
		parameters:  parameters,
		schema:      schema,
		timeout:     defaultToolTimeout,
		execute: func(ctx context.Context, arguments map[string]any, _ json.RawMessage) (string, error) {
			result, executeErr := handler(ctx, arguments)
			if executeErr != nil {
				return "", executeErr
			}
			encoded, marshalErr := json.Marshal(result)
			if marshalErr != nil {
				return "", errors.New("Function 结果序列化失败")
			}
			return string(encoded), nil
		},
	}, nil
}

func currentTimeHandler(_ context.Context, arguments map[string]any) (any, error) {
	timezone := "UTC"
	if value, exists := arguments["timezone"]; exists {
		configured, ok := value.(string)
		if !ok || strings.TrimSpace(configured) == "" {
			return nil, errors.New("timezone 必须是非空 IANA 时区名称")
		}
		timezone = strings.TrimSpace(configured)
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, errors.New("timezone 不是有效的 IANA 时区")
	}
	return struct {
		Time     string `json:"time"`
		Timezone string `json:"timezone"`
	}{
		Time:     time.Now().In(location).Format(time.RFC3339),
		Timezone: timezone,
	}, nil
}
