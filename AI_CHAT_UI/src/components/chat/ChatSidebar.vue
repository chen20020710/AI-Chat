<script setup lang="ts">
import type { SessionTimeGroup } from '@/utils/format'
import SessionList from './SessionList.vue'
import UserPanel from './UserPanel.vue'
import AppIcon from '@/components/common/AppIcon.vue'

defineProps<{
  groups: SessionTimeGroup[]
  currentId: string
  loading?: boolean
  keyword: string
  visible?: boolean
  deletingId?: string
}>()

const emit = defineEmits<{
  close: []
  newChat: []
  search: [keyword: string]
  select: [id: string]
  rename: [id: string, title: string]
  remove: [id: string]
  openProfile: []
  openMcpLab: []
}>()

function handleSearch(event: Event) {
  emit('search', (event as unknown as { detail: { value: string } }).detail.value)
}

function rename(id: string, title: string) {
  emit('rename', id, title)
}
</script>

<template>
  <view class="chat-sidebar" :class="{ visible }" aria-label="对话侧栏">
    <view class="brand-row">
      <view class="brand">
        <view class="brand-mark"><AppIcon name="sparkles" :size="18" /></view>
        <view class="brand-copy">
          <text class="brand-name">AI Chat</text>
          <text class="brand-caption">智能对话工作台</text>
        </view>
      </view>
      <button class="mobile-close" aria-label="关闭侧栏" @click="emit('close')">
        <AppIcon name="close" :size="20" />
      </button>
    </view>

    <view class="new-chat-wrap">
      <button class="new-chat-button" @click="emit('newChat')">
        <AppIcon name="plus" :size="17" />
        <text>新对话</text>
      </button>
    </view>

    <view class="search-box">
      <AppIcon class="search-icon" name="search" :size="16" />
      <input
        class="search-input"
        :value="keyword"
        placeholder="搜索历史对话"
        placeholder-class="search-placeholder"
        confirm-type="search"
        aria-label="搜索历史对话"
        @input="handleSearch"
      />
      <button v-if="keyword" class="clear-search" aria-label="清空搜索" @click="emit('search', '')">
        <AppIcon name="close" :size="14" />
      </button>
    </view>

    <view class="history-label"><text>对话记录</text></view>
    <SessionList
      :groups="groups"
      :current-id="currentId"
      :loading="loading"
      :searching="Boolean(keyword.trim())"
      :deleting-id="deletingId"
      @select="emit('select', $event)"
      @rename="rename"
      @remove="emit('remove', $event)"
    />
    <view class="mcp-lab-entry">
      <button class="mcp-lab-button" @click="emit('openMcpLab')">
        <AppIcon name="plug" :size="16" />
        <view class="mcp-lab-copy">
          <text class="mcp-lab-title">MCP 试炼场</text>
          <text class="mcp-lab-caption">直接与 MCP 工具对话测试</text>
        </view>
        <AppIcon name="chevron-right" :size="14" />
      </button>
    </view>
    <UserPanel @open-profile="emit('openProfile')" />
  </view>
</template>

<style scoped lang="scss">
.chat-sidebar {
  display: flex;
  box-sizing: border-box;
  flex-direction: column;
  flex-shrink: 0;
  width: 288px;
  height: 100%;
  color: var(--color-text);
  background: var(--color-sidebar);
}

.brand-row {
  display: flex;
  flex: none;
  align-items: center;
  height: 68px;
  padding: 0 18px;
}

.brand { display: flex; flex: 1; align-items: center; min-width: 0; }
.brand-mark {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  margin-right: 10px;
  border-radius: var(--radius-md);
  color: #fff;
  background: var(--color-primary);
}
.brand-copy { display: flex; flex-direction: column; min-width: 0; }
.brand-name { font-size: 16px; font-weight: 650; line-height: 1.25; letter-spacing: -0.2px; }
.brand-caption { margin-top: 2px; color: var(--color-text-tertiary); font-size: 10px; line-height: 1.3; }

.mobile-close {
  display: none;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  margin: 0 -8px 0 8px;
  padding: 0;
  border: 0;
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  background: transparent;
  &::after { border: 0; }
}

.new-chat-wrap { flex: none; padding: 4px 14px 14px; }
.new-chat-button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  width: 100%;
  height: 42px;
  margin: 0;
  padding: 0 14px;
  border: 1px solid var(--color-primary);
  border-radius: var(--radius-md);
  color: #fff;
  font-size: 13px;
  font-weight: 550;
  line-height: 1;
  background: var(--color-primary);
  box-shadow: var(--shadow-xs);
  transition: background var(--duration-fast) var(--ease-standard), border-color var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &:active { border-color: var(--color-primary-hover); background: var(--color-primary-hover); }
}

.search-box {
  display: flex;
  box-sizing: border-box;
  flex: none;
  align-items: center;
  height: 38px;
  margin: 0 14px 10px;
  padding: 0 10px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard);
}
.search-icon { flex: none; margin-right: 8px; color: var(--color-text-tertiary); }
.search-input { flex: 1; min-width: 0; height: 100%; padding: 0; border: 0; outline: none; color: var(--color-text); font-size: 12px; background: transparent; }
.search-placeholder { color: var(--color-text-tertiary); }
.clear-search {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  margin: 0 -5px 0 4px;
  padding: 0;
  border: 0;
  border-radius: var(--radius-sm);
  color: var(--color-text-tertiary);
  background: transparent;
  &::after { border: 0; }
}
.history-label {
  flex: none;
  padding: 7px 20px 5px;
  color: var(--color-text-tertiary);
  font-size: 10px;
  font-weight: 550;
  letter-spacing: 0.5px;
}

/* #ifdef H5 */
.new-chat-button:hover { border-color: var(--color-primary-hover); background: var(--color-primary-hover); }
.search-box:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); }
.clear-search:hover, .mobile-close:hover { color: var(--color-text); background: var(--color-surface-muted); }
.mcp-lab-button:hover { border-color: var(--color-primary-border); background: var(--color-primary-light); }
/* #endif */

.mcp-lab-entry { flex: none; padding: 8px 14px 6px; border-top: 1px solid var(--color-border); }
.mcp-lab-button {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  height: 48px;
  margin: 0;
  padding: 0 12px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text);
  background: var(--color-surface);
  transition: border-color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &:active { background: var(--color-surface-muted); }
}
.mcp-lab-button .app-icon:first-child { flex: none; color: #7c3aed; }
.mcp-lab-copy { display: flex; flex: 1; flex-direction: column; min-width: 0; }
.mcp-lab-title { font-size: 12px; font-weight: 550; line-height: 1.3; }
.mcp-lab-caption { margin-top: 2px; color: var(--color-text-tertiary); font-size: 10px; line-height: 1.3; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.mcp-lab-button .app-icon:last-child { flex: none; color: var(--color-text-tertiary); }

@media screen and (min-width: 768px) and (max-width: 1100px) {
  .chat-sidebar { width: 248px; }
  .brand-row { padding: 0 15px; }
  .new-chat-wrap { padding-right: 12px; padding-left: 12px; }
  .search-box { margin-right: 12px; margin-left: 12px; }
}

@media screen and (max-width: 767px) {
  .chat-sidebar {
    position: fixed;
    z-index: 120;
    top: 0;
    bottom: 0;
    left: 0;
    width: min(86vw, 320px);
    padding-top: env(safe-area-inset-top);
    box-shadow: var(--shadow-popover);
    transform: translateX(-102%);
    transition: transform 220ms var(--ease-standard);
    &.visible { transform: translateX(0); }
  }
  .brand-row { height: 66px; }
  .mobile-close { display: flex; }
  .new-chat-button { height: 44px; }
  .search-box { height: 44px; }
  .clear-search { width: 40px; height: 40px; }
}
</style>
