<template>
  <AdminShell active="models" @back="backToChat">
    <view class="admin-page">
      <AdminPageHeader
        title="模型配置"
        description="统一管理模型服务、访问地址与默认生成参数。"
      >
        <template #actions>
          <button class="primary-button" @click="openCreate">
            <AppIcon name="plus" :size="17" />
            <text>新建模型</text>
          </button>
        </template>
      </AdminPageHeader>

      <view class="toolbar">
        <view class="search-control">
          <AppIcon name="search" :size="17" />
          <input v-model.trim="keyword" class="search-input" placeholder="搜索名称、标识或服务地址" />
          <button v-if="keyword" class="clear-button" aria-label="清空搜索" @click="keyword = ''">
            <AppIcon name="close" :size="15" />
          </button>
        </view>
        <picker mode="selector" :range="providerLabels" :value="providerFilterIndex" @change="handleProviderFilterChange">
          <view class="filter-control">
            <text>{{ providerLabels[providerFilterIndex] }}</text>
            <AppIcon name="chevron-down" :size="15" />
          </view>
        </picker>
        <text class="result-count">{{ filteredModels.length }} / {{ models.length }} 个模型</text>
      </view>

      <view v-if="loading && models.length === 0" class="state-panel">
        <view class="loading-spinner" />
        <text class="state-title">正在加载模型</text>
        <text class="state-description">请稍候，正在获取最新配置</text>
      </view>
      <view v-else-if="filteredModels.length === 0" class="state-panel">
        <view class="state-icon"><AppIcon name="cpu" :size="25" /></view>
        <text class="state-title">{{ models.length === 0 ? '还没有模型配置' : '没有匹配的模型' }}</text>
        <text class="state-description">
          {{ models.length === 0 ? '创建首个模型后，即可用于智能体对话。' : '尝试调整关键词或服务商筛选条件。' }}
        </text>
        <button v-if="models.length === 0" class="primary-button empty-action" @click="openCreate">
          <AppIcon name="plus" :size="16" /><text>新建模型</text>
        </button>
        <button v-else class="secondary-button empty-action" @click="resetFilters">清除筛选</button>
      </view>

      <view v-else class="data-surface">
        <view class="table-head model-grid">
          <text>模型</text><text>服务地址</text><text>生成参数</text><text>状态</text><text class="align-right">操作</text>
        </view>
        <view class="table-body">
          <view v-for="item in filteredModels" :key="item.id" class="model-row model-grid">
            <view class="table-cell model-cell">
              <view class="model-symbol"><AppIcon name="cpu" :size="18" /></view>
              <view class="model-copy">
                <view class="title-row">
                  <text class="model-name">{{ item.name }}</text>
                  <text class="provider-tag">{{ item.provider }}</text>
                </view>
                <text class="model-identifier" :title="item.model">{{ item.model }}</text>
              </view>
            </view>
            <view class="table-cell endpoint-cell">
              <text class="mobile-label">Base URL</text>
              <text class="endpoint-value" :title="item.baseUrl">{{ item.baseUrl || '--' }}</text>
            </view>
            <view class="table-cell parameter-cell">
              <text class="mobile-label">生成参数</text>
              <view class="parameter-values">
                <text>温度 {{ item.temperature }}</text>
                <text>Max Tokens {{ item.maxTokens }}</text>
              </view>
            </view>
            <view class="table-cell status-cell">
              <switch :checked="item.enabled" color="#5965E8" @change="toggleModel(item, $event)" />
              <text class="status-text" :class="{ muted: !item.enabled }">{{ item.enabled ? '已启用' : '已停用' }}</text>
            </view>
            <view class="table-cell row-actions">
              <button class="action-button" aria-label="编辑模型" @click="openEdit(item)">
                <AppIcon name="edit" :size="15" /><text>编辑</text>
              </button>
              <button class="action-button danger-action" aria-label="删除模型" @click="confirmDelete(item)">
                <AppIcon name="trash" :size="15" /><text>删除</text>
              </button>
            </view>
          </view>
        </view>
      </view>

      <ModelForm v-model:visible="formVisible" :model="editingModel" :saving="saving" @submit="saveModel" />
    </view>
  </AdminShell>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AdminShell from '../../../components/admin/AdminShell.vue'
import AdminPageHeader from '../../../components/admin/AdminPageHeader.vue'
import ModelForm from '../../../components/admin/ModelForm.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import {
  createModel,
  deleteModel,
  getModels,
  updateModel,
  type ModelPayload,
} from '../../../api/admin'
import { useUserStore } from '../../../store/user'
import type { ModelConfig } from '../../../types'

interface SwitchChangeEvent {
  detail: { value: boolean }
}

interface PickerChangeEvent {
  detail: { value: string | number }
}

const userStore = useUserStore()
const models = ref<ModelConfig[]>([])
const loading = ref(false)
const saving = ref(false)
const formVisible = ref(false)
const editingModel = ref<ModelConfig | null>(null)
const keyword = ref('')
const providerFilter = ref('all')

const providerOptions = computed(() => [
  'all',
  ...Array.from(new Set(models.value.map((model) => model.provider))).sort(),
])
const providerLabels = computed(() => providerOptions.value.map((provider) => (
  provider === 'all' ? '全部服务商' : provider
)))
const providerFilterIndex = computed(() => Math.max(0, providerOptions.value.indexOf(providerFilter.value)))
const filteredModels = computed(() => {
  const query = keyword.value.toLowerCase()
  return models.value.filter((item) => {
    const matchesProvider = providerFilter.value === 'all' || item.provider === providerFilter.value
    const matchesKeyword = !query || [item.name, item.model, item.provider, item.baseUrl]
      .some((value) => value.toLowerCase().includes(query))
    return matchesProvider && matchesKeyword
  })
})

function handleProviderFilterChange(event: PickerChangeEvent): void {
  providerFilter.value = providerOptions.value[Number(event.detail.value)] || 'all'
}

function resetFilters(): void {
  keyword.value = ''
  providerFilter.value = 'all'
}

async function checkAdminAccess(): Promise<boolean> {
  if (!userStore.isLogin) {
    uni.showToast({ title: '请先登录', icon: 'none' })
    uni.reLaunch({ url: '/pages/login/index' })
    return false
  }
  if (!userStore.userInfo) {
    try {
      await userStore.fetchProfile()
    } catch {
      return false
    }
  }
  if (!userStore.isAdmin) {
    uni.showToast({ title: '无权限访问管理后台', icon: 'none' })
    setTimeout(backToChat, 700)
    return false
  }
  return true
}

async function loadModels(): Promise<void> {
  loading.value = true
  try {
    models.value = await getModels()
  } catch {
    // 请求层已统一展示失败原因。
  } finally {
    loading.value = false
  }
}

function openCreate(): void {
  editingModel.value = null
  formVisible.value = true
}

function openEdit(item: ModelConfig): void {
  editingModel.value = { ...item }
  formVisible.value = true
}

async function saveModel(payload: ModelPayload): Promise<void> {
  if (saving.value) return
  saving.value = true
  try {
    if (editingModel.value) {
      await updateModel(editingModel.value.id, payload)
    } else {
      await createModel(payload)
    }
    formVisible.value = false
    uni.showToast({ title: '模型已保存', icon: 'success' })
    await loadModels()
  } catch {
    // 请求层已统一展示失败原因。
  } finally {
    saving.value = false
  }
}

async function toggleModel(item: ModelConfig, event: Event): Promise<void> {
  const checked = (event as unknown as SwitchChangeEvent).detail.value
  const previous = item.enabled
  item.enabled = checked
  try {
    await updateModel(item.id, {
      name: item.name,
      provider: item.provider,
      baseUrl: item.baseUrl,
      apiKey: item.apiKey,
      model: item.model,
      temperature: item.temperature,
      maxTokens: item.maxTokens,
      enabled: item.enabled,
    })
    uni.showToast({ title: item.enabled ? '模型已启用' : '模型已停用', icon: 'none' })
  } catch {
    item.enabled = previous
  }
}

function confirmDelete(item: ModelConfig): void {
  uni.showModal({
    title: '删除模型',
    content: `确定删除“${item.name}”吗？此操作不可恢复。`,
    confirmColor: '#ef5261',
    success: async (result) => {
      if (!result.confirm) return
      try {
        await deleteModel(item.id)
        models.value = models.value.filter((model) => model.id !== item.id)
        uni.showToast({ title: '模型已删除', icon: 'success' })
      } catch {
        // 请求层已统一展示失败原因。
      }
    },
  })
}

function backToChat(): void {
  uni.reLaunch({ url: '/pages/chat/index' })
}

onLoad(async () => {
  if (await checkAdminAccess()) {
    await loadModels()
  }
})
</script>

<style scoped lang="scss">
.admin-page { width: 100%; }

.primary-button,
.secondary-button,
.action-button {
  box-sizing: border-box;
  display: inline-flex;
  min-height: 40px;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin: 0;
  border-radius: var(--radius-md);
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  transition: color var(--duration-fast) var(--ease-standard), background-color var(--duration-fast) var(--ease-standard), border-color var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
}

.primary-button {
  padding: 0 16px;
  border: 1px solid var(--color-primary);
  background: var(--color-primary);
  color: var(--color-surface);
  /* #ifdef H5 */
  &:hover { border-color: var(--color-primary-hover); background: var(--color-primary-hover); }
  /* #endif */
}

.secondary-button {
  padding: 0 16px;
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-secondary);
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}

.search-control {
  box-sizing: border-box;
  display: flex;
  width: min(360px, 100%);
  min-height: 40px;
  align-items: center;
  gap: 9px;
  padding: 0 11px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  color: var(--color-text-tertiary);
  transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard);
  /* #ifdef H5 */
  &:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); }
  /* #endif */
}

.search-input { min-width: 0; height: 38px; flex: 1; color: var(--color-text); font-size: 13px; }
.clear-button { display: flex; width: 40px; height: 40px; flex: none; align-items: center; justify-content: center; margin: 0; padding: 0; border: 0; border-radius: var(--radius-sm); background: transparent; color: var(--color-text-tertiary); line-height: 1; &::after { border: 0; } }

.filter-control {
  box-sizing: border-box;
  display: flex;
  min-width: 142px;
  min-height: 40px;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 0 12px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  color: var(--color-text-secondary);
  font-size: 13px;
}

.result-count { margin-left: auto; color: var(--color-text-tertiary); font-size: 12px; white-space: nowrap; }

.state-panel {
  box-sizing: border-box;
  display: flex;
  min-height: 320px;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  padding: 40px 20px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  text-align: center;
}

.state-icon { display: flex; width: 50px; height: 50px; align-items: center; justify-content: center; margin-bottom: 16px; border-radius: var(--radius-lg); background: var(--color-primary-light); color: var(--color-primary); }
.state-title { margin-top: 14px; color: var(--color-text); font-size: 15px; font-weight: 600; }
.state-description { max-width: 360px; margin-top: 7px; color: var(--color-text-tertiary); font-size: 12px; line-height: 1.6; }
.empty-action { margin-top: 20px; }
.loading-spinner { width: 28px; height: 28px; border: 2px solid var(--color-primary-light); border-top-color: var(--color-primary); border-radius: var(--radius-round); animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }

.data-surface { border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); overflow: hidden; }
.model-grid { display: grid; grid-template-columns: minmax(190px, 1.35fr) minmax(180px, 1.25fr) minmax(130px, 0.8fr) 104px 126px; align-items: center; }
.table-head { min-height: 42px; border-bottom: 1px solid var(--color-border); background: var(--color-surface-muted); color: var(--color-text-secondary); font-size: 12px; font-weight: 500; }
.table-head > text { min-width: 0; padding: 0 12px; }
.table-head > text:first-child { padding-left: 20px; }
.table-head > text:last-child { padding-right: 20px; }
.align-right { text-align: right; }
.model-row { min-height: 78px; border-bottom: 1px solid var(--color-border); transition: background-color var(--duration-fast) var(--ease-standard); &:last-child { border-bottom: 0; } /* #ifdef H5 */ &:hover { background: var(--color-surface-muted); } /* #endif */ }
.table-cell { box-sizing: border-box; min-width: 0; padding: 13px 12px; }
.table-cell:first-child { padding-left: 20px; }
.table-cell:last-child { padding-right: 20px; }
.model-cell { display: flex; align-items: center; }
.model-symbol { display: flex; width: 36px; height: 36px; flex: none; align-items: center; justify-content: center; border-radius: var(--radius-md); background: var(--color-primary-light); color: var(--color-primary); }
.model-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; margin-left: 11px; }
.title-row { display: flex; min-width: 0; align-items: center; flex-wrap: wrap; gap: 7px; }
.model-name { min-width: 0; color: var(--color-text); font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.provider-tag { flex: none; padding: 2px 6px; border: 1px solid var(--color-primary-border); border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); font-size: 10px; line-height: 1.4; text-transform: uppercase; }
.model-identifier { margin-top: 5px; color: var(--color-text-tertiary); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.endpoint-value { display: block; color: var(--color-text-secondary); font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.parameter-values { display: flex; flex-direction: column; gap: 4px; color: var(--color-text-secondary); font-size: 11px; }
.status-cell { display: flex; align-items: center; flex-direction: column; gap: 2px; }
.status-cell switch { transform: scale(0.78); }
.status-text { color: var(--color-success); font-size: 10px; white-space: nowrap; &.muted { color: var(--color-text-tertiary); } }
.row-actions { display: flex; align-items: center; justify-content: flex-end; gap: 4px; }
.action-button { min-height: 40px; padding: 0 8px; border: 1px solid transparent; background: transparent; color: var(--color-text-secondary); font-size: 12px; /* #ifdef H5 */ &:hover { background: var(--color-primary-light); color: var(--color-primary); } /* #endif */ }
.danger-action { /* #ifdef H5 */ &:hover { background: var(--color-danger-light); color: var(--color-danger); } /* #endif */ }
.mobile-label { display: none; }

@media screen and (max-width: 1199px) {
  .data-surface { border: 0; background: transparent; box-shadow: none; overflow: visible; }
  .table-head { display: none; }
  .table-body { display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; }
  .model-row {
    grid-template-columns: minmax(0, 1fr) 90px;
    grid-template-areas: 'model status' 'endpoint endpoint' 'parameter parameter' 'actions actions';
    gap: 14px;
    min-height: 0;
    padding: 16px;
    border: 1px solid var(--color-border);
    border-radius: var(--radius-lg);
    background: var(--color-surface);
    box-shadow: var(--shadow-xs);
  }
  .table-cell, .table-cell:first-child, .table-cell:last-child { padding: 0; }
  .model-cell { grid-area: model; }
  .endpoint-cell { grid-area: endpoint; padding: 11px 12px; border-radius: var(--radius-md); background: var(--color-surface-muted); }
  .parameter-cell { grid-area: parameter; display: flex; align-items: center; justify-content: space-between; gap: 12px; }
  .parameter-values { flex-direction: row; flex-wrap: wrap; justify-content: flex-end; gap: 8px 16px; }
  .status-cell { grid-area: status; align-self: start; }
  .row-actions { grid-area: actions; padding-top: 10px; border-top: 1px solid var(--color-border); }
  .mobile-label { display: block; flex: none; margin-bottom: 5px; color: var(--color-text-tertiary); font-size: 11px; }
  .parameter-cell .mobile-label { margin-bottom: 0; }
  .action-button { padding: 0 12px; }
}

@media screen and (min-width: 1024px) and (max-width: 1199px) {
  .table-body { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}

@media screen and (max-width: 767px) {
  .toolbar { flex-wrap: wrap; }
  .search-control { width: auto; flex: 1 1 260px; }
  .result-count { display: none; }
  .state-panel { min-height: 280px; }
}

@media screen and (max-width: 480px) {
  .primary-button { width: 100%; }
  .toolbar { align-items: stretch; flex-direction: column; }
  .search-control { width: 100%; flex-basis: auto; }
  .filter-control { width: 100%; }
  .model-row { grid-template-columns: minmax(0, 1fr) 72px; padding: 14px; }
  .model-symbol { width: 34px; height: 34px; }
  .model-copy { margin-left: 9px; }
  .parameter-cell { align-items: flex-start; flex-direction: column; }
  .parameter-values { justify-content: flex-start; }
  .empty-action { width: auto; }
}
</style>
