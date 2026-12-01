export interface User {
  id: string
  nickname: string
  avatar: string
  phone: string
  email?: string | null
  role: 'admin' | 'user'
  status: number
  createdAt: string
}


export interface AdminChartSeries {
  name: string
  color: string
  data: number[]
}
export interface Session {
  id: string
  title: string
  agentId: string
  agentName?: string
  createdAt: string
  updatedAt: string
}

export type OutputMode = 'concise' | 'balanced' | 'detailed'

export type ExecutionStepStatus = 'pending' | 'running' | 'completed' | 'failed' | 'cancelled'

export interface ExecutionStep {
  id: string
  title: string
  detail: string
  status: ExecutionStepStatus
  durationMs?: number | null
}

export interface WebSource {
  title: string
  url: string
  snippet: string
}

export interface ExecutionSummary {
  version: number
  runId: string
  outputMode: OutputMode
  complexity: string
  decision: string
  steps: ExecutionStep[]
  thoughtSummary?: string
  sources?: WebSource[]
  suggestedQuestions?: string[]
}

export interface Message {
  id: string
  sessionId: string
  role: 'user' | 'assistant' | 'system'
  content: string
  status: 'done' | 'streaming' | 'error'
  createdAt: string
  error?: string
  execution?: ExecutionSummary | null
}

export interface AgentConfig {
  webhookUrl?: string
  toolPlugin?: string
  toolName?: string
  toolArgKey?: string
}

export interface Agent {
  id: string
  name: string
  description: string
  avatar: string
  modelId: string
  modelName?: string
  systemPrompt: string
  tools: string[]
  type: 'builtin' | 'thirdparty' | 'mcp'
  enabled: boolean
  config?: AgentConfig
}

export interface ModelConfig {
  id: string
  name: string
  provider: string
  baseUrl: string
  apiKey: string
  model: string
  temperature: number
  maxTokens: number
  enabled: boolean
}

export interface ToolPlugin {
  id: string
  name: string
  description: string
  type: 'function' | 'mcp' | 'http'
  config: string
  enabled: boolean
}

export interface ListResult<T> {
  list: T[]
  total?: number
}

export interface SessionQuery {
  keyword?: string
  agentId?: string
  page?: number
  pageSize?: number
}

export interface ChatRequest {
  sessionId: string
  agentId: string
  content: string
  regenerate?: boolean
  outputMode?: OutputMode
}

export type ChatCompletionPayload = ChatRequest
