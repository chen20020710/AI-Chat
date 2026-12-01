<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { ExecutionSummary } from '@/types'

const props = withDefaults(defineProps<{
  execution?: ExecutionSummary | null
  streaming?: boolean
}>(), {
  execution: null,
  streaming: false,
})

const summary = computed(() => {
  if (props.streaming) {
    return props.execution?.decision?.trim() || '正在理解问题并整理回答思路。'
  }
  return props.execution?.thoughtSummary?.trim() || '本条消息暂无可展示的思考摘要。'
})
</script>

<template>
  <view class="thought-summary" :class="{ streaming }">
    <view class="summary-heading">
      <AppIcon name="brain" :size="15" />
      <text class="summary-title">思考摘要</text>
      <text class="summary-badge">公开摘要</text>
    </view>
    <text class="summary-text" aria-live="polite">{{ summary }}</text>
  </view>
</template>

<style scoped lang="scss">
.thought-summary {
  box-sizing: border-box;
  width: 100%;
  max-width: 760px;
  margin: 0 0 14px;
  padding: 11px 13px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface-muted);
  &.streaming { border-color: var(--color-primary-border); }
}
.summary-heading { display: flex; align-items: center; gap: 6px; color: var(--color-primary); }
.summary-title { color: var(--color-text); font-size: 12px; font-weight: 550; line-height: 1.5; }
.summary-badge {
  margin-left: auto;
  padding: 1px 6px;
  border: 1px solid var(--color-primary-border);
  border-radius: var(--radius-round);
  color: var(--color-primary);
  font-size: 9px;
  line-height: 1.5;
  background: var(--color-primary-light);
}
.summary-text {
  display: block;
  margin-top: 6px;
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 1.7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
@media screen and (max-width: 767px) {
  .thought-summary { margin-bottom: 12px; padding: 10px 11px; }
  .summary-text { font-size: 11px; }
}
</style>
