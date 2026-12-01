<template>
  <view v-if="visible" class="modal-mask" role="presentation">
    <view
      class="modal-panel"
      :class="{ wide }"
      role="dialog"
      aria-modal="true"
      :aria-label="title"
    >
      <view class="modal-header">
        <view class="modal-heading">
          <text class="modal-title">{{ title }}</text>
          <text v-if="description" class="modal-description">{{ description }}</text>
        </view>
        <button class="close-button" aria-label="关闭弹窗" @click="close">
          <AppIcon name="close" :size="20" />
        </button>
      </view>

      <scroll-view scroll-y class="modal-scroll">
        <view class="modal-body"><slot /></view>
      </scroll-view>

      <view class="modal-footer">
        <slot name="footer" :close="close" :saving="saving">
          <button class="footer-button cancel-button" @click="close">取消</button>
          <button
            class="footer-button submit-button"
            :loading="saving"
            :disabled="saving"
            @click="emit('submit')"
          >
            {{ saving ? '保存中' : '保存' }}
          </button>
        </slot>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'

withDefaults(
  defineProps<{
    visible: boolean
    title: string
    description?: string
    saving?: boolean
    wide?: boolean
  }>(),
  { description: '', saving: false, wide: false },
)

const emit = defineEmits<{
  (event: 'update:visible', value: boolean): void
  (event: 'submit'): void
}>()

function close(): void {
  emit('update:visible', false)
}
</script>

<style scoped lang="scss">
.modal-mask {
  position: fixed;
  z-index: 1200;
  inset: 0;
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(24, 32, 51, 0.48);
}

.modal-panel {
  box-sizing: border-box;
  display: flex;
  width: 100%;
  max-width: 620px;
  max-height: calc(100vh - 48px);
  flex-direction: column;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  box-shadow: var(--shadow-popover);
  overflow: hidden;

  &.wide {
    max-width: 720px;
  }
}

.modal-header {
  display: flex;
  flex: none;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  padding: 22px 24px 18px;
  border-bottom: 1px solid var(--color-border);
}

.modal-heading {
  display: flex;
  min-width: 0;
  flex-direction: column;
}

.modal-title {
  color: var(--color-text);
  font-size: 19px;
  font-weight: 650;
  line-height: 1.4;
}

.modal-description {
  margin-top: 5px;
  color: var(--color-text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.close-button {
  display: flex;
  flex: none;
  width: 40px;
  height: 40px;
  align-items: center;
  justify-content: center;
  margin: -8px -8px 0 0;
  padding: 0;
  border: 0;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--color-text-tertiary);
  line-height: 1;

  &::after {
    border: 0;
  }

  /* #ifdef H5 */
  &:hover {
    background: var(--color-surface-muted);
    color: var(--color-text);
  }
  /* #endif */
}

.modal-scroll {
  flex: 1;
  min-height: 0;
  max-height: calc(100vh - 210px);
}

.modal-body {
  padding: 22px 24px 26px;
}

.modal-footer {
  display: flex;
  flex: none;
  justify-content: flex-end;
  gap: 10px;
  padding: 16px 24px;
  border-top: 1px solid var(--color-border);
  background: var(--color-surface);
}

.footer-button {
  display: flex;
  min-width: 96px;
  min-height: 40px;
  align-items: center;
  justify-content: center;
  margin: 0;
  padding: 0 20px;
  border-radius: var(--radius-md);
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  transition: background-color var(--duration-fast) var(--ease-standard),
    border-color var(--duration-fast) var(--ease-standard);

  &::after {
    border: 0;
  }
}

.cancel-button {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-secondary);

  /* #ifdef H5 */
  &:hover {
    border-color: var(--color-border-strong);
    background: var(--color-surface-muted);
  }
  /* #endif */
}

.submit-button {
  border: 1px solid var(--color-primary);
  background: var(--color-primary);
  color: var(--color-surface);

  /* #ifdef H5 */
  &:hover:not([disabled]) {
    border-color: var(--color-primary-hover);
    background: var(--color-primary-hover);
  }
  /* #endif */

  &[disabled] {
    opacity: 0.65;
  }
}

@media screen and (max-width: 767px) {
  .modal-mask {
    align-items: flex-end;
    padding: 0;
  }

  .modal-panel,
  .modal-panel.wide {
    width: 100%;
    max-width: none;
    max-height: 92vh;
    border-right: 0;
    border-bottom: 0;
    border-left: 0;
    border-radius: var(--radius-lg) var(--radius-lg) 0 0;
  }

  .modal-header {
    padding: 19px 18px 15px;
  }

  .modal-scroll {
    max-height: calc(92vh - 148px);
  }

  .modal-body {
    padding: 18px 18px 24px;
  }

  .modal-footer {
    padding: 14px 18px calc(14px + env(safe-area-inset-bottom));
  }
}

@media screen and (max-width: 480px) {
  .footer-button {
    flex: 1;
    min-width: 0;
  }
}
</style>
