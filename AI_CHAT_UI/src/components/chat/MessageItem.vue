<script setup lang="ts">
import { computed } from 'vue'
import type { Message, WebSource } from '@/types'
import AppIcon from '@/components/common/AppIcon.vue'
import { copyText } from '@/utils/platform'
import MarkdownRenderer from './MarkdownRenderer.vue'
import ThoughtSummary from './ThoughtSummary.vue'

const props = withDefaults(defineProps<{
  message: Message
  isLastAssistant?: boolean
  showSuggestedQuestions?: boolean
  streaming?: boolean
}>(), {
  isLastAssistant: false,
  showSuggestedQuestions: false,
  streaming: false,
})

const emit = defineEmits<{
  regenerate: [message: Message]
  showSources: [sources: WebSource[]]
  suggestedQuestion: [question: string]
}>()

const sources = computed(() => {
  if (!props.message.content.trim()) return []
  return (props.message.execution?.sources || []).filter((source) => source.url.trim())
})
const sourceDomains = computed(() => sources.value.slice(0, 2).map((source) => {
  return source.url.match(/^https?:\/\/(?:[^@/]+@)?([^/?#]+)/i)?.[1] || '网页来源'
}))
const suggestedQuestions = computed(() => {
  if (
    !props.showSuggestedQuestions ||
    props.streaming ||
    props.message.status !== 'done' ||
    !props.message.content.trim()
  ) return []
  const questions = (props.message.execution?.suggestedQuestions || [])
    .map((question) => question.trim())
    .filter(Boolean)
    .slice(0, 3)
  return questions.length === 3 ? questions : []
})
</script>

<template>
  <view class="message-item" :class="`message-${message.role}`">
    <template v-if="message.role === 'user'">
      <view class="user-row">
        <view class="user-bubble">{{ message.content }}</view>
      </view>
    </template>

    <template v-else-if="message.role === 'assistant'">
      <view class="assistant-row">
        <view class="assistant-avatar"><AppIcon name="bot" :size="17" /></view>
        <view class="assistant-content">
          <ThoughtSummary
            :execution="message.execution"
            :streaming="message.status === 'streaming'"
          />
          <MarkdownRenderer
            v-if="message.content || message.status === 'streaming'"
            :content="message.content"
            :streaming="message.status === 'streaming'"
          />
          <button
            v-if="sources.length"
            class="source-button"
            :aria-label="`查看 ${sources.length} 个网页来源`"
            @click="emit('showSources', sources)"
          >
            <AppIcon name="globe" :size="15" />
            <text class="source-count">{{ sources.length }} 个来源</text>
            <text v-if="sourceDomains.length" class="source-domain-preview">
              {{ sourceDomains.join('、') }}
            </text>
            <AppIcon name="chevron-right" :size="13" />
          </button>
          <view v-if="message.status === 'error'" class="error-banner" role="alert">
            <AppIcon class="error-icon" name="alert" :size="17" />
            <text class="error-text">{{ message.error || '生成失败，请稍后重试' }}</text>
            <button class="retry-button" @click="emit('regenerate', message)">
              <AppIcon name="refresh" :size="14" /><text>重试</text>
            </button>
          </view>
          <view v-if="message.status !== 'streaming'" class="message-actions">
            <button v-if="message.content" class="message-action" aria-label="复制回答" @click="copyText(message.content)">
              <AppIcon name="copy" :size="15" /><text>复制</text>
            </button>
            <button
              v-if="isLastAssistant && message.status !== 'error'"
              class="message-action"
              aria-label="重新生成回答"
              @click="emit('regenerate', message)"
            >
              <AppIcon name="refresh" :size="15" /><text>重新生成</text>
            </button>
          </view>
          <view v-if="suggestedQuestions.length" class="suggested-questions">
            <text class="suggested-heading">你还可以继续问</text>
            <button
              v-for="question in suggestedQuestions"
              :key="question"
              class="suggested-question"
              :disabled="streaming"
              @click="emit('suggestedQuestion', question)"
            >
              <text>{{ question }}</text>
              <AppIcon name="chevron-right" :size="14" />
            </button>
          </view>
        </view>
      </view>
    </template>

    <view v-else class="system-message">{{ message.content }}</view>
  </view>
</template>

<style scoped lang="scss">
.message-item { width: 100%; margin-bottom: 30px; }
.user-row { display: flex; justify-content: flex-end; padding-left: 64px; }
.user-bubble {
  box-sizing: border-box;
  max-width: 720px;
  padding: 11px 16px;
  border: 1px solid var(--color-primary-border);
  border-radius: var(--radius-lg) var(--radius-lg) var(--radius-sm) var(--radius-lg);
  color: var(--color-text);
  font-size: 15px;
  line-height: 1.7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  word-break: break-word;
  background: var(--color-user-bubble);
}
.assistant-row { display: flex; align-items: flex-start; }
.assistant-avatar {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  margin: 1px 12px 0 0;
  border: 1px solid var(--color-primary-border);
  border-radius: var(--radius-md);
  color: var(--color-primary);
  background: var(--color-primary-light);
}
.assistant-content { flex: 1; min-width: 0; padding-top: 2px; }
.message-actions { display: flex; gap: 3px; min-height: 32px; margin-top: 8px; opacity: 1; transition: opacity var(--duration-fast) var(--ease-standard); }
.message-action {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-width: 32px;
  min-height: 32px;
  margin: 0;
  padding: 0 7px;
  border: 0;
  border-radius: var(--radius-sm);
  color: var(--color-text-tertiary);
  font-size: 11px;
  line-height: 1;
  background: transparent;
  &::after { border: 0; }
  &:active { color: var(--color-primary); background: var(--color-primary-light); }
}
.source-button {
  box-sizing: border-box;
  display: flex;
  align-items: center;
  gap: 6px;
  width: fit-content;
  max-width: 100%;
  min-height: 38px;
  margin: 12px 0 0;
  padding: 7px 10px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-primary);
  font-size: 11px;
  line-height: 1.5;
  text-align: left;
  background: var(--color-surface);
  &::after { border: 0; }
  &:active { background: var(--color-primary-light); }
}
.source-count { flex: none; color: var(--color-text); font-weight: 550; }
.source-domain-preview { min-width: 0; color: var(--color-text-tertiary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.suggested-questions { display: flex; width: 100%; max-width: 760px; flex-direction: column; gap: 8px; margin-top: 14px; }
.suggested-heading { margin-bottom: 1px; color: var(--color-text-tertiary); font-size: 11px; line-height: 1.5; }
.suggested-question {
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  min-height: 40px;
  margin: 0;
  padding: 9px 12px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 1.6;
  text-align: left;
  background: var(--color-surface);
  &::after { border: 0; }
  &:active { color: var(--color-primary); border-color: var(--color-primary-border); background: var(--color-primary-light); }
  &[disabled] { opacity: 0.45; }
}
.suggested-question text { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.suggested-question .app-icon { flex: none; color: var(--color-text-tertiary); }
.error-banner {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-top: 10px;
  padding: 11px 12px;
  border: 1px solid rgba(220, 68, 76, 0.2);
  border-radius: var(--radius-md);
  color: var(--color-danger);
  font-size: 12px;
  line-height: 1.5;
  background: rgba(220, 68, 76, 0.045);
}
.error-icon { flex: none; }
.error-text { flex: 1; min-width: 0; }
.retry-button {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 32px;
  margin: 0;
  padding: 0 9px;
  border: 1px solid rgba(220, 68, 76, 0.2);
  border-radius: var(--radius-sm);
  color: var(--color-danger);
  font-size: 11px;
  line-height: 1;
  background: var(--color-surface);
  &::after { border: 0; }
}
.system-message { padding: 4px 16px; color: var(--color-text-tertiary); font-size: 12px; line-height: 1.6; text-align: center; }

/* #ifdef H5 */
.message-action:hover { color: var(--color-primary); background: var(--color-primary-light); }
.retry-button:hover { background: rgba(220, 68, 76, 0.07); }
@media (hover: hover) and (pointer: fine) {
  .message-actions { opacity: 0; }
  .message-item:hover .message-actions,
  .message-item:focus-within .message-actions { opacity: 1; }
}
/* #endif */

@media screen and (max-width: 767px) {
  .message-item { margin-bottom: 24px; }
  .user-row { padding-left: 32px; }
  .user-bubble { padding: 10px 13px; font-size: 14px; }
  .assistant-avatar { width: 28px; height: 28px; margin-right: 9px; }
  .message-action { min-width: 40px; min-height: 40px; padding: 0 8px; }
  .message-actions { min-height: 40px; margin-top: 5px; }
  .error-banner { align-items: flex-start; flex-wrap: wrap; }
  .error-text { padding-top: 2px; }
  .retry-button { min-height: 36px; margin-left: 25px; }
}
</style>
