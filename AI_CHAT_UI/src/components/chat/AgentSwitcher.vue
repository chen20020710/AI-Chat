<script setup lang="ts">
import { ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { Agent } from '@/types'
import Empty from '@/components/common/Empty.vue'

const props = defineProps<{
  agents: Agent[]
  currentAgent?: Agent
}>()

const emit = defineEmits<{
  select: [id: string]
}>()

const visible = ref(false)

function select(id: string) {
  if (id !== props.currentAgent?.id) emit('select', id)
  visible.value = false
}
</script>

<template>
  <view class="agent-switcher">
    <view v-if="visible" class="switcher-mask" @click="visible = false" />
    <button class="agent-trigger" aria-haspopup="listbox" :aria-expanded="visible" @click="visible = !visible">
      <view class="agent-symbol"><AppIcon name="bot" :size="18" /></view>
      <view class="agent-summary">
        <view class="agent-name-row">
          <text class="agent-name">{{ currentAgent?.name || '选择智能体' }}</text>
          <AppIcon class="chevron" :class="{ open: visible }" name="chevron-down" :size="14" />
        </view>
        <text v-if="currentAgent?.description" class="agent-description">{{ currentAgent.description }}</text>
      </view>
    </button>

    <view v-if="visible" class="agent-dropdown" role="listbox" aria-label="可用智能体">
      <view class="dropdown-heading">
        <text class="dropdown-title">切换智能体</text>
        <text class="dropdown-caption">{{ agents.length }} 个可用</text>
      </view>
      <Empty v-if="agents.length === 0" icon="bot" title="暂无可用智能体" description="可用智能体将在这里展示" />
      <scroll-view v-else class="agent-options" scroll-y enhanced :show-scrollbar="false">
        <button
          v-for="agent in agents"
          :key="agent.id"
          class="agent-option"
          :class="{ selected: agent.id === currentAgent?.id }"
          role="option"
          :aria-selected="agent.id === currentAgent?.id"
          @click="select(agent.id)"
        >
          <view class="option-avatar">
            <AppIcon :name="agent.type === 'builtin' ? 'cpu' : agent.type === 'mcp' ? 'plug' : 'globe'" :size="18" />
          </view>
          <view class="option-copy">
            <view class="option-name-row">
              <text class="option-name">{{ agent.name }}</text>
              <text class="type-tag">{{ agent.type === 'builtin' ? '内置' : agent.type === 'mcp' ? 'MCP' : '第三方' }}</text>
            </view>
            <text class="option-description">{{ agent.description || '暂无描述' }}</text>
          </view>
          <AppIcon v-if="agent.id === currentAgent?.id" class="selected-mark" name="check" :size="17" />
        </button>
      </scroll-view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.agent-switcher { position: relative; }
.switcher-mask { position: fixed; z-index: 60; inset: 0; }

.agent-trigger {
  display: flex;
  box-sizing: border-box;
  align-items: center;
  max-width: 480px;
  min-height: 44px;
  margin: 0;
  padding: 5px 10px 5px 6px;
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  line-height: 1.3;
  text-align: left;
  background: transparent;
  transition: border-color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &:active { background: var(--color-surface-muted); }
}

.agent-symbol {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  margin-right: 9px;
  border: 1px solid var(--color-primary-border);
  border-radius: var(--radius-md);
  color: var(--color-primary);
  background: var(--color-primary-light);
}
.agent-summary { min-width: 0; }
.agent-name-row { display: flex; align-items: center; }
.agent-name { max-width: 310px; overflow: hidden; color: var(--color-text); font-size: 14px; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.agent-description { display: block; max-width: 350px; margin-top: 2px; overflow: hidden; color: var(--color-text-tertiary); font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.chevron { flex: none; margin-left: 7px; color: var(--color-text-tertiary); transition: transform var(--duration-fast) var(--ease-standard); &.open { transform: rotate(180deg); } }

.agent-dropdown {
  position: absolute;
  z-index: 70;
  top: calc(100% + 9px);
  left: 0;
  box-sizing: border-box;
  width: 380px;
  padding: 7px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  box-shadow: var(--shadow-popover);
  animation: dropdown-in 180ms var(--ease-standard);
}
.dropdown-heading { display: flex; align-items: center; justify-content: space-between; padding: 8px 10px 11px; }
.dropdown-title { color: var(--color-text); font-size: 12px; font-weight: 600; }
.dropdown-caption { color: var(--color-text-tertiary); font-size: 10px; }
.agent-options { max-height: min(390px, 60vh); }
.agent-option {
  display: flex;
  box-sizing: border-box;
  align-items: center;
  width: 100%;
  min-height: 62px;
  margin: 1px 0 0;
  padding: 9px 10px;
  border: 0;
  border-radius: var(--radius-md);
  line-height: 1.4;
  text-align: left;
  background: transparent;
  transition: background var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &:active, &.selected { background: var(--color-primary-light); }
}
.option-avatar {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  margin-right: 11px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  background: var(--color-surface-muted);
}
.selected .option-avatar { border-color: var(--color-primary-border); color: var(--color-primary); background: var(--color-surface); }
.option-copy { flex: 1; min-width: 0; }
.option-name-row { display: flex; align-items: center; gap: 7px; }
.option-name { overflow: hidden; color: var(--color-text); font-size: 13px; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
.type-tag { flex-shrink: 0; padding: 1px 5px; border-radius: var(--radius-sm); color: var(--color-text-tertiary); font-size: 9px; background: var(--color-surface-muted); }
.selected .type-tag { color: var(--color-primary); background: var(--color-surface); }
.option-description { display: block; margin-top: 4px; overflow: hidden; color: var(--color-text-tertiary); font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }
.selected-mark { flex: none; margin-left: 10px; color: var(--color-primary); }

/* #ifdef H5 */
.agent-trigger:hover { border-color: var(--color-border); background: var(--color-surface-muted); }
.agent-option:hover { background: var(--color-surface-muted); }
.agent-option.selected:hover { background: var(--color-primary-light); }
/* #endif */

@keyframes dropdown-in {
  from { opacity: 0; transform: translateY(-5px) scale(0.99); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

@media screen and (max-width: 767px) {
  .agent-trigger { max-width: calc(100vw - 88px); min-height: 44px; padding-right: 7px; }
  .agent-symbol { width: 30px; height: 30px; margin-right: 8px; }
  .agent-name { max-width: calc(100vw - 190px); font-size: 13px; }
  .agent-description { max-width: calc(100vw - 170px); }
  .agent-dropdown { position: fixed; top: calc(66px + var(--status-bar-height, 0px)); right: 12px; left: 12px; width: auto; }
  .agent-option { min-height: 66px; }
}
</style>
