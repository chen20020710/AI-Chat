<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { ModelConfig } from '@/types'

const props = withDefaults(defineProps<{
  streaming?: boolean
  disabled?: boolean
  models?: ModelConfig[]
  modelId?: string
  showModelPicker?: boolean
}>(), {
  streaming: false,
  disabled: false,
  models: () => [],
  modelId: '',
  showModelPicker: false,
})

const emit = defineEmits<{
  send: [content: string]
  stop: []
  changeModel: [modelId: string]
}>()

const content = ref('')
const inputFocus = ref(false)
const canSend = computed(() => Boolean(content.value.trim()) && !props.streaming && !props.disabled)
const modelNames = computed(() => ['请选择模型', ...props.models.map((m) => m.name)])
const modelIndex = computed(() => {
  const index = props.models.findIndex((m) => m.id === props.modelId)
  return index < 0 ? 0 : index + 1
})

function handleModelChange(event: { detail: { value: string | number } }) {
  const index = Number(event.detail.value)
  const selected = index > 0 ? props.models[index - 1] : undefined
  if (!selected || selected.id === props.modelId) return
  emit('changeModel', selected.id)
}

function submit() {
  if (!canSend.value) return
  const value = content.value.trim()
  content.value = ''
  emit('send', value)
}

async function fillAndFocus(value: string) {
  if (props.streaming || props.disabled) return
  inputFocus.value = false
  content.value = value
  await nextTick()
  inputFocus.value = true
}

defineExpose({ fillAndFocus })

function handleKeydown(event: KeyboardEvent) {
  // #ifdef H5
  if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
    event.preventDefault()
    submit()
  }
  // #endif
}
</script>

<template>
  <view class="composer-area">
    <view class="composer" :class="{ streaming, disabled }">
      <textarea
        v-model="content"
        class="message-input"
        auto-height
        :maxlength="-1"
        :disabled="disabled"
        :focus="inputFocus"
        :adjust-position="true"
        :placeholder="disabled ? '请先选择智能体' : '给 AI 发送消息，输入你的问题或任务'"
        placeholder-class="input-placeholder"
        aria-label="消息内容"
        @blur="inputFocus = false"
        @keydown="handleKeydown"
      />
      <view class="composer-toolbar">
        <view class="toolbar-actions">
          <picker
            v-if="showModelPicker"
            class="model-picker"
            mode="selector"
            :range="modelNames"
            :value="modelIndex"
            :disabled="disabled || streaming"
            @change="handleModelChange"
          >
            <view class="model-trigger" :class="{ placeholder: modelIndex === 0 }">
              <AppIcon name="cpu" :size="14" />
              <text class="model-label">{{ modelNames[modelIndex] }}</text>
              <AppIcon name="chevron-down" :size="12" />
            </view>
          </picker>
          <button
            v-if="streaming"
            class="send-button stop-button"
            aria-label="停止生成"
            @click="emit('stop')"
          >
            <AppIcon name="stop" :size="13" /><text>停止</text>
          </button>
          <button
            v-else
            class="send-button"
            :class="{ enabled: canSend }"
            :disabled="!canSend"
            aria-label="发送消息"
            @click="submit"
          >
            <AppIcon name="arrow-up" :size="19" :stroke-width="2" />
          </button>
        </view>
      </view>
    </view>
    <view class="composer-hint" :class="{ 'is-streaming': streaming }">
      {{ streaming ? '正在生成回答，可随时停止' : '内容由 AI 生成，请仔细甄别' }}
    </view>
  </view>
</template>

<style scoped lang="scss">
.composer-area {
  box-sizing: border-box;
  flex-shrink: 0;
  width: 100%;
  max-width: 888px;
  margin: 0 auto;
  padding: 10px 24px calc(12px + env(safe-area-inset-bottom));
}
.composer {
  box-sizing: border-box;
  padding: 12px 13px 10px;
  border: 1px solid var(--color-border-strong);
  border-radius: 18px;
  background: var(--color-surface);
  box-shadow: var(--shadow-card);
  transition: border-color var(--duration-normal) var(--ease-standard), box-shadow var(--duration-normal) var(--ease-standard);
  &.streaming { border-color: var(--color-primary-border); }
  &.disabled { background: var(--color-surface-muted); box-shadow: var(--shadow-xs); }
}
.message-input {
  display: block;
  box-sizing: border-box;
  width: 100%;
  min-height: 32px;
  max-height: 160px;
  padding: 2px 4px;
  overflow-y: auto;
  border: 0;
  outline: none;
  color: var(--color-text);
  font-size: 15px;
  line-height: 1.75;
  background: transparent;
}
.input-placeholder { color: var(--color-text-tertiary); }
.composer-toolbar { display: flex; align-items: center; justify-content: flex-end; gap: 10px; margin-top: 9px; }
.toolbar-actions { display: flex; align-items: center; gap: 8px; margin-left: auto; }
.model-picker { flex: none; max-width: 220px; }
.model-trigger {
  display: flex;
  align-items: center;
  gap: 6px;
  box-sizing: border-box;
  min-height: 32px;
  max-width: 220px;
  padding: 0 10px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-round);
  color: var(--color-text-secondary);
  font-size: 11px;
  line-height: 1;
  white-space: nowrap;
  background: var(--color-surface-muted);
  transition: border-color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard);
  .app-icon:first-child { flex: none; color: var(--color-primary); }
  .app-icon:last-child { flex: none; color: var(--color-text-tertiary); }
  &.placeholder .model-label { color: var(--color-text-tertiary); }
}
.model-label { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.send-button {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  margin: 0 0 0 10px;
  padding: 0;
  border: 0;
  border-radius: var(--radius-round);
  color: #fff;
  line-height: 1;
  background: var(--color-border-strong);
  transition: background var(--duration-fast) var(--ease-standard), transform var(--duration-fast) var(--ease-standard), opacity var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &.enabled { background: var(--color-primary); }
  &:active.enabled { background: var(--color-primary-hover); transform: scale(0.96); }
  &[disabled] { color: var(--color-text-tertiary); background: var(--color-surface-muted); opacity: 1; }
}
.stop-button {
  gap: 5px;
  width: auto;
  min-width: 68px;
  padding: 0 11px;
  border: 1px solid var(--color-primary-border);
  border-radius: var(--radius-md);
  color: var(--color-primary);
  font-size: 11px;
  font-weight: 550;
  background: var(--color-primary-light);
  &:active { background: var(--color-primary-border); }
}
.composer-hint { min-height: 15px; margin-top: 7px; color: var(--color-text-tertiary); font-size: 10px; line-height: 1.5; text-align: center; }
.composer-hint.is-streaming { color: var(--color-primary); }

/* #ifdef H5 */
.composer:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light), var(--shadow-card); }
.model-trigger:hover { border-color: var(--color-primary-border); color: var(--color-primary); background: var(--color-primary-light); }
.send-button.enabled:hover { background: var(--color-primary-hover); transform: translateY(-1px); }
.stop-button:hover { color: var(--color-primary-hover); background: var(--color-primary-border); }
/* #endif */

@media screen and (max-width: 767px) {
  .composer-area { padding: 8px 12px calc(8px + env(safe-area-inset-bottom)); }
  .composer { padding: 10px 10px 8px; border-radius: 17px; }
  .message-input { min-height: 34px; max-height: 140px; font-size: 14px; }
  .composer-toolbar { margin-top: 7px; }
  .toolbar-actions { gap: 6px; }
  .model-picker { max-width: 160px; }
  .model-trigger { min-height: 40px; max-width: 160px; padding: 0 9px; }
  .send-button { width: 42px; height: 42px; margin-left: 6px; }
  .stop-button { width: auto; min-width: 70px; }
}

@media screen and (max-width: 360px) {
  .composer-area { padding-right: 10px; padding-left: 10px; }
  .model-picker { max-width: 120px; }
  .model-trigger { max-width: 120px; }
}
</style>
