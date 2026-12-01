import type { Session } from '@/types'

const DAY = 24 * 60 * 60 * 1000

export type SessionTimeGroupKey = 'today' | 'yesterday' | 'week' | 'month' | 'earlier'

export interface SessionTimeGroup {
  key: SessionTimeGroupKey
  label: string
  sessions: Session[]
}

function startOfDay(date: Date) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
}

function toTimestamp(value: string) {
  const timestamp = new Date(value).getTime()
  return Number.isNaN(timestamp) ? 0 : timestamp
}

export function groupSessionsByTime(sessions: Session[], now = new Date()): SessionTimeGroup[] {
  const today = startOfDay(now)
  const yesterday = today - DAY
  const sevenDaysAgo = today - 6 * DAY
  const thirtyDaysAgo = today - 29 * DAY

  const groups: SessionTimeGroup[] = [
    { key: 'today', label: '今天', sessions: [] },
    { key: 'yesterday', label: '昨天', sessions: [] },
    { key: 'week', label: '7天内', sessions: [] },
    { key: 'month', label: '30天内', sessions: [] },
    { key: 'earlier', label: '更早', sessions: [] },
  ]

  const sorted = [...sessions].sort((a, b) => toTimestamp(b.updatedAt) - toTimestamp(a.updatedAt))
  sorted.forEach((session) => {
    const timestamp = toTimestamp(session.updatedAt)
    let index = 4
    if (timestamp >= today) index = 0
    else if (timestamp >= yesterday) index = 1
    else if (timestamp >= sevenDaysAgo) index = 2
    else if (timestamp >= thirtyDaysAgo) index = 3
    groups[index].sessions.push(session)
  })

  return groups.filter((group) => group.sessions.length > 0)
}

function pad(value: number) {
  return String(value).padStart(2, '0')
}

export function formatRelativeTime(value: string, now = new Date()) {
  const date = new Date(value)
  const timestamp = date.getTime()
  if (Number.isNaN(timestamp)) return ''

  const diff = Math.max(0, now.getTime() - timestamp)
  if (diff < 60 * 1000) return '刚刚'
  if (diff < 60 * 60 * 1000) return `${Math.floor(diff / 60000)}分钟前`
  if (startOfDay(date) === startOfDay(now)) return `${pad(date.getHours())}:${pad(date.getMinutes())}`
  if (startOfDay(date) === startOfDay(now) - DAY) return `昨天 ${pad(date.getHours())}:${pad(date.getMinutes())}`
  if (date.getFullYear() === now.getFullYear()) return `${date.getMonth() + 1}月${date.getDate()}日`
  return `${date.getFullYear()}/${date.getMonth() + 1}/${date.getDate()}`
}

export function formatMessageTime(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`
}
