<script setup lang="ts">
import { computed } from 'vue'

export type AppIconName =
  | 'plus' | 'search' | 'message' | 'more' | 'edit' | 'trash' | 'close' | 'menu'
  | 'chevron-down' | 'chevron-right' | 'chevron-left' | 'arrow-left' | 'arrow-up'
  | 'copy' | 'refresh' | 'send' | 'stop' | 'sparkles' | 'bot' | 'user' | 'settings'
  | 'logout' | 'shield' | 'layout' | 'cpu' | 'wrench' | 'users' | 'check'
  | 'phone' | 'mail' | 'lock' | 'eye' | 'eye-off' | 'wechat' | 'upload' | 'info' | 'alert' | 'globe' | 'brain' | 'plug'

const props = withDefaults(defineProps<{
  name: AppIconName
  size?: number | string
  color?: string
  strokeWidth?: number
}>(), {
  size: 20,
  color: 'currentColor',
  strokeWidth: 1.8,
})

const paths: Record<AppIconName, string> = {
  plus: '<path d="M12 5v14M5 12h14"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/>',
  message: '<path d="M21 12a8 8 0 0 1-8 8H5l-3 2 1-5a9 9 0 1 1 18-5Z"/><path d="M8 12h.01M12 12h.01M16 12h.01"/>',
  more: '<circle cx="5" cy="12" r="1" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1" fill="currentColor" stroke="none"/><circle cx="19" cy="12" r="1" fill="currentColor" stroke="none"/>',
  edit: '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L8 18l-4 1 1-4Z"/>',
  trash: '<path d="M4 7h16M9 7V4h6v3M6 7l1 14h10l1-14M10 11v6M14 11v6"/>',
  close: '<path d="m6 6 12 12M18 6 6 18"/>',
  menu: '<path d="M4 7h16M4 12h16M4 17h16"/>',
  'chevron-down': '<path d="m6 9 6 6 6-6"/>',
  'chevron-right': '<path d="m9 6 6 6-6 6"/>',
  'chevron-left': '<path d="m15 6-6 6 6 6"/>',
  'arrow-left': '<path d="M19 12H5m6-6-6 6 6 6"/>',
  'arrow-up': '<path d="M12 19V5m-6 6 6-6 6 6"/>',
  copy: '<rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/>',
  refresh: '<path d="M20 7v5h-5M4 17v-5h5"/><path d="M6.1 8a7 7 0 0 1 11.5-2L20 8M4 16l2.4 2a7 7 0 0 0 11.5-2"/>',
  send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
  stop: '<rect x="6" y="6" width="12" height="12" rx="2" fill="currentColor" stroke="none"/>',
  sparkles: '<path d="m12 3 1.4 4.6L18 9l-4.6 1.4L12 15l-1.4-4.6L6 9l4.6-1.4ZM19 15l.7 2.3L22 18l-2.3.7L19 21l-.7-2.3L16 18l2.3-.7ZM5 2l.7 2.3L8 5l-2.3.7L5 8l-.7-2.3L2 5l2.3-.7Z"/>',
  bot: '<rect x="4" y="7" width="16" height="13" rx="3"/><path d="M12 3v4M8 12h.01M16 12h.01M9 16h6"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/>',
  settings: '<path d="M4 6h16M4 12h16M4 18h16"/><circle cx="9" cy="6" r="2" fill="currentColor"/><circle cx="15" cy="12" r="2" fill="currentColor"/><circle cx="8" cy="18" r="2" fill="currentColor"/>',
  logout: '<path d="M10 4H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h5M14 8l4 4-4 4M8 12h10"/>',
  shield: '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z"/><path d="m9 12 2 2 4-4"/>',
  layout: '<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18M9 21V9"/>',
  cpu: '<rect x="6" y="6" width="12" height="12" rx="2"/><rect x="9" y="9" width="6" height="6"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/>',
  wrench: '<path d="M14.7 6.3a4 4 0 0 0-5-5L12 3.6 9.6 6 7.3 3.7a4 4 0 0 0 5 5L4 17a2.1 2.1 0 0 0 3 3l8.3-8.3a4 4 0 0 0 5-5L18 9l-2.4-2.4 2.3-2.3a4 4 0 0 0-3.2 2Z"/>',
  users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8"/>',
  check: '<path d="m5 12 4 4L19 6"/>',
  phone: '<rect x="6" y="2" width="12" height="20" rx="2"/><path d="M11 18h2"/>',
  mail: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m3 7 9 6 9-6"/>',
  eye: '<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/>',
  'eye-off': '<path d="m3 3 18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 5.2A10.8 10.8 0 0 1 12 5c6.5 0 10 7 10 7a17.3 17.3 0 0 1-2.2 3.1M6.6 6.6C3.6 8.5 2 12 2 12s3.5 7 10 7a10.7 10.7 0 0 0 4.1-.8"/>',
  lock: '<rect x="4" y="10" width="16" height="11" rx="2"/><path d="M8 10V6a4 4 0 0 1 8 0v4M12 14v3"/>',
  wechat: '<path d="M8.5 4C4.9 4 2 6.5 2 9.6c0 1.8 1 3.4 2.5 4.5L4 17l2.7-1.4c.6.2 1.2.3 1.8.3 3.6 0 6.5-2.5 6.5-6.3S12.1 4 8.5 4Z"/><path d="M14 8.5c4 0 7 2.4 7 5.5 0 1.6-.8 3-2.1 4l.4 2-2.2-1.1c-.9.3-1.9.5-3.1.5-3.4 0-6-1.9-6-4.5"/>',
  upload: '<path d="M12 16V3m-5 5 5-5 5 5M4 15v5h16v-5"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7h.01"/>',
  alert: '<path d="M10.3 3.7 2.2 18a2 2 0 0 0 1.7 3h16.2a2 2 0 0 0 1.7-3L13.7 3.7a2 2 0 0 0-3.4 0Z"/><path d="M12 9v4M12 17h.01"/>',
  globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>',
  brain: '<path d="M9.5 4A3.5 3.5 0 0 0 6 7.5v.4A3.5 3.5 0 0 0 4 14a3.5 3.5 0 0 0 3 5.5A3.5 3.5 0 0 0 12 17V6.5A2.5 2.5 0 0 0 9.5 4ZM14.5 4A3.5 3.5 0 0 1 18 7.5v.4a3.5 3.5 0 0 1 2 6.1 3.5 3.5 0 0 1-3 5.5A3.5 3.5 0 0 1 12 17M8 10h4M16 10h-4M8 16h4M16 16h-4"/>',
  plug: '<path d="M9 2v6M15 2v6M6 8h12v3a6 6 0 0 1-12 0Z"/><path d="M12 17v5"/>',
}

const fallback: Partial<Record<AppIconName, string>> = {
  plus: '+', search: '⌕', message: '◌', more: '•••', edit: '✎', trash: '⌫', close: '×', menu: '☰',
  'chevron-down': '⌄', 'chevron-right': '›', 'chevron-left': '‹', 'arrow-left': '←', 'arrow-up': '↑',
  copy: '▣', refresh: '↻', send: '➤', stop: '■', sparkles: '✦', bot: 'AI', user: '●', settings: '⚙',
  logout: '↪', shield: '✓', layout: '▦', cpu: '▣', wrench: '⚒', users: '●●', check: '✓',
  phone: '▯', mail: '@', eye: '◉', 'eye-off': '—', lock: '▣', wechat: '◌', upload: '↑', info: 'i', alert: '!', globe: '◎', brain: '✦', plug: '🔌',
}

const pixelSize = computed(() => typeof props.size === 'number' ? `${props.size}px` : props.size)
const rootStyle = computed(() => ({
  width: pixelSize.value,
  height: pixelSize.value,
  color: props.color,
  fontSize: pixelSize.value,
}))
const svg = computed(() => paths[props.name])
const glyph = computed(() => fallback[props.name] || '•')
</script>

<template>
  <view class="app-icon" :style="rootStyle" aria-hidden="true">
    <!-- #ifdef H5 -->
    <svg
      class="app-icon-svg"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      :stroke-width="strokeWidth"
      stroke-linecap="round"
      stroke-linejoin="round"
      v-html="svg"
    />
    <!-- #endif -->
    <!-- #ifndef H5 -->
    <text class="app-icon-glyph">{{ glyph }}</text>
    <!-- #endif -->
  </view>
</template>

<style scoped lang="scss">
.app-icon {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  vertical-align: middle;
  line-height: 1;
}

.app-icon-svg {
  display: block;
  width: 100%;
  height: 100%;
}

.app-icon-glyph {
  line-height: 1;
  text-align: center;
}
</style>
