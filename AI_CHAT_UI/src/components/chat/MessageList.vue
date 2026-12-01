<script setup lang="ts">
import { computed, getCurrentInstance, nextTick, onMounted, ref, watch } from 'vue'
import type { Message, WebSource } from '@/types'
import AppIcon from '@/components/common/AppIcon.vue'
import Empty from '@/components/common/Empty.vue'
import MessageItem from './MessageItem.vue'
import Loading from '@/components/common/Loading.vue'

const props = defineProps<{
  sessionId: string
  messages: Message[]
  loading?: boolean
  agentName?: string
  streaming?: boolean
}>()

const emit = defineEmits<{
  regenerate: [message: Message]
  showSources: [sources: WebSource[]]
  suggestedQuestion: [question: string]
}>()

const latestSuggestedMessageId = computed(() => {
  const latestAssistant = [...props.messages].reverse().find((message) => message.role === 'assistant')
  if (!latestAssistant || latestAssistant.status !== 'done' || !latestAssistant.content.trim()) return ''
  return latestAssistant.id
})

const instance = getCurrentInstance()
const scrollIntoView = ref('')
const autoScroll = ref(true)
const lastScrollTop = ref(0)
const viewportHeight = ref(0)

function measureViewport() {
  if (!instance) return
  uni.createSelectorQuery()
    .in(instance.proxy)
    .select('.message-scroll')
    .boundingClientRect((rect) => {
      const result = Array.isArray(rect) ? rect[0] : rect
      if (result?.height) viewportHeight.value = result.height
    })
    .exec()
}

async function scrollToBottom(force = false) {
  if (force) autoScroll.value = true
  if (!autoScroll.value) return
  await nextTick()
  scrollIntoView.value = ''
  await nextTick()
  scrollIntoView.value = 'message-bottom'
}

function handleScroll(event: { detail: { scrollTop: number; scrollHeight: number } }) {
  const { scrollTop, scrollHeight } = event.detail
  const distance = scrollHeight - scrollTop - viewportHeight.value
  if (distance < 100) autoScroll.value = true
  else if (scrollTop < lastScrollTop.value - 6) autoScroll.value = false
  lastScrollTop.value = scrollTop
}

watch(
  () => [props.messages.length, props.messages[props.messages.length - 1]?.content],
  () => void scrollToBottom(),
  { flush: 'post' },
)
watch(() => props.sessionId, () => void scrollToBottom(true))

onMounted(() => {
  void nextTick(measureViewport)
  void scrollToBottom(true)
})

defineExpose({ scrollToBottom })
</script>

<template>
  <view class="message-list-wrap">
    <scroll-view
      id="message-scroll"
      class="message-scroll"
      scroll-y
      enhanced
      :scroll-into-view="scrollIntoView"
      :scroll-with-animation="true"
      :show-scrollbar="false"
      @scroll="handleScroll"
    >
      <view v-if="loading" class="loading-wrap"><Loading text="正在加载对话内容" :size="24" /></view>
      <view v-else-if="messages.length === 0" class="welcome-state">
        <Empty
          icon="sparkles"
          title="你好，我能帮什么忙吗？"
          :description="agentName ? `我是 ${agentName}，请输入你的问题，我们可以一起梳理思路、查找信息或完成任务。` : '选择智能体，开始一段专注的新对话。'"
        />
        <view class="welcome-hint">
          <AppIcon name="message" :size="15" />
          <text>在下方输入问题，开始一段清晰、专注的对话</text>
        </view>
      </view>
      <view v-else class="message-column">
        <MessageItem
          v-for="(message, index) in messages"
          :key="message.id"
          :message="message"
          :is-last-assistant="message.role === 'assistant' && index === messages.length - 1"
          :show-suggested-questions="message.id === latestSuggestedMessageId"
          :streaming="streaming"
          @regenerate="emit('regenerate', $event)"
          @show-sources="emit('showSources', $event)"
          @suggested-question="emit('suggestedQuestion', $event)"
        />
      </view>
      <view id="message-bottom" class="scroll-anchor" />
    </scroll-view>
  </view>
</template>

<style scoped lang="scss">
.message-list-wrap { flex: 1; min-height: 0; overflow: hidden; background: var(--color-surface); }
.message-scroll { width: 100%; height: 100%; }
.loading-wrap { display: flex; align-items: center; justify-content: center; height: 100%; }
.message-column { box-sizing: border-box; width: 100%; max-width: 864px; margin: 0 auto; padding: 32px 32px 16px; }
.scroll-anchor { height: 2px; }

.welcome-state {
  display: flex;
  box-sizing: border-box;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 72%;
  padding: 40px 20px;
  text-align: center;
}
.welcome-state :deep(.empty-state) { padding: 24px 20px; }
.welcome-state :deep(.empty-icon) { width: 54px; height: 54px; margin-bottom: 18px; border-color: var(--color-primary-border); border-radius: var(--radius-lg); color: var(--color-primary); background: var(--color-primary-light); }
.welcome-state :deep(.empty-title) { color: var(--color-text); font-size: 23px; font-weight: 600; letter-spacing: -0.4px; }
.welcome-state :deep(.empty-description) { max-width: 470px; margin-top: 10px; color: var(--color-text-secondary); font-size: 13px; line-height: 1.75; }
.welcome-hint { display: flex; align-items: center; justify-content: center; gap: 7px; margin-top: 4px; color: var(--color-text-tertiary); font-size: 11px; line-height: 1.6; }

@media screen and (max-width: 767px) {
  .message-column { padding: 22px 14px 12px; }
  .welcome-state { min-height: 65%; padding: 28px 16px; }
  .welcome-state :deep(.empty-title) { font-size: 21px; }
  .welcome-state :deep(.empty-description) { max-width: 310px; font-size: 12px; }
  .welcome-hint { max-width: 280px; }
}
</style>
