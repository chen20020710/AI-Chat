import { BASE_URL, getToken } from '@/api/request'
import type { ExecutionStep, ExecutionSummary, OutputMode } from '@/types'

interface StreamEventMetadata {
  v?: 1
  runId?: string
  seq?: number
}

interface VersionedStreamEvent extends StreamEventMetadata {
  v: 1
  runId: string
  seq: number
}

export type DeltaStreamEvent = StreamEventMetadata & {
  type: 'delta'
  content?: string
}

export type DoneStreamEvent = StreamEventMetadata & {
  type: 'done'
  messageId?: string
  execution?: ExecutionSummary | null
}

export type ErrorStreamEvent = StreamEventMetadata & {
  type: 'error'
  message?: string
}

export type RunStartedStreamEvent = VersionedStreamEvent & {
  type: 'run.started'
  execution?: ExecutionSummary
  outputMode?: OutputMode
  complexity?: string
  decision?: string
  steps?: ExecutionStep[]
}

export type StepUpdatedStreamEvent = VersionedStreamEvent & {
  type: 'step.updated'
  step: ExecutionStep
}

export type DecisionSummaryStreamEvent = VersionedStreamEvent & {
  type: 'decision.summary'
  decision?: string
  summary?: string
}

export type ChatStreamEvent =
  | DeltaStreamEvent
  | DoneStreamEvent
  | ErrorStreamEvent
  | RunStartedStreamEvent
  | StepUpdatedStreamEvent
  | DecisionSummaryStreamEvent

export interface StreamChatOptions {
  url: string
  body: Record<string, unknown>
  onDelta: (content: string) => void
  onDone: (messageId?: string, execution?: ExecutionSummary | null) => void
  onError: (error: Error) => void
  onRunStarted?: (event: RunStartedStreamEvent) => void
  onStepUpdated?: (event: StepUpdatedStreamEvent) => void
  onDecisionSummary?: (event: DecisionSummaryStreamEvent) => void
  onOpen?: () => void
}

export interface StreamHandle {
  abort: () => void
}

type SSECallbacks = Pick<
  StreamChatOptions,
  'onDelta' | 'onDone' | 'onError' | 'onRunStarted' | 'onStepUpdated' | 'onDecisionSummary'
>

export interface SSEParser {
  push: (chunk: string) => void
  flush: () => void
}

export function parseSSE(raw: string): ChatStreamEvent {
  if (raw === '[DONE]') return { type: 'done' }
  const event = JSON.parse(raw) as ChatStreamEvent
  if (!event || typeof event !== 'object' || typeof event.type !== 'string') {
    throw new Error('Invalid SSE event')
  }
  return event
}

/** Incremental SSE parser. It buffers partial lines and joins multiline data fields. */
export function createSSEParser(callbacks: SSECallbacks): SSEParser {
  let buffer = ''
  let dataLines: string[] = []

  const dispatch = () => {
    if (dataLines.length === 0) return
    const raw = dataLines.join('\n')
    dataLines = []
    if (!raw) return

    try {
      const event = parseSSE(raw)
      switch (event.type) {
        case 'delta':
          if (typeof event.content === 'string') callbacks.onDelta(event.content)
          break
        case 'done':
          callbacks.onDone(event.messageId, event.execution)
          break
        case 'error':
          callbacks.onError(new Error(event.message || '生成失败，请重试'))
          break
        case 'run.started':
          callbacks.onRunStarted?.(event)
          break
        case 'step.updated':
          callbacks.onStepUpdated?.(event)
          break
        case 'decision.summary':
          callbacks.onDecisionSummary?.(event)
          break
      }
    } catch {
      callbacks.onError(new Error('无法解析服务端流式数据'))
    }
  }

  const consumeLine = (sourceLine: string) => {
    const line = sourceLine.endsWith('\r') ? sourceLine.slice(0, -1) : sourceLine
    if (line === '') {
      dispatch()
      return
    }
    if (line.startsWith(':')) return

    const colonIndex = line.indexOf(':')
    const field = colonIndex === -1 ? line : line.slice(0, colonIndex)
    let value = colonIndex === -1 ? '' : line.slice(colonIndex + 1)
    if (value.startsWith(' ')) value = value.slice(1)
    if (field === 'data') dataLines.push(value)
  }

  return {
    push(chunk: string) {
      buffer += chunk
      let newlineIndex = buffer.indexOf('\n')
      while (newlineIndex !== -1) {
        consumeLine(buffer.slice(0, newlineIndex))
        buffer = buffer.slice(newlineIndex + 1)
        newlineIndex = buffer.indexOf('\n')
      }
    },
    flush() {
      if (buffer) {
        consumeLine(buffer)
        buffer = ''
      }
      dispatch()
    },
  }
}

function createHeaders(): Record<string, string> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    Accept: 'text/event-stream',
  }
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`
  return headers
}

function toError(error: unknown, fallback = '网络连接失败，请重试') {
  if (error instanceof Error) return error
  if (typeof error === 'string') return new Error(error)
  if (error && typeof error === 'object' && 'errMsg' in error) {
    return new Error(String((error as { errMsg: unknown }).errMsg))
  }
  return new Error(fallback)
}

export function streamChat(options: StreamChatOptions): StreamHandle {
  const { url, body, onDelta, onDone, onError, onOpen } = options
  let abortNative: (() => void) | undefined
  let terminal = false
  let aborted = false
  const handleDone = (messageId?: string, execution?: ExecutionSummary | null) => {
    if (terminal) return
    terminal = true
    onDone(messageId, execution)
  }
  const handleError = (error: Error) => {
    if (terminal || aborted) return
    terminal = true
    onError(error)
  }
  const parser = createSSEParser({
    onDelta,
    onDone: handleDone,
    onError: handleError,
    onRunStarted: options.onRunStarted,
    onStepUpdated: options.onStepUpdated,
    onDecisionSummary: options.onDecisionSummary,
  })
  const flushStream = () => {
    parser.flush()
    if (!terminal && !aborted) handleError(new Error('连接在响应完成前中断'))
  }

  // #ifdef H5
  const controller = new AbortController()
  abortNative = () => controller.abort()

  void (async () => {
    try {
      const response = await fetch(url, {
        method: 'POST',
        headers: createHeaders(),
        body: JSON.stringify(body),
        signal: controller.signal,
      })
      if (!response.ok) throw new Error(`请求失败（${response.status}）`)
      if (!response.body) throw new Error('当前浏览器不支持流式响应')

      onOpen?.()
      const reader = response.body.getReader()
      const decoder = new TextDecoder('utf-8')
      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        parser.push(decoder.decode(value, { stream: true }))
      }
      parser.push(decoder.decode())
      flushStream()
    } catch (error) {
      if (!controller.signal.aborted) handleError(toError(error))
    }
  })()
  // #endif

  // #ifdef MP-WEIXIN
  let receivedChunk = false
  let opened = false
  const decoder = new TextDecoder('utf-8')
  const openOnce = () => {
    if (opened) return
    opened = true
    onOpen?.()
  }
  const requestTask = uni.request({
    url,
    method: 'POST',
    data: body,
    header: createHeaders(),
    responseType: 'arraybuffer',
    enableChunked: true,
    success: (response) => {
      if (response.statusCode < 200 || response.statusCode >= 300) {
        handleError(new Error(`请求失败（${response.statusCode}）`))
        return
      }
      openOnce()
      if (!receivedChunk) {
        if (typeof response.data === 'string') parser.push(response.data)
        else if (response.data instanceof ArrayBuffer) parser.push(decoder.decode(response.data))
      }
      parser.push(decoder.decode())
      flushStream()
    },
    fail: (error) => handleError(toError(error)),
  })
  const chunkRequestTask = requestTask as unknown as {
    onChunkedReceived(callback: (response: { chunk: ArrayBuffer }) => void): void
  }
  chunkRequestTask.onChunkedReceived((response) => {
    receivedChunk = true
    openOnce()
    parser.push(decoder.decode(response.chunk, { stream: true }))
  })
  abortNative = () => requestTask.abort()
  // #endif

  // #ifndef H5 || MP-WEIXIN
  const fallbackTask = uni.request({
    url,
    method: 'POST',
    data: body,
    header: createHeaders(),
    success: (response) => {
      if (response.statusCode < 200 || response.statusCode >= 300) {
        handleError(new Error(`请求失败（${response.statusCode}）`))
        return
      }
      onOpen?.()
      if (typeof response.data === 'string') {
        parser.push(response.data)
        flushStream()
        return
      }
      const result = response.data as { content?: string; messageId?: string; data?: { content?: string } }
      const content = result.content || result.data?.content
      if (content) {
        onDelta(content)
        handleDone(result.messageId)
      } else {
        handleError(new Error('当前平台不支持流式响应'))
      }
    },
    fail: (error) => handleError(toError(error)),
  })
  abortNative = () => fallbackTask.abort()
  // #endif

  return {
    abort() {
      aborted = true
      abortNative?.()
    },
  }
}

export function createChatStreamUrl() {
  return `${BASE_URL}/api/v1/chat/completions`
}
