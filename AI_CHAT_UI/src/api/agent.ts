import { request } from './request'
import type { Agent, ListResult } from '@/types'

export function getAgents() {
  return request<ListResult<Agent>>({ url: '/api/v1/agents', method: 'GET' })
}
