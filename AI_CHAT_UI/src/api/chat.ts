import { createChatStreamUrl, streamChat } from '@/utils/sse'
import type { StreamChatOptions } from '@/utils/sse'
import type { ChatRequest } from '@/types'

export type ChatStreamHandlers = Omit<StreamChatOptions, 'url' | 'body'>

export function streamChatCompletion(payload: ChatRequest, handlers: ChatStreamHandlers) {
  return streamChat({
    ...handlers,
    url: createChatStreamUrl(),
    body: { ...payload },
  })
}
