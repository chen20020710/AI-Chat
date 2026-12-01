import { defineStore } from 'pinia'
import { getAgents } from '@/api/agent'
import type { Agent, Session } from '@/types'
import { showToast } from '@/utils/platform'
import { useSessionStore } from './session'

interface AgentState {
  list: Agent[]
  currentAgentId: string
  lastSessionByAgent: Record<string, string>
  loading: boolean
}

export const useAgentStore = defineStore('agent', {
  state: (): AgentState => ({
    list: [],
    currentAgentId: '',
    lastSessionByAgent: {},
    loading: false,
  }),

  getters: {
    currentAgent: (state) => state.list.find((item) => item.id === state.currentAgentId),
  },

  actions: {
    async fetchAgents() {
      this.loading = true
      try {
        const result = await getAgents()
        this.list = result.list || []
        if (!this.list.some((item) => item.id === this.currentAgentId)) {
          this.currentAgentId = this.list[0]?.id || ''
        }
        return this.list
      } catch (error) {
        showToast(error instanceof Error ? error.message : '智能体加载失败')
        return []
      } finally {
        this.loading = false
      }
    },

    syncLastSessions(sessions: Session[]) {
      const sorted = [...sessions].sort(
        (a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime(),
      )
      sorted.forEach((session) => {
        if (!this.lastSessionByAgent[session.agentId]) {
          this.lastSessionByAgent[session.agentId] = session.id
        }
      })
    },

    switchAgent(id: string) {
      if (!this.list.some((item) => item.id === id)) return ''
      this.currentAgentId = id
      const sessionStore = useSessionStore()
      const rememberedId = this.lastSessionByAgent[id]
      const remembered = sessionStore.list.find(
        (item) => item.id === rememberedId && item.agentId === id,
      )
      const latest = sessionStore.list
        .filter((item) => item.agentId === id)
        .sort((a, b) => new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime())[0]
      const sessionId = remembered?.id || latest?.id || ''
      this.lastSessionByAgent[id] = sessionId
      sessionStore.selectSession(sessionId)
      return sessionId
    },

    rememberSession(agentId: string, sessionId: string) {
      this.lastSessionByAgent[agentId] = sessionId
    },
  },
})
