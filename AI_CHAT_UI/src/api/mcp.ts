import { request } from './request'

export interface MCPDispatchRequest {
  toolPluginId: string
  toolName: string
  /** 完整参数对象（JSON Schema values），优先使用 */
  args?: Record<string, any>
  /** 兼容旧单参数模式：如果 args 为空则用 { toolArgKey: content } */
  toolArgKey?: string
  content?: string
}

export interface MCPDispatchResponse {
  content: string
  toolName: string
  durationMs: number
  rawResult?: any
}

export interface MCPToolInfo {
  name: string
  description: string
  inputSchema: Record<string, any>
}

export interface MCPServerInfo {
  serverName: string
  endpoint: string
  tools: MCPToolInfo[]
  /** server 级别的错误（如连接 MCP server 失败） */
  error?: string
}

export interface MCPDiscoverResult {
  pluginName: string
  pluginId: string
  servers: MCPServerInfo[]
}

export interface MCPDiscoverRequest {
  toolPluginId: string
}

export function dispatchMCPTool(payload: MCPDispatchRequest): Promise<MCPDispatchResponse> {
  return request<MCPDispatchResponse>({
    url: '/tools/mcp-dispatch',
    method: 'POST',
    data: payload,
  })
}

export function discoverMCPTools(toolPluginId: string): Promise<MCPDiscoverResult> {
  return request<MCPDiscoverResult>({
    url: '/tools/mcp-discover',
    method: 'POST',
    data: { toolPluginId } satisfies MCPDiscoverRequest,
  })
}

/** 将 discover 结果拍平成一个带 serverName 的工具列表，方便 picker 直接消费 */
export interface MCPFlattenedTool {
  serverName: string
  /** 原始远程名（可能带前缀） */
  toolName: string
  /** 原始远程描述 */
  toolDescription: string
  /** 原始远程 inputSchema */
  toolInputSchema: Record<string, any>
  /** 显示用名字：自动去除 serverName 前缀后的远程名 */
  displayName: string
}

/** 去掉 serverName 前缀，拿到远程真正的 tool name */
function stripServerPrefix(serverName: string, rawName: string): string {
  if (!rawName) return ''
  const prefix1 = `${serverName}_`
  const prefix2 = `${serverName}-`
  const prefix3 = `${serverName}.`
  if (rawName.startsWith(prefix1)) return rawName.slice(prefix1.length)
  if (rawName.startsWith(prefix2)) return rawName.slice(prefix2.length)
  if (rawName.startsWith(prefix3)) return rawName.slice(prefix3.length)
  return rawName
}

export function flattenMCPTools(result: MCPDiscoverResult): MCPFlattenedTool[] {
  const list: MCPFlattenedTool[] = []
  for (const server of result.servers) {
    if (server.error) continue
    for (const tool of server.tools) {
      list.push({
        serverName: server.serverName,
        toolName: tool.name,
        toolDescription: tool.description,
        toolInputSchema: tool.inputSchema,
        displayName: stripServerPrefix(server.serverName, tool.name),
      })
    }
  }
  return list
}
