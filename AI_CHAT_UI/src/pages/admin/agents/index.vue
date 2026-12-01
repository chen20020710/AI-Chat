<template>
  <AdminShell active="agents" @back="backToChat">
    <view class="admin-page">
      <AdminPageHeader title="智能体管理" description="编排提示词、模型与工具能力，打造可复用的对话助手。">
        <template #actions>
          <button class="primary-button" @click="openCreate"><AppIcon name="plus" :size="17" /><text>新建智能体</text></button>
        </template>
      </AdminPageHeader>

      <view class="toolbar">
        <view class="search-control">
          <AppIcon name="search" :size="17" />
          <input v-model.trim="keyword" class="search-input" placeholder="搜索智能体名称或描述" />
          <button v-if="keyword" class="clear-button" aria-label="清空搜索" @click="keyword = ''"><AppIcon name="close" :size="15" /></button>
        </view>
        <picker mode="selector" :range="typeOptions" range-key="label" :value="typeFilterIndex" @change="handleTypeFilterChange">
          <view class="filter-control"><text>{{ typeOptions[typeFilterIndex].label }}</text><AppIcon name="chevron-down" :size="15" /></view>
        </picker>
        <text class="result-count">{{ filteredAgents.length }} / {{ agents.length }} 个智能体</text>
      </view>

      <view v-if="loading && agents.length === 0" class="state-panel">
        <view class="loading-spinner" /><text class="state-title">正在加载智能体</text><text class="state-description">正在同步模型与能力绑定信息</text>
      </view>
      <view v-else-if="filteredAgents.length === 0" class="state-panel">
        <view class="state-icon"><AppIcon name="bot" :size="25" /></view>
        <text class="state-title">{{ agents.length === 0 ? '还没有智能体' : '没有匹配的智能体' }}</text>
        <text class="state-description">{{ agents.length === 0 ? '创建智能体并绑定模型，即可开始配置对话能力。' : '尝试调整关键词或类型筛选条件。' }}</text>
        <button v-if="agents.length === 0" class="primary-button empty-action" @click="openCreate"><AppIcon name="plus" :size="16" /><text>新建智能体</text></button>
        <button v-else class="secondary-button empty-action" @click="resetFilters">清除筛选</button>
      </view>

      <view v-else class="data-surface">
        <view class="table-head agent-grid"><text>智能体</text><text>绑定模型</text><text>状态</text><text class="align-right">操作</text></view>
        <view class="table-body">
          <view v-for="item in filteredAgents" :key="item.id" class="agent-row agent-grid">
            <view class="table-cell agent-cell">
              <image v-if="item.avatar" class="agent-avatar" :src="item.avatar" mode="aspectFill" />
              <view v-else class="agent-avatar avatar-placeholder"><AppIcon name="bot" :size="19" /></view>
              <view class="agent-copy">
                <view class="agent-title-row">
                  <text class="agent-name">{{ item.name }}</text>
                  <text class="type-tag" :class="{ thirdparty: item.type === 'thirdparty', mcp: item.type === 'mcp' }">{{ item.type === 'builtin' ? '内置' : item.type === 'mcp' ? 'MCP' : '第三方' }}</text>
                </view>
                <text class="agent-description">{{ item.description || '暂无描述' }}</text>
              </view>
            </view>
            <view class="table-cell binding-cell">
              <text class="mobile-label">{{ item.type === 'mcp' ? 'MCP 配置' : '绑定模型' }}</text>
              <template v-if="item.type === 'mcp'">
                <view class="mcp-binding-info">
                  <view class="mcp-info-row">
                    <AppIcon name="plug" :size="14" />
                    <text class="mcp-info-text">{{ getMCPToolName(item.config?.toolPlugin) || '未配置' }}</text>
                  </view>
                  <text class="mcp-info-sub">工具: {{ item.config?.toolName || '-' }}</text>
                </view>
              </template>
              <template v-else>
                <picker class="model-picker" mode="selector" :range="modelNames" :value="agentModelIndex(item)" @change="changeAgentModel(item, $event)">
                  <view class="picker-value model-picker-value" :class="{ placeholder: agentModelIndex(item) === 0 }">
                    <view class="picker-main">
                      <view class="picker-leading-icon"><AppIcon name="cpu" :size="16" /></view>
                      <text class="picker-label">{{ modelNames[agentModelIndex(item)] }}</text>
                    </view>
                    <view class="picker-chevron"><AppIcon name="chevron-down" :size="15" /></view>
                  </view>
                </picker>
              </template>
            </view>
            <view class="table-cell status-cell">
              <switch :checked="item.enabled" color="#5965E8" @change="toggleAgent(item, $event)" />
              <text class="status-text" :class="{ muted: !item.enabled }">{{ item.enabled ? '已启用' : '已停用' }}</text>
            </view>
            <view class="table-cell row-actions">
              <button class="action-button" @click="openEdit(item)"><AppIcon name="edit" :size="15" /><text>编辑</text></button>
              <button class="action-button danger-action" @click="confirmDelete(item)"><AppIcon name="trash" :size="15" /><text>删除</text></button>
            </view>
          </view>
        </view>
      </view>

      <AgentForm v-model:visible="formVisible" :agent="editingAgent" :models="models" :tools="tools" :saving="saving" @submit="saveAgent" />
    </view>
  </AdminShell>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AdminShell from '../../../components/admin/AdminShell.vue'
import AdminPageHeader from '../../../components/admin/AdminPageHeader.vue'
import AgentForm from '../../../components/admin/AgentForm.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import {
  createAgent,
  deleteAgent,
  getAgents,
  getModels,
  getTools,
  updateAgent,
  type AgentPayload,
} from '../../../api/admin'
import { useUserStore } from '../../../store/user'
import type { Agent, ModelConfig, ToolPlugin } from '../../../types'

interface PickerChangeEvent { detail: { value: string | number } }
interface SwitchChangeEvent { detail: { value: boolean } }

const userStore = useUserStore()
const agents = ref<Agent[]>([])
const models = ref<ModelConfig[]>([])
const tools = ref<ToolPlugin[]>([])
const loading = ref(false)
const saving = ref(false)
const formVisible = ref(false)
const editingAgent = ref<Agent | null>(null)
const keyword = ref('')
const typeFilter = ref<'all' | Agent['type']>('all')
const typeOptions: Array<{ label: string; value: 'all' | Agent['type'] }> = [
  { label: '全部类型', value: 'all' },
  { label: '内置', value: 'builtin' },
  { label: '第三方', value: 'thirdparty' },
  { label: 'MCP', value: 'mcp' },
]

const modelNames = computed(() => ['请选择模型', ...models.value.map((model) => model.name)])
const typeFilterIndex = computed(() => Math.max(0, typeOptions.findIndex((option) => option.value === typeFilter.value)))
const filteredAgents = computed(() => {
  const query = keyword.value.toLowerCase()
  return agents.value.filter((item) => {
    const matchesType = typeFilter.value === 'all' || item.type === typeFilter.value
    const matchesKeyword = !query || [item.name, item.description, item.modelName || '']
      .some((value) => value.toLowerCase().includes(query))
    return matchesType && matchesKeyword
  })
})

function handleTypeFilterChange(event: PickerChangeEvent): void {
  typeFilter.value = typeOptions[Number(event.detail.value)]?.value || 'all'
}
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

async function loadData(): Promise<void> {
  loading.value = true
  try {
    const [agentList, modelList, toolList] = await Promise.all([getAgents(), getModels(), getTools()])
    agents.value = agentList
    models.value = modelList
    tools.value = toolList
  } catch {
    // 请求层已统一展示失败原因。
  } finally { loading.value = false }
}

function agentModelIndex(agent: Agent): number {
  const index = models.value.findIndex((model) => model.id === agent.modelId)
  return index < 0 ? 0 : index + 1
}
function getMCPToolName(toolPluginId?: string): string {
  if (!toolPluginId) return ''
  return tools.value.find((t) => t.id === toolPluginId)?.name || ''
}

async function changeAgentModel(agent: Agent, event: PickerChangeEvent): Promise<void> {
  const index = Number(event.detail.value)
  const selected = index > 0 ? models.value[index - 1] : undefined
  if (!selected || selected.id === agent.modelId) return
  try {
    await updateAgent(agent.id, {
      name: agent.name,
      description: agent.description,
      avatar: agent.avatar,
      modelId: selected.id,
      systemPrompt: agent.systemPrompt,
      tools: agent.tools,
      type: agent.type,
      enabled: agent.enabled,
      config: agent.config,
    })
    agent.modelId = selected.id
    agent.modelName = selected.name
    uni.showToast({ title: '绑定模型已更新', icon: 'success' })
  } catch {
    // 请求层已统一展示失败原因。
  }
}

function openCreate(): void {
  if (models.value.length === 0 && tools.value.filter((t) => t.type === 'mcp').length === 0) {
    uni.showToast({ title: '请先配置可用模型或 MCP 工具', icon: 'none' })
    return
  }
  editingAgent.value = null
  formVisible.value = true
}
function openEdit(item: Agent): void { editingAgent.value = { ...item, tools: [...item.tools] }; formVisible.value = true }

async function saveAgent(payload: AgentPayload): Promise<void> {
  if (saving.value) return
  saving.value = true
  try {
    if (editingAgent.value) await updateAgent(editingAgent.value.id, payload)
    else await createAgent(payload)
    formVisible.value = false
    uni.showToast({ title: '智能体已保存', icon: 'success' })
    await loadData()
  } catch {
    // 请求层已统一展示失败原因。
  } finally { saving.value = false }
}

async function toggleAgent(item: Agent, event: Event): Promise<void> {
  const checked = (event as unknown as SwitchChangeEvent).detail.value
  const previous = item.enabled
  item.enabled = checked
  try {
    await updateAgent(item.id, {
      name: item.name,
      description: item.description,
      avatar: item.avatar,
      modelId: item.modelId,
      systemPrompt: item.systemPrompt,
      tools: item.tools,
      type: item.type,
      enabled: item.enabled,
      config: item.config,
    })
    uni.showToast({ title: item.enabled ? '智能体已启用' : '智能体已停用', icon: 'none' })
  } catch { item.enabled = previous }
}

function confirmDelete(item: Agent): void {
  uni.showModal({
    title: '删除智能体',
    content: `确定删除“${item.name}”吗？此操作不可恢复。`,
    confirmColor: '#ef5261',
    success: async (result) => {
      if (!result.confirm) return
      try {
        await deleteAgent(item.id)
        agents.value = agents.value.filter((agent) => agent.id !== item.id)
        uni.showToast({ title: '智能体已删除', icon: 'success' })
      } catch {
        // 请求层已统一展示失败原因。
      }
    },
  })
}
function backToChat(): void { uni.reLaunch({ url: '/pages/chat/index' }) }
onLoad(async () => { if (await checkAdminAccess()) await loadData() })
</script>

<style scoped lang="scss">
.admin-page { width: 100%; }
.primary-button, .secondary-button, .action-button { box-sizing: border-box; display: inline-flex; min-height: 40px; align-items: center; justify-content: center; gap: 6px; margin: 0; border-radius: var(--radius-md); font-size: 13px; font-weight: 500; line-height: 1; &::after { border: 0; } }
.primary-button { padding: 0 16px; border: 1px solid var(--color-primary); background: var(--color-primary); color: var(--color-surface); &:hover { border-color: var(--color-primary-hover); background: var(--color-primary-hover); } }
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
.agent-grid { display: grid; grid-template-columns: minmax(250px, 1.4fr) minmax(230px, 1.1fr) 104px 126px; align-items: center; }
.table-head { min-height: 42px; border-bottom: 1px solid var(--color-border); background: var(--color-surface-muted); color: var(--color-text-secondary); font-size: 12px; font-weight: 500; }
.table-head > text { padding: 0 12px; &:first-child { padding-left: 20px; } &:last-child { padding-right: 20px; } }
.align-right { text-align: right; }
.agent-row { min-height: 82px; border-bottom: 1px solid var(--color-border); &:last-child { border-bottom: 0; } &:hover { background: var(--color-surface-muted); } }
.table-cell { box-sizing: border-box; min-width: 0; padding: 13px 12px; &:first-child { padding-left: 20px; } &:last-child { padding-right: 20px; } }
.agent-cell { display: flex; align-items: center; }
.agent-avatar { display: flex; width: 40px; height: 40px; flex: none; align-items: center; justify-content: center; border-radius: var(--radius-md); background: var(--color-primary-light); }
.avatar-placeholder { color: var(--color-primary); }
.agent-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; margin-left: 11px; }
.agent-title-row { display: flex; min-width: 0; align-items: center; flex-wrap: wrap; gap: 7px; }
.agent-name { min-width: 0; color: var(--color-text); font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.type-tag { flex: none; padding: 2px 6px; border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); font-size: 10px; line-height: 1.5; &.thirdparty { background: var(--color-warning-light); color: var(--color-warning); } &.mcp { background: #ede9fe; color: #7c3aed; } }
.mcp-binding-info { display: flex; flex-direction: column; gap: 4px; padding: 8px 12px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); min-height: 42px; justify-content: center; }
.mcp-info-row { display: flex; align-items: center; gap: 6px; color: var(--color-text); font-size: 12px; font-weight: 500; }
.mcp-info-sub { color: var(--color-text-tertiary); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.agent-description { margin-top: 5px; color: var(--color-text-tertiary); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mobile-label { display: none; }
.model-picker { width: 100%; min-width: 0; }
.picker-value { box-sizing: border-box; display: flex; min-height: 42px; align-items: center; justify-content: space-between; gap: 0; padding: 0; overflow: hidden; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); box-shadow: var(--shadow-xs); color: var(--color-text-secondary); font-size: 12px; transition: border-color var(--duration-fast) var(--ease-standard), background-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); }
.picker-main { display: flex; min-width: 0; flex: 1; align-items: center; gap: 9px; padding-left: 10px; }
.picker-leading-icon { display: flex; width: 28px; height: 28px; flex: none; align-items: center; justify-content: center; border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); }
.picker-label { min-width: 0; overflow: hidden; color: var(--color-text); font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.model-picker-value.placeholder .picker-label { color: var(--color-text-tertiary); font-weight: 400; }
.picker-chevron { display: flex; width: 38px; flex: none; align-self: stretch; align-items: center; justify-content: center; border-left: 1px solid var(--color-border); background: var(--color-surface-muted); color: var(--color-text-tertiary); }
.model-picker-value:hover { border-color: var(--color-primary-border); background: var(--color-surface-muted); }
.model-picker:focus-within .model-picker-value, .model-picker-value:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); outline: none; }
.status-cell { display: flex; align-items: center; flex-direction: column; gap: 2px; switch { transform: scale(0.78); } }
.status-text { color: var(--color-success); font-size: 10px; white-space: nowrap; &.muted { color: var(--color-text-tertiary); } }
.row-actions { display: flex; align-items: center; justify-content: flex-end; gap: 4px; }
.action-button { padding: 0 8px; border: 1px solid transparent; background: transparent; color: var(--color-text-secondary); font-size: 12px; &:hover { background: var(--color-primary-light); color: var(--color-primary); } }
.danger-action:hover { background: var(--color-danger-light); color: var(--color-danger); }
@media screen and (max-width: 1199px) {
  .data-surface { border: 0; background: transparent; box-shadow: none; overflow: visible; }
  .table-head { display: none; }
  .table-body { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; }
  .agent-row { grid-template-columns: minmax(0, 1fr) 90px; grid-template-areas: 'agent status' 'binding binding' 'actions actions'; gap: 14px; min-height: 0; padding: 16px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
  .table-cell, .table-cell:first-child, .table-cell:last-child { padding: 0; }
  .agent-cell { grid-area: agent; }
  .binding-cell { grid-area: binding; padding: 11px 12px; border-radius: var(--radius-md); background: var(--color-surface-muted); }
  .status-cell { grid-area: status; align-self: start; }
  .row-actions { grid-area: actions; padding-top: 10px; border-top: 1px solid var(--color-border); }
  .mobile-label { display: block; margin-bottom: 7px; color: var(--color-text-tertiary); font-size: 11px; }
  .picker-value { background: var(--color-surface); }
  .action-button { padding: 0 12px; }
}
@media screen and (min-width: 1024px) and (max-width: 1199px) { .table-body { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media screen and (max-width: 767px) { .toolbar { flex-wrap: wrap; } .search-control { width: auto; flex: 1 1 260px; } .result-count { display: none; } .state-panel { min-height: 280px; } }
@media screen and (max-width: 480px) { .primary-button { width: 100%; } .toolbar { align-items: stretch; flex-direction: column; } .search-control { width: 100%; flex-basis: auto; } .filter-control { width: 100%; } .agent-row { grid-template-columns: minmax(0, 1fr) 72px; padding: 14px; } .agent-avatar { width: 36px; height: 36px; } .agent-copy { margin-left: 9px; } .agent-description { display: -webkit-box; white-space: normal; -webkit-box-orient: vertical; -webkit-line-clamp: 2; } .empty-action { width: auto; } }
</style>
