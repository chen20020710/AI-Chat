<script setup lang="ts">
withDefaults(defineProps<{
  text?: string
  size?: number
}>(), {
  text: '',
  size: 22,
})
</script>

<template>
  <view class="loading-state" role="status" aria-live="polite">
    <view class="loading-spinner" :style="{ width: `${size}px`, height: `${size}px` }" />
    <text v-if="text" class="loading-text">{{ text }}</text>
  </view>
</template>

<style scoped lang="scss">
.loading-state {
  display: flex;
  box-sizing: border-box;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 64px;
  padding: 20px;
  color: var(--color-text-tertiary);
}

.loading-spinner {
  box-sizing: border-box;
  flex: none;
  border: 2px solid var(--color-primary-border);
  border-top-color: var(--color-primary);
  border-radius: var(--radius-round);
  animation: loading-spin 0.75s linear infinite;
}

.loading-text {
  font-size: 13px;
  line-height: 1.5;
}

@keyframes loading-spin {
  to { transform: rotate(360deg); }
}

@media (prefers-reduced-motion: reduce) {
  .loading-spinner { animation-duration: 1.5s; }
}
</style>
