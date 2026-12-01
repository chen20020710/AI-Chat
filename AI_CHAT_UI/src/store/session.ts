import { defineStore } from 'pinia'
import * as sessionApi from '@/api/session'
import type { Session } from '@/types'
import { groupSessionsByTime } from '@/utils/format'
import { showToast } from '@/utils/platform'

interface SessionState {
  list: Session[]
  currentId: string
  loading: boolean
  keyword: string
}

export const useSessionStore = defineStore('session', {
  state: (): SessionState => ({
    list: [],
    currentId: '',
    loading: false,
    keyword: '',
  }),

  getters: {
    currentSession: (state) => state.list.find((item) => item.id === state.currentId),
    filteredList: (state) => {
      const keyword = state.keyword.trim().toLowerCase()
      if (!keyword) return state.list
      return state.list.filter((item) =>
        `${item.title} ${item.agentName || ''}`.toLowerCase().includes(keyword),
      )
    },
    groupedList(): ReturnType<typeof groupSessionsByTime> {
      return groupSessionsByTime(this.filteredList)
    },
  },

  actions: {
    async fetchSessions() {
      this.loading = true
      try {
        const result = await sessionApi.getSessions({ page: 1, pageSize: 100 })
        this.list = result.list || []
        if (this.currentId && !this.list.some((item) => item.id === this.currentId)) {
          this.currentId = ''
        }
        return this.list
      } catch (error) {
        showToast(error instanceof Error ? error.message : '会话列表加载失败')
        return []
      } finally {
        this.loading = false
      }
    },

    async createSession(agentId: string, title?: string) {
      try {
        const session = await sessionApi.createSession({ agentId, title })
        this.list = [session, ...this.list.filter((item) => item.id !== session.id)]
        this.currentId = session.id
        return session
      } catch (error) {
        showToast(error instanceof Error ? error.message : '创建会话失败')
        throw error
      }
    },

    async renameSession(id: string, title: string) {
      const nextTitle = title.trim()
      if (!nextTitle) throw new Error('会话名称不能为空')
      try {
        const updated = await sessionApi.renameSession(id, nextTitle)
        this.list = this.list.map((item) =>
          item.id === id ? { ...item, ...updated, title: nextTitle } : item,
        )
        showToast('重命名成功', 'success')
      } catch (error) {
        showToast(error instanceof Error ? error.message : '重命名失败')
        throw error
      }
    },

    async removeSession(id: string) {
      try {
        await sessionApi.deleteSession(id)
        this.list = this.list.filter((item) => item.id !== id)
        if (this.currentId === id) this.currentId = ''
        showToast('会话已删除', 'success')
      } catch (error) {
        showToast(error instanceof Error ? error.message : '删除失败')
        throw error
      }
    },

    selectSession(id: string) {
      this.currentId = id
    },

    setKeyword(keyword: string) {
      this.keyword = keyword
    },
  },
})
