<script setup lang="ts">
import { nextTick, ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { Session } from '@/types'
import { formatRelativeTime } from '@/utils/format'

const props = defineProps<{
  session: Session
  active?: boolean
  deleting?: boolean
}>()

const emit = defineEmits<{
  select: [id: string]
  rename: [id: string, title: string]
  remove: [id: string]
}>()

const editing = ref(false)
const draft = ref('')
const actionsVisible = ref(false)
const inputFocus = ref(false)

async function startRename() {
  draft.value = props.session.title
  editing.value = true
  actionsVisible.value = false
  await nextTick()
  inputFocus.value = true
}

function submitRename() {
  if (!editing.value) return
  const title = draft.value.trim()
  editing.value = false
  inputFocus.value = false
  if (title && title !== props.session.title) emit('rename', props.session.id, title)
}

function cancelRename() {
  editing.value = false
  inputFocus.value = false
  draft.value = props.session.title
}

function confirmRemove() {
  if (props.deleting) return
  actionsVisible.value = false
  uni.showModal({
    title: '删除会话',
    content: `确定删除“${props.session.title || '新对话'}”吗？此操作不可撤销。`,
    confirmText: '删除',
    confirmColor: '#f53f3f',
    success: (result) => {
      if (result.confirm) emit('remove', props.session.id)
    },
  })
}
</script>

<template>
  <view
    class="session-item"
    :class="{ active, editing, deleting, 'show-actions': actionsVisible }"
    @click="!editing && !deleting && emit('select', session.id)"
    @longpress="!deleting && (actionsVisible = true)"
  >
    <input
      v-if="editing"
      v-model="draft"
      class="rename-input"
      :focus="inputFocus"
      maxlength="50"
      confirm-type="done"
      aria-label="会话名称"
      @click.stop
      @confirm="submitRename"
      @blur="submitRename"
      @keyup.esc="cancelRename"
    />
    <template v-else>
      <view class="session-copy">
        <text class="session-title">{{ session.title || '新对话' }}</text>
        <text class="session-time">{{ formatRelativeTime(session.updatedAt) }}</text>
      </view>
      <view class="session-actions" @click.stop>
        <button class="action-button" aria-label="重命名会话" @click="startRename">
          <AppIcon name="edit" :size="15" />
        </button>
        <button
          class="action-button danger"
          :disabled="deleting"
          :aria-label="deleting ? '正在删除会话' : '删除会话'"
          @click="confirmRemove"
        >
          <AppIcon name="trash" :size="15" />
        </button>
      </view>
    </template>
  </view>
</template>

<style scoped lang="scss">
.session-item {
  position: relative;
  display: flex;
  box-sizing: border-box;
  align-items: center;
  min-height: 48px;
  margin: 2px 8px;
  padding: 0 8px 0 11px;
  overflow: hidden;
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  cursor: pointer;
  transition: color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard);

  &.show-actions { background: var(--color-surface-muted); }
  &.active {
    color: var(--color-primary);
    background: var(--color-primary-light);
    &::before {
      position: absolute;
      top: 12px;
      bottom: 12px;
      left: 0;
      width: 2px;
      border-radius: 0 2px 2px 0;
      background: var(--color-primary);
      content: '';
    }
  }
}

.session-copy {
  display: flex;
  flex: 1;
  align-items: center;
  min-width: 0;
  padding-right: 66px;
}

.session-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 13px;
  font-weight: 450;
  line-height: 1.5;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.active .session-title { font-weight: 550; }
.session-time { flex-shrink: 0; margin-left: 7px; color: var(--color-text-tertiary); font-size: 10px; }

.session-actions {
  position: absolute;
  right: 4px;
  display: flex;
  align-items: center;
  gap: 1px;
  padding: 2px;
  border-radius: var(--radius-sm);
  opacity: 1;
  pointer-events: auto;
  background: var(--color-surface-muted);
  transition: opacity var(--duration-fast) var(--ease-standard);
}
.active .session-actions { background: var(--color-primary-light); }

.action-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  margin: 0;
  padding: 0;
  border: 0;
  border-radius: var(--radius-sm);
  color: var(--color-text-secondary);
  line-height: 1;
  background: transparent;
  &::after { border: 0; }
  &:active { background: var(--color-border); }
  &.danger { color: var(--color-danger); }
  &[disabled] { opacity: 0.45; }
}

.rename-input {
  box-sizing: border-box;
  width: 100%;
  height: 34px;
  padding: 0 8px;
  border: 1px solid var(--color-primary);
  border-radius: var(--radius-sm);
  outline: none;
  color: var(--color-text);
  font-size: 13px;
  background: var(--color-surface);
}

/* #ifdef H5 */
.session-item:hover { background: var(--color-surface-muted); }
.session-item.active:hover { background: var(--color-primary-light); }
.action-button:hover { color: var(--color-text); background: var(--color-border); }
.action-button.danger:hover { color: var(--color-danger); background: rgba(220, 68, 76, 0.09); }
@media (hover: hover) and (pointer: fine) {
  .session-actions { opacity: 0; pointer-events: none; }
  .session-item:hover .session-actions,
  .session-item.show-actions .session-actions,
  .session-item:focus-within .session-actions { opacity: 1; pointer-events: auto; }
}
/* #endif */

@media screen and (max-width: 767px) {
  .session-item { min-height: 52px; }
  .session-copy { padding-right: 88px; }
  .session-actions { right: 3px; }
  .action-button { width: 40px; height: 40px; }
}
</style>
