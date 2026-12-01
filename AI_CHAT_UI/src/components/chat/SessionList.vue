<script setup lang="ts">
import type { SessionTimeGroup } from '@/utils/format'
import SessionItem from './SessionItem.vue'
import Empty from '@/components/common/Empty.vue'
import Loading from '@/components/common/Loading.vue'

defineProps<{
  groups: SessionTimeGroup[]
  currentId: string
  loading?: boolean
  searching?: boolean
  deletingId?: string
}>()

const emit = defineEmits<{
  select: [id: string]
  rename: [id: string, title: string]
  remove: [id: string]
}>()

function rename(id: string, title: string) {
  emit('rename', id, title)
}
</script>

<template>
  <scroll-view class="session-list" scroll-y enhanced :show-scrollbar="false">
    <Loading v-if="loading && groups.length === 0" text="加载会话中..." />
    <Empty
      v-else-if="groups.length === 0"
      :icon="searching ? 'search' : 'message'"
      :title="searching ? '没有匹配的会话' : '暂无历史对话'"
      :description="searching ? '换个关键词试试' : '点击上方“新对话”开始交流'"
    />
    <template v-else>
      <view v-for="group in groups" :key="group.key" class="session-group">
        <view class="group-label">{{ group.label }}</view>
        <SessionItem
          v-for="session in group.sessions"
          :key="session.id"
          :session="session"
          :active="session.id === currentId"
          :deleting="session.id === deletingId"
          @select="emit('select', $event)"
          @rename="rename"
          @remove="emit('remove', $event)"
        />
      </view>
    </template>
  </scroll-view>
</template>

<style scoped lang="scss">
.session-list {
  flex: 1;
  min-height: 0;
  padding: 0 0 12px;
  overflow: hidden;
}

.session-group { padding-bottom: 6px; }

.group-label {
  padding: 12px 20px 6px;
  color: var(--color-text-tertiary);
  font-size: 10px;
  font-weight: 500;
  line-height: 1.5;
}
</style>
