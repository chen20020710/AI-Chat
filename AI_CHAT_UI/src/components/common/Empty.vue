<script setup lang="ts">
import AppIcon, { type AppIconName } from './AppIcon.vue'

withDefaults(defineProps<{
  title?: string
  description?: string
  icon?: AppIconName
}>(), {
  title: '暂无内容',
  description: '',
  icon: 'message',
})
</script>

<template>
  <view class="empty-state">
    <view class="empty-icon"><AppIcon :name="icon" :size="24" :stroke-width="1.6" /></view>
    <text class="empty-title">{{ title }}</text>
    <text v-if="description" class="empty-description">{{ description }}</text>
    <view v-if="$slots.default" class="empty-action"><slot /></view>
  </view>
</template>

<style scoped lang="scss">
.empty-state {
  display: flex;
  box-sizing: border-box;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 100%;
  padding: 40px 20px;
  color: var(--color-text-tertiary);
  text-align: center;
}

.empty-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  margin-bottom: 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  color: var(--color-text-tertiary);
  background: var(--color-surface-muted);
}

.empty-title {
  color: var(--color-text-secondary);
  font-size: 14px;
  font-weight: 500;
  line-height: 1.5;
}

.empty-description {
  max-width: 280px;
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.65;
}

.empty-action {
  margin-top: 16px;
}
</style>
