<template>
  <AdminShell active="tools" @back="backToChat">
    <view class="admin-page">
      <AdminPageHeader title="工具插件" description="管理 Function、MCP 与 HTTP 工具，扩展智能体任务执行能力。">
        <template #actions><button class="primary-button" @click="openCreate"><AppIcon name="plus" :size="17" /><text>新建工具</text></button></template>
      </AdminPageHeader>

      <view class="toolbar">
        <view class="search-control">
          <AppIcon name="search" :size="17" />
          <input v-model.trim="keyword" class="search-input" placeholder="搜索工具名称、描述或配置" />
          <button v-if="keyword" class="clear-button" aria-label="清空搜索" @click="keyword = ''"><AppIcon name="close" :size="15" /></button>
        </view>
        <picker mode="selector" :range="typeOptions" range-key="label" :value="typeFilterIndex" @change="handleTypeFilterChange">
          <view class="filter-control"><text>{{ typeOptions[typeFilterIndex].label }}</text><AppIcon name="chevron-down" :size="15" /></view>
        </picker>
        <text class="result-count">{{ filteredTools.length }} / {{ tools.length }} 个工具</text>
      </view>

      <view v-if="loading && tools.length === 0" class="state-panel"><view class="loading-spinner" /><text class="state-title">正在加载工具</text><text class="state-description">请稍候，正在读取插件配置</text></view>
      <view v-else-if="filteredTools.length === 0" class="state-panel">
        <view class="state-icon"><AppIcon name="wrench" :size="25" /></view>
        <text class="state-title">{{ tools.length === 0 ? '还没有工具插件' : '没有匹配的工具' }}</text>
        <text class="state-description">{{ tools.length === 0 ? '添加工具后，可在智能体的能力绑定中选用。' : '尝试调整关键词或工具类型筛选条件。' }}</text>
        <button v-if="tools.length === 0" class="primary-button empty-action" @click="openCreate"><AppIcon name="plus" :size="16" /><text>新建工具</text></button>
        <button v-else class="secondary-button empty-action" @click="resetFilters">清除筛选</button>
      </view>

      <view v-else class="data-surface">
        <view class="table-head tool-grid"><text>工具</text><text>配置预览</text><text>状态</text><text class="align-right">操作</text></view>
        <view class="table-body">
          <view v-for="item in filteredTools" :key="item.id" class="tool-row tool-grid">
            <view class="table-cell tool-cell">
              <view class="tool-symbol"><AppIcon name="wrench" :size="18" /></view>
              <view class="tool-copy">
                <view class="title-row"><text class="tool-name">{{ item.name }}</text><text class="type-tag">{{ item.type }}</text></view>
                <text class="tool-description">{{ item.description || '暂无描述' }}</text>
              </view>
            </view>
            <view class="table-cell config-cell"><text class="mobile-label">配置 JSON</text><text class="config-text" :title="item.config">{{ item.config || '{}' }}</text></view>
            <view class="table-cell status-cell">
              <switch :checked="item.enabled" color="#5965E8" @change="toggleTool(item, $event)" />
              <text class="status-text" :class="{ muted: !item.enabled }">{{ item.enabled ? '已启用' : '已停用' }}</text>
            </view>
            <view class="table-cell row-actions">
              <button class="action-button" @click="openEdit(item)"><AppIcon name="edit" :size="15" /><text>编辑</text></button>
              <button class="action-button danger-action" @click="confirmDelete(item)"><AppIcon name="trash" :size="15" /><text>删除</text></button>
            </view>
          </view>
        </view>
      </view>

      <ToolForm v-model:visible="formVisible" :tool="editingTool" :saving="saving" @submit="saveTool" />
    </view>
  </AdminShell>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AdminShell from '../../../components/admin/AdminShell.vue'
import AdminPageHeader from '../../../components/admin/AdminPageHeader.vue'
import ToolForm from '../../../components/admin/ToolForm.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { createTool, deleteTool, getTools, updateTool, type ToolPayload } from '../../../api/admin'
import { useUserStore } from '../../../store/user'
import type { ToolPlugin } from '../../../types'

interface SwitchChangeEvent { detail: { value: boolean } }
interface PickerChangeEvent { detail: { value: string | number } }

const userStore = useUserStore()
const tools = ref<ToolPlugin[]>([])
const loading = ref(false)
const saving = ref(false)
const formVisible = ref(false)
const editingTool = ref<ToolPlugin | null>(null)
const keyword = ref('')
const typeFilter = ref<'all' | ToolPlugin['type']>('all')
const typeOptions: Array<{ label: string; value: 'all' | ToolPlugin['type'] }> = [
  { label: '全部类型', value: 'all' },
  { label: 'Function', value: 'function' },
  { label: 'MCP', value: 'mcp' },
  { label: 'HTTP', value: 'http' },
]
const typeFilterIndex = computed(() => Math.max(0, typeOptions.findIndex((option) => option.value === typeFilter.value)))
const filteredTools = computed(() => {
  const query = keyword.value.toLowerCase()
  return tools.value.filter((item) => {
    const matchesType = typeFilter.value === 'all' || item.type === typeFilter.value
    const matchesKeyword = !query || [item.name, item.description, item.type, item.config]
      .some((value) => value.toLowerCase().includes(query))
    return matchesType && matchesKeyword
  })
})
function handleTypeFilterChange(event: PickerChangeEvent): void { typeFilter.value = typeOptions[Number(event.detail.value)]?.value || 'all' }
function resetFilters(): void { keyword.value = ''; typeFilter.value = 'all' }

async function checkAdminAccess(): Promise<boolean> {
  if (!userStore.isLogin) {
    uni.showToast({ title: '请先登录', icon: 'none' })
    uni.reLaunch({ url: '/pages/login/index' })
    return false
  }
  if (!userStore.userInfo) {
    try { await userStore.fetchProfile() } catch { return false }
  }
  if (!userStore.isAdmin) {
    uni.showToast({ title: '无权限访问管理后台', icon: 'none' })
    setTimeout(backToChat, 700)
    return false
  }
  return true
}
async function loadTools(): Promise<void> {
  loading.value = true
  try { tools.value = await getTools() } catch { /* 请求层已统一展示失败原因。 */ } finally { loading.value = false }
}
function openCreate(): void { editingTool.value = null; formVisible.value = true }
function openEdit(item: ToolPlugin): void { editingTool.value = { ...item }; formVisible.value = true }
async function saveTool(payload: ToolPayload): Promise<void> {
  if (saving.value) return
  saving.value = true
  try {
    if (editingTool.value) await updateTool(editingTool.value.id, payload)
    else await createTool(payload)
    formVisible.value = false
    editingTool.value = null
    uni.showToast({ title: '工具已保存', icon: 'success' })
    await loadTools()
  } catch { /* 请求层已统一展示失败原因。 */ } finally { saving.value = false }
}
async function toggleTool(item: ToolPlugin, event: Event): Promise<void> {
  const checked = (event as unknown as SwitchChangeEvent).detail.value
  const previous = item.enabled
  item.enabled = checked
  try {
    await updateTool(item.id, checked ? {
      name: item.name,
      description: item.description,
      type: item.type,
      config: item.config,
      enabled: true,
    } : { enabled: false })
    uni.showToast({ title: item.enabled ? '工具已启用' : '工具已停用', icon: 'none' })
  } catch { item.enabled = previous }
}
function confirmDelete(item: ToolPlugin): void {
  uni.showModal({
    title: '删除工具',
    content: `确定删除“${item.name}”吗？此操作不可恢复。`,
    confirmColor: '#ef5261',
    success: async (result) => {
      if (!result.confirm) return
      try {
        await deleteTool(item.id)
        tools.value = tools.value.filter((tool) => tool.id !== item.id)
        uni.showToast({ title: '工具已删除', icon: 'success' })
      } catch { /* 请求层已统一展示失败原因。 */ }
    },
  })
}
function backToChat(): void { uni.reLaunch({ url: '/pages/chat/index' }) }
onLoad(async () => { if (await checkAdminAccess()) await loadTools() })
</script>

<style scoped lang="scss">
.admin-page { width: 100%; }
.primary-button, .secondary-button, .action-button { box-sizing: border-box; display: inline-flex; min-height: 40px; align-items: center; justify-content: center; gap: 6px; margin: 0; border-radius: var(--radius-md); font-size: 13px; font-weight: 500; line-height: 1; &::after { border: 0; } }
.primary-button { padding: 0 16px; border: 1px solid var(--color-primary); background: var(--color-primary); color: var(--color-surface); &:hover { background: var(--color-primary-hover); } }
.secondary-button { padding: 0 16px; border: 1px solid var(--color-border); background: var(--color-surface); color: var(--color-text-secondary); }
.toolbar { display: flex; align-items: center; gap: 10px; margin-bottom: 16px; }
.search-control { box-sizing: border-box; display: flex; width: min(360px, 100%); min-height: 40px; align-items: center; gap: 9px; padding: 0 11px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text-tertiary); &:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); } }
.search-input { min-width: 0; height: 38px; flex: 1; color: var(--color-text); font-size: 13px; }
.clear-button { display: flex; width: 40px; height: 40px; align-items: center; justify-content: center; margin: 0; padding: 0; border: 0; border-radius: var(--radius-sm); background: transparent; color: var(--color-text-tertiary); line-height: 1; &::after { border: 0; } }
.filter-control { box-sizing: border-box; display: flex; min-width: 132px; min-height: 40px; align-items: center; justify-content: space-between; gap: 12px; padding: 0 12px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text-secondary); font-size: 13px; }
.result-count { margin-left: auto; color: var(--color-text-tertiary); font-size: 12px; white-space: nowrap; }
.state-panel { box-sizing: border-box; display: flex; min-height: 320px; align-items: center; justify-content: center; flex-direction: column; padding: 40px 20px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); text-align: center; }
.state-icon { display: flex; width: 50px; height: 50px; align-items: center; justify-content: center; margin-bottom: 16px; border-radius: var(--radius-lg); background: var(--color-primary-light); color: var(--color-primary); }
.state-title { margin-top: 14px; color: var(--color-text); font-size: 15px; font-weight: 600; }
.state-description { max-width: 380px; margin-top: 7px; color: var(--color-text-tertiary); font-size: 12px; line-height: 1.6; }
.empty-action { margin-top: 20px; }
.loading-spinner { width: 28px; height: 28px; border: 2px solid var(--color-primary-light); border-top-color: var(--color-primary); border-radius: var(--radius-round); animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.data-surface { border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); overflow: hidden; }
.tool-grid { display: grid; grid-template-columns: minmax(240px, 1.25fr) minmax(240px, 1.2fr) 104px 126px; align-items: center; }
.table-head { min-height: 42px; border-bottom: 1px solid var(--color-border); background: var(--color-surface-muted); color: var(--color-text-secondary); font-size: 12px; font-weight: 500; }
.table-head > text { padding: 0 12px; &:first-child { padding-left: 20px; } &:last-child { padding-right: 20px; } }
.align-right { text-align: right; }
.tool-row { min-height: 82px; border-bottom: 1px solid var(--color-border); &:last-child { border-bottom: 0; } &:hover { background: var(--color-surface-muted); } }
.table-cell { box-sizing: border-box; min-width: 0; padding: 13px 12px; &:first-child { padding-left: 20px; } &:last-child { padding-right: 20px; } }
.tool-cell { display: flex; align-items: center; }
.tool-symbol { display: flex; width: 38px; height: 38px; flex: none; align-items: center; justify-content: center; border-radius: var(--radius-md); background: var(--color-primary-light); color: var(--color-primary); }
.tool-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; margin-left: 11px; }
.title-row { display: flex; min-width: 0; align-items: center; flex-wrap: wrap; gap: 7px; }
.tool-name { min-width: 0; color: var(--color-text); font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.type-tag { flex: none; padding: 2px 6px; border: 1px solid var(--color-primary-border); border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); font-size: 10px; line-height: 1.4; text-transform: uppercase; }
.tool-description { margin-top: 5px; color: var(--color-text-tertiary); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mobile-label { display: none; }
.config-text { display: block; color: var(--color-text-secondary); font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 11px; line-height: 1.55; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.status-cell { display: flex; align-items: center; flex-direction: column; gap: 2px; switch { transform: scale(0.78); } }
.status-text { color: var(--color-success); font-size: 10px; white-space: nowrap; &.muted { color: var(--color-text-tertiary); } }
.row-actions { display: flex; align-items: center; justify-content: flex-end; gap: 4px; }
.action-button { padding: 0 8px; border: 1px solid transparent; background: transparent; color: var(--color-text-secondary); font-size: 12px; &:hover { background: var(--color-primary-light); color: var(--color-primary); } }
.danger-action:hover { background: var(--color-danger-light); color: var(--color-danger); }
@media screen and (max-width: 1199px) {
  .data-surface { border: 0; background: transparent; box-shadow: none; overflow: visible; }
  .table-head { display: none; }
  .table-body { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; }
  .tool-row { grid-template-columns: minmax(0, 1fr) 90px; grid-template-areas: 'tool status' 'config config' 'actions actions'; gap: 14px; min-height: 0; padding: 16px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
  .table-cell, .table-cell:first-child, .table-cell:last-child { padding: 0; }
  .tool-cell { grid-area: tool; }
  .config-cell { grid-area: config; padding: 11px 12px; border-radius: var(--radius-md); background: var(--color-surface-muted); }
  .config-text { display: -webkit-box; margin-top: 6px; white-space: normal; overflow-wrap: anywhere; word-break: break-all; -webkit-box-orient: vertical; -webkit-line-clamp: 3; }
  .mobile-label { display: block; color: var(--color-text-tertiary); font-size: 11px; }
  .status-cell { grid-area: status; align-self: start; }
  .row-actions { grid-area: actions; padding-top: 10px; border-top: 1px solid var(--color-border); }
  .action-button { padding: 0 12px; }
}
@media screen and (min-width: 1024px) and (max-width: 1199px) { .table-body { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media screen and (max-width: 767px) { .toolbar { flex-wrap: wrap; } .search-control { width: auto; flex: 1 1 260px; } .result-count { display: none; } .state-panel { min-height: 280px; } }
@media screen and (max-width: 480px) { .primary-button { width: 100%; } .toolbar { align-items: stretch; flex-direction: column; } .search-control { width: 100%; flex-basis: auto; } .filter-control { width: 100%; } .tool-row { grid-template-columns: minmax(0, 1fr) 72px; padding: 14px; } .tool-symbol { width: 34px; height: 34px; } .tool-copy { margin-left: 9px; } .empty-action { width: auto; } }
</style>
