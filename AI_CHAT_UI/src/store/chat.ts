import { defineStore } from 'pinia'
import { streamChatCompletion } from '@/api/chat'
import { getSessionMessages } from '@/api/session'
import type { ChatRequest, ExecutionSummary, Message, OutputMode } from '@/types'
import { showToast } from '@/utils/platform'
import { useAgentStore } from './agent'
import { useSessionStore } from './session'

interface ChatState {
  messagesBySession: Record<string, Message[]>
  streaming: boolean
  currentStreamAbort: (() => void) | null
  activeSessionId: string
  activeStreamId: string
  loadingSessionId: string
}

function localId(prefix: string) {
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
}

export const useChatStore = defineStore('chat', {
  state: (): ChatState => ({
    messagesBySession: {},
    streaming: false,
    currentStreamAbort: null,
    activeSessionId: '',
    activeStreamId: '',
    loadingSessionId: '',
  }),

  getters: {
    messages: (state) => (sessionId: string) => state.messagesBySession[sessionId] || [],
  },

  actions: {
    async fetchMessages(sessionId: string, force = false) {
      if (!sessionId) return []
      if (!force && this.messagesBySession[sessionId]) return this.messagesBySession[sessionId]
      this.loadingSessionId = sessionId
      try {
        const result = await getSessionMessages(sessionId)
        this.messagesBySession[sessionId] = result.list || []
        return this.messagesBySession[sessionId]
      } catch (error) {
        showToast(error instanceof Error ? error.message : '消息加载失败')
        return []
      } finally {
        if (this.loadingSessionId === sessionId) this.loadingSessionId = ''
      }
    },

    async sendMessage(rawContent: string, agentId: string, outputMode: OutputMode = 'balanced') {
      const content = rawContent.trim()
      if (!content || this.streaming || !agentId) return

      const sessionStore = useSessionStore()
      const agentStore = useAgentStore()
      let sessionId = sessionStore.currentId
      const selected = sessionStore.list.find((item) => item.id === sessionId)
      if (selected && selected.agentId !== agentId) sessionId = ''

      try {
        if (!sessionId) {
          const session = await sessionStore.createSession(agentId, content.slice(0, 30))
          sessionId = session.id
        }
      } catch {
        return
      }

      agentStore.rememberSession(agentId, sessionId)
      const now = new Date().toISOString()
      const userMessage: Message = {
        id: localId('user'),
        sessionId,
        role: 'user',
        content,
        status: 'done',
        createdAt: now,
      }
      this.messagesBySession[sessionId] = [
        ...(this.messagesBySession[sessionId] || []),
        userMessage,
      ]
      this.startAssistantStream({ sessionId, agentId, content, outputMode })
    },

    startAssistantStream(payload: ChatRequest) {
      const { sessionId } = payload
      const sessionStore = useSessionStore()
      const assistantId = localId('assistant')
      const streamId = localId('stream')
      const assistantMessage: Message = {
        id: assistantId,
        sessionId,
        role: 'assistant',
        content: '',
        status: 'streaming',
        createdAt: new Date().toISOString(),
      }
      this.messagesBySession[sessionId] = [
        ...(this.messagesBySession[sessionId] || []),
        assistantMessage,
      ]
      this.streaming = true
      this.activeSessionId = sessionId
      this.activeStreamId = streamId

      const updateAssistant = (updater: (message: Message) => void) => {
        if (this.activeStreamId !== streamId) return
        const messages = this.messagesBySession[sessionId] || []
        const index = messages.findIndex((item) => item.id === assistantId)
        if (index === -1) return
        updater(messages[index])
      }
      const finish = () => {
        if (this.activeStreamId !== streamId) return false
        this.streaming = false
        this.currentStreamAbort = null
        this.activeSessionId = ''
        this.activeStreamId = ''
        return true
      }
      const createExecution = (runId: string, version = 1): ExecutionSummary => ({
        version,
        runId,
        outputMode: payload.outputMode || 'balanced',
        complexity: '',
        decision: '',
        steps: [],
      })

      try {
        const stream = streamChatCompletion(payload, {
          onDelta: (content) => {
            updateAssistant((message) => {
              message.content += content
              message.status = 'streaming'
            })
          },
          onRunStarted: (event) => {
            updateAssistant((message) => {
              if (event.execution) {
                message.execution = {
                  ...event.execution,
                  steps: [...event.execution.steps],
                }
                return
              }
              message.execution = {
                ...createExecution(event.runId, event.v),
                outputMode: event.outputMode || payload.outputMode || 'balanced',
                complexity: event.complexity || '',
                decision: event.decision || '',
                steps: event.steps ? [...event.steps] : [],
              }
            })
          },
          onStepUpdated: (event) => {
            updateAssistant((message) => {
              if (!message.execution) message.execution = createExecution(event.runId, event.v)
              const steps = [...message.execution.steps]
              const index = steps.findIndex((step) => step.id === event.step.id)
              if (index === -1) steps.push(event.step)
              else steps[index] = { ...steps[index], ...event.step }
              message.execution.steps = steps
            })
          },
          onDecisionSummary: (event) => {
            updateAssistant((message) => {
              if (!message.execution) message.execution = createExecution(event.runId, event.v)
              const decision = event.decision ?? event.summary
              if (decision !== undefined) message.execution.decision = decision
            })
          },
          onDone: (messageId, execution) => {
            updateAssistant((message) => {
              if (messageId) message.id = messageId
              if (execution !== undefined) message.execution = execution
              message.status = 'done'
              message.error = undefined
            })
            if (finish()) void sessionStore.fetchSessions()
          },
          onError: (error) => {
            updateAssistant((message) => {
              message.status = 'error'
              message.error = error.message
            })
            if (finish()) showToast(error.message || '生成失败，请重试')
          },
        })
        this.currentStreamAbort = stream.abort
      } catch (error) {
        const streamError = error instanceof Error ? error : new Error('无法发起对话')
        updateAssistant((message) => {
          message.status = 'error'
          message.error = streamError.message
        })
        finish()
        showToast(streamError.message)
      }
    },

    clearSession(sessionId: string) {
      if (!sessionId) return
      delete this.messagesBySession[sessionId]
      if (this.loadingSessionId === sessionId) this.loadingSessionId = ''
    },

    regenerate(sessionId: string, assistantId?: string, outputMode: OutputMode = 'balanced') {
      if (this.streaming || !sessionId) return
      const messages = this.messagesBySession[sessionId] || []
      const targetIndex = assistantId
        ? messages.findIndex((item) => item.id === assistantId)
        : messages.length - 1
      const target = messages[targetIndex]
      if (!target || target.role !== 'assistant' || targetIndex !== messages.length - 1) return

      const userMessage = messages
        .slice(0, targetIndex)
        .reverse()
        .find((item) => item.role === 'user')
      const sessionStore = useSessionStore()
      const session = sessionStore.list.find((item) => item.id === sessionId)
      if (!userMessage || !session) {
        showToast('无法重新生成该消息')
        return
      }

      this.messagesBySession[sessionId] = messages.slice(0, targetIndex)
      this.startAssistantStream({
        sessionId,
        agentId: session.agentId,
        content: userMessage.content,
        regenerate: true,
        outputMode,
      })
    },

    stop() {
      if (!this.streaming) return
      const sessionId = this.activeSessionId
      this.currentStreamAbort?.()
      const messages = this.messagesBySession[sessionId] || []
      messages.forEach((message) => {
        if (message.status === 'streaming') {
          message.status = 'done'
          if (!message.content) message.content = '已停止生成。'
        }
      })
      this.currentStreamAbort = null
      this.streaming = false
      this.activeSessionId = ''
      this.activeStreamId = ''
      if (sessionId) void useSessionStore().fetchSessions()
    },
  },
})
