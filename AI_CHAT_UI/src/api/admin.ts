import type { Agent, ModelConfig, ToolPlugin, User } from '../types'
import { request } from './request'

export type ModelPayload = Omit<ModelConfig, 'id'>
export type AgentPayload = Omit<Agent, 'id' | 'modelName'>
export type ToolPayload = Omit<ToolPlugin, 'id'>

export interface AdminStats {
  userCount: number
  sessionCount: number
  messageCount: number
  modelCount: number
}

export interface AdminUserQuery {
  keyword?: string
  page: number
  pageSize: number
}

export interface AdminUserList {
  list: User[]
  total: number
}

export function getAdminStats(): Promise<AdminStats> {
  return request<AdminStats>({ url: '/admin/stats' })
}

export async function getModels(): Promise<ModelConfig[]> {
  const data = await request<{ list: ModelConfig[] }>({ url: '/admin/models' })
  return data.list || []
}

export function createModel(payload: ModelPayload): Promise<ModelConfig> {
  return request<ModelConfig>({ url: '/admin/models', method: 'POST', data: payload })
}

export function updateModel(
  id: string,
  payload: Partial<ModelPayload>,
): Promise<ModelConfig> {
  return request<ModelConfig>({
    url: `/admin/models/${id}`,
    method: 'PUT',
    data: payload,
  })
}

export function deleteModel(id: string): Promise<void> {
  return request<void>({ url: `/admin/models/${id}`, method: 'DELETE' })
}

export async function getAgents(): Promise<Agent[]> {
  const data = await request<{ list: Agent[] }>({ url: '/admin/agents' })
  return data.list || []
}

export function createAgent(payload: AgentPayload): Promise<Agent> {
  return request<Agent>({ url: '/admin/agents', method: 'POST', data: payload })
}

export function updateAgent(
  id: string,
  payload: Partial<AgentPayload>,
): Promise<Agent> {
  return request<Agent>({
    url: `/admin/agents/${id}`,
    method: 'PUT',
    data: payload,
  })
}

export function deleteAgent(id: string): Promise<void> {
  return request<void>({ url: `/admin/agents/${id}`, method: 'DELETE' })
}

interface ApiToolPlugin extends Omit<ToolPlugin, 'config'> {
  config: Record<string, unknown> | string
}

function normalizeTool(tool: ApiToolPlugin): ToolPlugin {
  return {
    ...tool,
    config: typeof tool.config === 'string' ? tool.config : JSON.stringify(tool.config),
  }
}

function serializeToolPayload(payload: Partial<ToolPayload>): Record<string, unknown> {
  return {
    ...payload,
    ...(payload.config !== undefined ? { config: JSON.parse(payload.config) } : {}),
  }
}

export async function getTools(): Promise<ToolPlugin[]> {
  const data = await request<{ list: ApiToolPlugin[] }>({ url: '/admin/tools' })
  return (data.list || []).map(normalizeTool)
}

export async function createTool(payload: ToolPayload): Promise<ToolPlugin> {
  const tool = await request<ApiToolPlugin>({
    url: '/admin/tools',
    method: 'POST',
    data: serializeToolPayload(payload),
  })
  return normalizeTool(tool)
}

export async function updateTool(
  id: string,
  payload: Partial<ToolPayload>,
): Promise<ToolPlugin> {
  const tool = await request<ApiToolPlugin>({
    url: `/admin/tools/${id}`,
    method: 'PUT',
    data: serializeToolPayload(payload),
  })
  return normalizeTool(tool)
}

export function deleteTool(id: string): Promise<void> {
  return request<void>({ url: `/admin/tools/${id}`, method: 'DELETE' })
}

export function getAdminUsers(params: AdminUserQuery): Promise<AdminUserList> {
  return request<AdminUserList>({ url: '/admin/users', data: params })
}

export interface AdminCreateUserPayload {
  nickname: string
  email?: string
  phone?: string
  password: string
  role?: User['role']
  status?: number
}

export function createAdminUser(payload: AdminCreateUserPayload): Promise<User> {
  return request<User>({
    url: '/admin/users',
    method: 'POST',
    data: payload,
  })
}

export function updateAdminUser(
  id: string,
  payload: { role?: User['role']; status?: number },
): Promise<User> {
  return request<User>({
    url: `/admin/users/${id}`,
    method: 'PATCH',
    data: payload,
  })
}

export function updateAdminUserPassword(id: string, password: string): Promise<void> {
  return request<void>({
    url: `/admin/users/${id}/password`,
    method: 'PUT',
    data: { password },
  })
}

export function deleteAdminUser(id: string): Promise<void> {
  return request<void>({
    url: `/admin/users/${id}`,
    method: 'DELETE',
  })
}
export type AdminRangeDays = 7 | 30

export interface AdminTokenSummary {
  promptTokens: number
  completionTokens: number
  totalTokens: number
  reportedRequests: number
  unreportedRequests: number
}

export interface AdminTokenTrendPoint {
  date: string
  promptTokens: number
  completionTokens: number
  totalTokens: number
}

export interface AdminActivityTrendPoint {
  date: string
  activeUsers: number
  requestCount: number
}

export interface AdminModuleStat {
  module: string
  label: string
  count: number
}

export interface AdminOverview {
  days: AdminRangeDays
  tokenSummary: AdminTokenSummary
  tokenTrend: AdminTokenTrendPoint[]
  activityTrend: AdminActivityTrendPoint[]
  moduleStats: AdminModuleStat[]
}

export interface AdminEvent {
  id: string
  kind: string
  userId: string | null
  userName: string | null
  module: string
  action: string
  route: string
  method: string
  statusCode: number
  durationMs: number
  model: string | null
  usageReported: boolean
  promptTokens: number
  completionTokens: number
  totalTokens: number
  createdAt: string
}

export interface AdminEventList {
  list: AdminEvent[]
  total: number
  page: number
  pageSize: number
}

export interface AdminEventParams {
  days: AdminRangeDays
  userId?: string
  module?: string
  page: number
  pageSize: number
}

export function getAdminOverview(days: AdminRangeDays): Promise<AdminOverview> {
  return request<AdminOverview>({ url: '/admin/overview', method: 'GET', data: { days } })
}

export function getAdminEvents(params: AdminEventParams): Promise<AdminEventList> {
  return request<AdminEventList>({
    url: '/admin/events',
    method: 'GET',
    data: {
      days: params.days,
      userId: params.userId || undefined,
      module: params.module || undefined,
      page: params.page,
      pageSize: params.pageSize,
    },
  })
}