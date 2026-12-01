import { request } from './request'
import type { ListResult, Message, Session, SessionQuery } from '@/types'

const PREFIX = '/api/v1/sessions'

export function getSessions(query: SessionQuery = {}) {
  const params = Object.entries(query)
    .filter(([, value]) => value !== undefined && value !== '')
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`)
    .join('&')
  return request<ListResult<Session>>({
    url: `${PREFIX}${params ? `?${params}` : ''}`,
    method: 'GET',
  })
}

export function createSession(data: { agentId: string; title?: string }) {
  return request<Session>({ url: PREFIX, method: 'POST', data })
}

export function renameSession(id: string, title: string) {
  return request<Session>({ url: `${PREFIX}/${id}`, method: 'PATCH', data: { title } })
}

export function deleteSession(id: string) {
  return request<void>({ url: `${PREFIX}/${id}`, method: 'DELETE' })
}

export function getSessionMessages(id: string) {
  return request<ListResult<Message>>({ url: `${PREFIX}/${id}/messages`, method: 'GET' })
}
