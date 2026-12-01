<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import type { WebSource } from '@/types'
import { copyText, showToast } from '@/utils/platform'

withDefaults(defineProps<{
  visible?: boolean
  sources?: WebSource[]
}>(), {
  visible: false,
  sources: () => [],
})

const emit = defineEmits<{
  'update:visible': [visible: boolean]
}>()

function close() {
  emit('update:visible', false)
}

function getDomain(url: string) {
  return url.match(/^https?:\/\/(?:[^@/]+@)?([^/?#]+)/i)?.[1] || '网页来源'
}

async function openSource(source: WebSource) {
  const url = source.url.trim()
  if (!url) {
    showToast('来源链接不可用')
    return
  }

  // #ifdef H5
  window.open(url, '_blank', 'noopener,noreferrer')
  return
  // #endif

  // #ifdef APP-PLUS
  try {
    plus.runtime.openURL(url, () => showToast('无法打开来源链接，请稍后重试'))
  } catch {
    showToast('无法打开来源链接，请稍后重试')
  }
  return
  // #endif

  // #ifdef MP-WEIXIN
  await copyText(url, '链接已复制，请在系统浏览器中打开')
  // #endif
}
</script>

<template>
  <view v-if="visible" class="source-mask" @click="close">
    <view
      class="source-drawer"
      role="dialog"
      aria-modal="true"
      aria-label="网页来源"
      @click.stop
    >
      <view class="drawer-header">
        <view class="drawer-heading">
          <text class="drawer-title">网页来源</text>
          <text class="drawer-description">共 {{ sources.length }} 个真实联网结果</text>
        </view>
        <button class="close-button" aria-label="关闭来源抽屉" @click="close">
          <AppIcon name="close" :size="20" />
        </button>
      </view>

      <scroll-view class="source-list" scroll-y enhanced :show-scrollbar="false">
        <view class="source-list-content">
          <button
            v-for="(source, index) in sources"
            :key="`${source.url}-${index}`"
            class="source-card"
            @click="openSource(source)"
          >
            <view class="source-card-heading">
              <view class="source-icon"><AppIcon name="globe" :size="16" /></view>
              <text class="source-title">{{ source.title || '未命名来源' }}</text>
              <AppIcon class="source-arrow" name="chevron-right" :size="15" />
            </view>
            <text class="source-domain">{{ getDomain(source.url) }}</text>
            <text class="source-snippet">{{ source.snippet || '暂无来源摘要' }}</text>
          </button>
        </view>
      </scroll-view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.source-mask {
  position: fixed;
  z-index: 1300;
  inset: 0;
  background: rgba(24, 32, 51, 0.42);
}
.source-drawer {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  box-sizing: border-box;
  display: flex;
  width: 420px;
  max-width: 100vw;
  flex-direction: column;
  border-left: 1px solid var(--color-border);
  background: var(--color-surface);
  box-shadow: var(--shadow-popover);
}
.drawer-header {
  display: flex;
  flex: none;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: calc(22px + env(safe-area-inset-top)) 20px 18px;
  border-bottom: 1px solid var(--color-border);
}
.drawer-heading { display: flex; min-width: 0; flex-direction: column; }
.drawer-title { color: var(--color-text); font-size: 18px; font-weight: 650; line-height: 1.4; }
.drawer-description { margin-top: 4px; color: var(--color-text-tertiary); font-size: 11px; line-height: 1.5; }
.close-button {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  margin: -8px -8px 0 0;
  padding: 0;
  border: 0;
  border-radius: var(--radius-md);
  color: var(--color-text-tertiary);
  line-height: 1;
  background: transparent;
  &::after { border: 0; }
  &:active { color: var(--color-text); background: var(--color-surface-muted); }
}
.source-list { flex: 1; min-height: 0; }
.source-list-content { box-sizing: border-box; padding: 16px 20px calc(24px + env(safe-area-inset-bottom)); }
.source-card {
  box-sizing: border-box;
  display: block;
  width: 100%;
  margin: 0 0 12px;
  padding: 15px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  color: var(--color-text);
  line-height: 1.5;
  text-align: left;
  background: var(--color-surface);
  transition: border-color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &:active { border-color: var(--color-primary-border); background: var(--color-primary-light); }
}
.source-card-heading { display: flex; align-items: flex-start; gap: 9px; min-width: 0; }
.source-icon {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-sm);
  color: var(--color-primary);
  background: var(--color-primary-light);
}
.source-title { flex: 1; min-width: 0; padding-top: 3px; font-size: 13px; font-weight: 600; line-height: 1.55; overflow-wrap: anywhere; }
.source-arrow { flex: none; margin-top: 6px; color: var(--color-text-tertiary); }
.source-domain { display: block; margin: 8px 0 0 37px; color: var(--color-primary); font-size: 11px; line-height: 1.5; overflow-wrap: anywhere; }
.source-snippet { display: block; margin: 8px 0 0 37px; color: var(--color-text-secondary); font-size: 12px; line-height: 1.7; white-space: pre-wrap; overflow-wrap: anywhere; }

/* #ifdef H5 */
.close-button:hover { color: var(--color-text); background: var(--color-surface-muted); }
.source-card:hover { border-color: var(--color-primary-border); background: var(--color-surface-muted); }
/* #endif */

@media screen and (max-width: 767px) {
  .source-drawer { width: 100%; border-left: 0; }
  .drawer-header { padding-right: 16px; padding-left: 16px; }
  .source-list-content { padding-right: 14px; padding-left: 14px; }
}
</style>
