<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Agent, Message, ModelConfig, OutputMode, WebSource } from '@/types'
import AppIcon from '@/components/common/AppIcon.vue'
import AgentSwitcher from './AgentSwitcher.vue'
import MessageList from './MessageList.vue'
import ChatInput from './ChatInput.vue'
import SourceDrawer from './SourceDrawer.vue'

const props = defineProps<{
  sessionId: string
  agents: Agent[]
  currentAgent?: Agent
  messages: Message[]
  loading?: boolean
  streaming?: boolean
  models?: ModelConfig[]
}>()

const emit = defineEmits<{
  toggleSidebar: []
  switchAgent: [id: string]
  send: [content: string, outputMode: OutputMode]
  stop: []
  regenerate: [message: Message, outputMode: OutputMode]
  changeModel: [modelId: string]
}>()

const outputMode = ref<OutputMode>('balanced')
const chatInputRef = ref<InstanceType<typeof ChatInput> | null>(null)
const sourceDrawerVisible = ref(false)
const drawerSources = ref<WebSource[]>([])

// 模型选择器：仅内置智能体显示（选择器已移至输入框区域）
const showModelPicker = computed(() => props.currentAgent?.type === 'builtin' && (props.models ?? []).length > 0)

function openSources(sources: WebSource[]) {
  drawerSources.value = [...sources]
  sourceDrawerVisible.value = true
}

function fillSuggestedQuestion(question: string) {
  if (props.streaming) return
  void chatInputRef.value?.fillAndFocus(question)
}
</script>

<template>
  <view class="chat-main">
    <view class="chat-header">
      <button class="menu-button" aria-label="打开对话侧栏" @click="emit('toggleSidebar')">
        <AppIcon name="menu" :size="20" />
      </button>
      <AgentSwitcher :agents="agents" :current-agent="currentAgent" @select="emit('switchAgent', $event)" />
    </view>
    <MessageList
      :session-id="sessionId"
      :messages="messages"
      :loading="loading"
      :agent-name="currentAgent?.name"
      :streaming="streaming"
      @regenerate="emit('regenerate', $event, outputMode)"
      @show-sources="openSources"
      @suggested-question="fillSuggestedQuestion"
    />
    <ChatInput
      ref="chatInputRef"
      :streaming="streaming"
      :disabled="!currentAgent"
      :models="models"
      :model-id="currentAgent?.modelId"
      :show-model-picker="showModelPicker"
      @send="emit('send', $event, outputMode)"
      @stop="emit('stop')"
      @change-model="emit('changeModel', $event)"
    />
    <SourceDrawer v-model:visible="sourceDrawerVisible" :sources="drawerSources" />
  </view>
</template>

<style scoped lang="scss">
.chat-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  height: 100%;
  background: var(--color-surface);
}

.chat-header {
  position: relative;
  z-index: 20;
  display: flex;
  box-sizing: border-box;
  flex-shrink: 0;
  align-items: center;
  height: 64px;
  padding: 0 24px;
  border-bottom: 1px solid var(--color-border);
  background: var(--color-surface);
}

.menu-button {
  display: none;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  margin: 0 6px 0 -6px;
  padding: 0;
  border: 0;
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  background: transparent;
  &::after { border: 0; }
  &:active { background: var(--color-surface-muted); }
}

/* #ifdef H5 */
.menu-button:hover { color: var(--color-text); background: var(--color-surface-muted); }
/* #endif */

@media screen and (max-width: 767px) {
  .chat-header { height: 60px; padding: 0 12px; }
  .menu-button { display: flex; }
}
</style>
