<template>
  <AdminShell active="overview" @back="backToChat">
    <AdminPageHeader title="运行概览" description="查看真实请求、Token 用量与审计事件，不包含演示或估算数据。">
      <template #actions>
        <button class="refresh-button" :disabled="overviewLoading || eventsLoading" @click="refresh">
          <AppIcon name="refresh" :size="16" /><text>刷新</text>
        </button>
      </template>
    </AdminPageHeader>

    <view class="range-bar">
      <view class="range-copy"><text class="range-title">统计周期</text><text class="range-description">同时应用于指标、趋势和事件列表</text></view>
      <view class="range-switch" role="group" aria-label="统计周期">
        <button v-for="option in rangeOptions" :key="option" class="range-button" :class="{ active: days === option }" :disabled="overviewLoading || eventsLoading" @click="changeDays(option)">近 {{ option }} 天</button>
      </view>
    </view>

    <view v-if="overviewError" class="state-card error-state" role="alert">
      <AppIcon name="alert" :size="26" /><text class="state-title">概览加载失败</text><text class="state-description">{{ overviewError }}</text>
      <button class="secondary-button" @click="loadOverview">重试概览</button>
    </view>
    <Loading v-else-if="overviewLoading && !overview" text="正在加载运行数据" :size="26" />

    <template v-else-if="overview">
      <view class="section-toolbar">
        <view class="section-toolbar-copy"><text class="section-toolbar-title">Token 用量统计</text><text class="section-toolbar-description">查看当前周期内真实上报的输入与输出 Token</text></view>
        <button class="primary-action-button" @click="goToModels">
          <AppIcon name="plus" :size="16" /><text>新建模型</text>
        </button>
      </view>
      <view class="stats-grid">
        <view class="stat-card"><view class="stat-icon"><AppIcon name="cpu" :size="20" /></view><text class="stat-label">总 Token</text><text class="stat-value">{{ displayTokenValue(overview.tokenSummary.totalTokens) }}</text><text class="stat-caption">已上报 {{ overview.tokenSummary.reportedRequests }} 次 · 未上报 {{ overview.tokenSummary.unreportedRequests }} 次</text></view>
        <view class="stat-card"><view class="stat-icon purple"><AppIcon name="arrow-up" :size="20" /></view><text class="stat-label">Prompt Token</text><text class="stat-value">{{ displayTokenValue(overview.tokenSummary.promptTokens) }}</text><text class="stat-caption">仅统计供应商实际上报的输入用量</text></view>
        <view class="stat-card"><view class="stat-icon green"><AppIcon name="message" :size="20" /></view><text class="stat-label">Completion Token</text><text class="stat-value">{{ displayTokenValue(overview.tokenSummary.completionTokens) }}</text><text class="stat-caption">仅统计供应商实际上报的输出用量</text></view>
        <view class="stat-card"><view class="stat-icon orange"><AppIcon name="shield" :size="20" /></view><text class="stat-label">用量上报请求</text><text class="stat-value">{{ formatNumber(overview.tokenSummary.reportedRequests) }}</text><text class="stat-caption">另有 {{ formatNumber(overview.tokenSummary.unreportedRequests) }} 次未上报</text></view>
      </view>

      <view class="chart-grid">
        <view class="data-card chart-card">
          <view class="card-heading"><view><text class="card-title">Token 趋势</text><text class="card-description">按日汇总 Prompt 与 Completion</text></view></view>
          <AdminCanvasChart v-if="hasTokenTrend" canvas-id="token-trend-chart" :labels="tokenLabels" :series="tokenSeries" />
          <Empty v-else icon="cpu" :title="tokenEmptyTitle" :description="tokenEmptyDescription" />
        </view>
        <view class="data-card chart-card">
          <view class="card-heading"><view><text class="card-title">活跃趋势</text><text class="card-description">按日统计活跃用户与请求次数</text></view></view>
          <AdminCanvasChart v-if="hasActivityTrend" canvas-id="activity-trend-chart" :labels="activityLabels" :series="activitySeries" />
          <Empty v-else icon="users" title="暂无活跃数据" description="所选周期内还没有已采集的活跃请求。" />
        </view>
        <view class="data-card chart-card module-card">
          <view class="card-heading"><view><text class="card-title">模块调用量</text><text class="card-description">按事件模块汇总请求次数</text></view></view>
          <AdminCanvasChart v-if="hasModuleStats" canvas-id="module-stats-chart" type="bar" :height="moduleChartHeight" :labels="moduleLabels" :series="moduleSeries" />
          <Empty v-else icon="layout" title="暂无模块调用" description="产生真实后台事件后将在这里展示。" />
        </view>
      </view>
    </template>

    <view class="data-card events-card">
      <view class="events-heading"><view><text class="card-title">事件明细</text><text class="card-description">审计用户与后台请求，Token 未上报时明确标记</text></view><text v-if="eventsLoading && events.length" class="updating-label">更新中...</text></view>
      <view class="event-filters">
        <picker :range="userFilterOptions" range-key="label" :disabled="eventsLoading" @change="changeUserFilter">
          <view class="filter-select"><AppIcon name="user" :size="16" /><text>{{ selectedUserLabel }}</text><AppIcon name="chevron-down" :size="14" /></view>
        </picker>
        <picker :range="moduleFilterOptions" range-key="label" :disabled="eventsLoading" @change="changeModuleFilter">
          <view class="filter-select"><AppIcon name="layout" :size="16" /><text>{{ selectedModuleLabel }}</text><AppIcon name="chevron-down" :size="14" /></view>
        </picker>
        <button v-if="eventUserId || eventModule" class="clear-filter-button" :disabled="eventsLoading" @click="clearEventFilters">清除筛选</button>
      </view>

      <view v-if="eventsError" class="event-error" role="alert"><AppIcon name="alert" :size="20" /><text>{{ eventsError }}</text><button class="secondary-button" @click="loadEvents">重试事件</button></view>
      <Loading v-else-if="eventsLoading && events.length === 0" text="正在加载事件明细" :size="24" />
      <Empty v-else-if="events.length === 0" icon="search" :title="eventUserId || eventModule ? '没有匹配的事件' : '暂无事件数据'" :description="eventUserId || eventModule ? '当前用户或模块在所选周期内没有事件，请调整筛选。' : '所选周期内没有已采集的后台事件。'" />

      <template v-else>
        <view class="event-list-scroll" tabindex="0" aria-label="事件明细，可上下滚动">
          <view class="event-table">
            <view class="event-row event-header"><text>时间</text><text>用户</text><text>模块 / 动作</text><text>请求</text><text>状态</text><text>耗时</text><text>Token</text><text class="event-action-column">操作</text></view>
            <view v-for="event in events" :key="event.id" class="event-row event-data-row" role="button" tabindex="0" @click="openEventDetail(event)" @keydown.enter="openEventDetail(event)" @keydown.space.prevent="openEventDetail(event)">
              <text class="event-time">{{ formatDateTime(event.createdAt) }}</text>
              <view class="event-user"><text>{{ eventUserName(event) }}</text><text v-if="event.userId" class="event-subtext">ID: {{ event.userId }}</text></view>
              <view><view class="module-line"><text class="module-tag">{{ moduleLabel(event.module) }}</text><text class="kind-tag">{{ event.kind || '-' }}</text></view><text class="event-action">{{ event.action || '-' }}</text></view>
              <view class="request-info"><text class="request-route"><text class="method">{{ event.method || '-' }}</text>{{ event.route || '-' }}</text><text v-if="event.model" class="event-subtext">{{ event.model }}</text></view>
              <text class="status-code" :class="{ error: event.statusCode >= 400 }">{{ event.statusCode || '-' }}</text>
              <text class="duration">{{ formatDuration(event.durationMs) }}</text>
              <view class="token-info" :class="{ muted: !event.usageReported }"><text>{{ eventTokenText(event) }}</text><text v-if="event.usageReported" class="event-subtext">P {{ formatNumber(event.promptTokens) }} · C {{ formatNumber(event.completionTokens) }}</text></view>
              <view class="event-detail-action"><button class="event-detail-button" aria-label="查看事件详情" @click.stop="openEventDetail(event)"><text>详情</text><AppIcon name="chevron-right" :size="13" /></button></view>
            </view>
          </view>

          <view class="mobile-event-list">
            <view v-for="event in events" :key="event.id" class="event-card" role="button" tabindex="0" @click="openEventDetail(event)" @keydown.enter="openEventDetail(event)" @keydown.space.prevent="openEventDetail(event)">
              <view class="event-card-header"><text class="event-time">{{ formatDateTime(event.createdAt) }}</text><text class="status-code" :class="{ error: event.statusCode >= 400 }">{{ event.statusCode || '-' }}</text></view>
              <view class="event-card-title"><text class="module-tag">{{ moduleLabel(event.module) }}</text><text class="event-action">{{ event.action || event.kind || '-' }}</text></view>
              <view class="event-detail-row"><text>用户</text><text>{{ eventUserName(event) }}</text></view>
              <view class="event-detail-row request-detail"><text>请求</text><text>{{ event.method }} {{ event.route || '-' }}</text></view>
              <view v-if="event.model" class="event-detail-row"><text>模型</text><text>{{ event.model }}</text></view>
              <view class="event-detail-row"><text>耗时</text><text>{{ formatDuration(event.durationMs) }}</text></view>
              <view class="event-detail-row"><text>Token</text><text :class="{ 'unreported-text': !event.usageReported }">{{ eventTokenText(event) }}</text></view>
              <view class="event-card-footer"><text class="mobile-token-detail">{{ event.usageReported ? `Prompt ${formatNumber(event.promptTokens)} · Completion ${formatNumber(event.completionTokens)}` : 'Token 用量未上报' }}</text><button class="event-detail-button" aria-label="查看事件详情" @click.stop="openEventDetail(event)"><text>详情</text><AppIcon name="chevron-right" :size="13" /></button></view>
            </view>
          </view>
        </view>
        <AdminPagination :page="eventPage" :total="eventTotal" :page-size="eventPageSize" :disabled="eventsLoading" @change="changeEventPage" />
      </template>
    </view>

    <AdminModal v-model:visible="eventDetailVisible" title="事件详情" description="查看请求上下文与 Token 上报日志" wide>
      <view v-if="selectedEvent" class="event-detail">
        <view class="event-detail-grid">
          <view class="event-detail-item detail-span-full"><text class="event-detail-label">请求</text><text class="event-detail-value detail-request-value"><text class="detail-method">{{ selectedEvent.method || '-' }}</text>{{ selectedEvent.route || '-' }}</text></view>
          <view class="event-detail-item"><text class="event-detail-label">用户</text><text class="event-detail-value">{{ eventUserName(selectedEvent) }}</text></view>
          <view class="event-detail-item"><text class="event-detail-label">用户 ID</text><text class="event-detail-value">{{ selectedEvent.userId || '-' }}</text></view>
          <view class="event-detail-item"><text class="event-detail-label">模块</text><text class="event-detail-value">{{ moduleLabel(selectedEvent.module) }}（{{ selectedEvent.module || '-' }}）</text></view>
          <view class="event-detail-item"><text class="event-detail-label">动作 / 类型</text><text class="event-detail-value">{{ selectedEvent.action || '-' }} / {{ selectedEvent.kind || '-' }}</text></view>
          <view class="event-detail-item"><text class="event-detail-label">状态</text><text class="status-code" :class="{ error: selectedEvent.statusCode >= 400 }">{{ selectedEvent.statusCode || '-' }}</text></view>
          <view class="event-detail-item"><text class="event-detail-label">耗时</text><text class="event-detail-value">{{ formatDuration(selectedEvent.durationMs) }}</text></view>
          <view class="event-detail-item"><text class="event-detail-label">模型</text><text class="event-detail-value">{{ selectedEvent.model || '-' }}</text></view>
          <view class="event-detail-item"><text class="event-detail-label">用量上报（usageReported）</text><text class="event-detail-value" :class="{ 'unreported-text': !selectedEvent.usageReported }">{{ selectedEvent.usageReported ? '已上报（true）' : '未上报（false）' }}</text></view>
          <view class="event-detail-item detail-span-full"><text class="event-detail-label">事件 ID</text><text class="event-detail-value detail-monospace">{{ selectedEvent.id }}</text></view>
          <view class="event-detail-item detail-span-full"><text class="event-detail-label">时间</text><text class="event-detail-value">{{ formatDateTime(selectedEvent.createdAt, true) }}</text></view>
        </view>

        <view class="detail-section-heading">
          <view><text class="detail-section-title">Token 用量</text><text class="detail-section-description">仅展示事件实际记录，不按字符数估算</text></view>
          <text class="usage-badge" :class="{ unreported: !selectedEvent.usageReported }"><AppIcon :name="selectedEvent.usageReported ? 'check' : 'alert'" :size="13" />{{ selectedEvent.usageReported ? '已上报' : '未上报' }}</text>
        </view>
        <view v-if="!selectedEvent.usageReported" class="usage-notice"><AppIcon name="alert" :size="16" /><text>供应商未上报本次请求用量，以下数值字段仍按事件记录完整展示。</text></view>
        <view class="detail-token-grid">
          <view class="detail-token-card prompt"><view class="detail-token-label"><AppIcon name="arrow-up" :size="15" /><text>Prompt</text></view><text class="detail-token-value">{{ formatNumber(selectedEvent.promptTokens) }}</text><text class="detail-token-unit">promptTokens</text></view>
          <view class="detail-token-card completion"><view class="detail-token-label"><AppIcon name="message" :size="15" /><text>Completion</text></view><text class="detail-token-value">{{ formatNumber(selectedEvent.completionTokens) }}</text><text class="detail-token-unit">completionTokens</text></view>
          <view class="detail-token-card total"><view class="detail-token-label"><AppIcon name="cpu" :size="15" /><text>Total</text></view><text class="detail-token-value">{{ formatNumber(selectedEvent.totalTokens) }}</text><text class="detail-token-unit">totalTokens</text></view>
        </view>

        <view class="token-log-panel">
          <view class="token-log-header"><AppIcon name="cpu" :size="15" /><text>Structured log</text><text class="token-log-format">JSON</text></view>
          <view class="token-log-body">
            <view class="token-log-line"><text class="token-log-key">"prompt_tokens":</text><text class="token-log-number">{{ selectedEvent.promptTokens }},</text></view>
            <view class="token-log-line"><text class="token-log-key">"completion_tokens":</text><text class="token-log-number">{{ selectedEvent.completionTokens }},</text></view>
            <view class="token-log-line"><text class="token-log-key">"total_tokens":</text><text class="token-log-number">{{ selectedEvent.totalTokens }},</text></view>
            <view class="token-log-line"><text class="token-log-key">"usage_reported":</text><text class="token-log-boolean">{{ selectedEvent.usageReported }},</text></view>
            <view class="token-log-line"><text class="token-log-key">"model":</text><text class="token-log-value">"{{ selectedEvent.model || '-' }}",</text></view>
            <view class="token-log-line"><text class="token-log-key">"status":</text><text class="token-log-number">{{ selectedEvent.statusCode }},</text></view>
            <view class="token-log-line"><text class="token-log-key">"response_time":</text><text class="token-log-value">"{{ formatDuration(selectedEvent.durationMs) }}",</text></view>
            <view class="token-log-line"><text class="token-log-key">"latency":</text><text class="token-log-value">"{{ formatDuration(selectedEvent.durationMs) }}",</text></view>
            <view class="token-log-line"><text class="token-log-key">"event_id":</text><text class="token-log-value">"{{ selectedEvent.id }}",</text></view>
            <view class="token-log-line"><text class="token-log-key">"created_at":</text><text class="token-log-value">"{{ selectedEvent.createdAt }}"</text></view>
          </view>
        </view>
      </view>
      <template #footer="{ close }"><button class="secondary-button event-detail-close-button" @click="close">关闭</button></template>
    </AdminModal>
  </AdminShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AdminCanvasChart from '@/components/admin/AdminCanvasChart.vue'
import AdminModal from '@/components/admin/AdminModal.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminShell from '@/components/admin/AdminShell.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import Empty from '@/components/common/Empty.vue'
import Loading from '@/components/common/Loading.vue'
import type { AdminChartSeries } from '@/types'
import { useUserStore } from '@/store/user'
import { getAdminEvents, getAdminOverview, getAdminUsers, type AdminEvent, type AdminOverview, type AdminRangeDays } from '@/api/admin'

const userStore = useUserStore()

interface FilterOption { label: string; value: string }

const rangeOptions: AdminRangeDays[] = [7, 30]
const days = ref<AdminRangeDays>(7)
const overview = ref<AdminOverview | null>(null)
const overviewLoading = ref(false)
const overviewError = ref('')
const events = ref<AdminEvent[]>([])
const eventPage = ref(1)
const eventPageSize = 20
const eventTotal = ref(0)
const eventsLoading = ref(false)
const eventsError = ref('')
const eventDetailVisible = ref(false)
const selectedEvent = ref<AdminEvent | null>(null)
const eventUserId = ref('')
const eventModule = ref('')
const userFilterOptions = ref<FilterOption[]>([{ label: '全部用户', value: '' }])
let overviewRequestId = 0
let eventsRequestId = 0

const moduleFilterOptions = computed<FilterOption[]>(() => {
  const options = (overview.value?.moduleStats || []).map((item) => ({ label: item.label || item.module, value: item.module }))
  if (eventModule.value && !options.some((item) => item.value === eventModule.value)) options.push({ label: eventModule.value, value: eventModule.value })
  return [{ label: '全部模块', value: '' }, ...options]
})
const selectedUserLabel = computed(() => userFilterOptions.value.find((item) => item.value === eventUserId.value)?.label || '全部用户')
const selectedModuleLabel = computed(() => moduleFilterOptions.value.find((item) => item.value === eventModule.value)?.label || eventModule.value || '全部模块')

const tokenLabels = computed(() => (overview.value?.tokenTrend || []).map((item) => item.date.slice(5)))
const activityLabels = computed(() => (overview.value?.activityTrend || []).map((item) => item.date.slice(5)))
const tokenSeries = computed<AdminChartSeries[]>(() => [
  { name: 'Prompt', color: '#8b5cf6', data: (overview.value?.tokenTrend || []).map((item) => item.promptTokens) },
  { name: 'Completion', color: '#14b8a6', data: (overview.value?.tokenTrend || []).map((item) => item.completionTokens) },
  { name: '总量', color: '#4f46e5', data: (overview.value?.tokenTrend || []).map((item) => item.totalTokens) },
])
const activitySeries = computed<AdminChartSeries[]>(() => [
  { name: '活跃用户', color: '#f59e0b', data: (overview.value?.activityTrend || []).map((item) => item.activeUsers) },
  { name: '请求次数', color: '#4f46e5', data: (overview.value?.activityTrend || []).map((item) => item.requestCount) },
])
const moduleLabels = computed(() => (overview.value?.moduleStats || []).map((item) => item.label || item.module))
const moduleSeries = computed<AdminChartSeries[]>(() => [{ name: '调用量', color: '#4f46e5', data: (overview.value?.moduleStats || []).map((item) => item.count) }])
const moduleChartHeight = computed(() => Math.max(150, moduleLabels.value.length * 42))

const hasTokenTrend = computed(() => Boolean(overview.value && overview.value.tokenTrend.length > 0 && (overview.value.tokenSummary.reportedRequests > 0 || overview.value.tokenTrend.some((item) => item.totalTokens > 0))))
const hasActivityTrend = computed(() => Boolean(overview.value?.activityTrend.some((item) => item.activeUsers > 0 || item.requestCount > 0)))
const hasModuleStats = computed(() => Boolean(overview.value?.moduleStats.some((item) => item.count > 0)))
const tokenEmptyTitle = computed(() => overview.value && overview.value.tokenSummary.reportedRequests === 0 && overview.value.tokenSummary.unreportedRequests > 0 ? 'Token 用量未上报' : '暂无 Token 用量数据')
const tokenEmptyDescription = computed(() => overview.value && overview.value.tokenSummary.reportedRequests === 0 && overview.value.tokenSummary.unreportedRequests > 0 ? '所选周期的供应商未返回用量，前端不会按字符数估算。' : '所选周期内没有已上报的 Token 趋势数据。')

function formatNumber(value: number): string {
  return Math.round(Number(value) || 0).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

function displayTokenValue(value: number): string {
  const summary = overview.value?.tokenSummary
  if (summary && summary.reportedRequests === 0 && summary.unreportedRequests > 0) return '未上报'
  return formatNumber(value)
}

function formatDateTime(value: string, withSeconds: boolean = false): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const pad = (part: number) => String(part).padStart(2, '0')
  const seconds = withSeconds ? `:${pad(date.getSeconds())}` : ''
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}${seconds}`
}

function formatDuration(value: number): string {
  if (!Number.isFinite(value)) return '-'
  return value < 1000 ? `${Math.max(0, Math.round(value))} ms` : `${(value / 1000).toFixed(2)} s`
}

function moduleLabel(module: string): string {
  return overview.value?.moduleStats.find((item) => item.module === module)?.label || module || '-'
}

function eventUserName(event: AdminEvent): string {
  if (event.userName) return event.userName
  return event.userId ? `用户 ${event.userId.slice(0, 8)}` : '已删除用户'
}

function eventTokenText(event: AdminEvent): string {
  return event.usageReported ? `${formatNumber(event.totalTokens)} tokens` : '未上报'
}

function openEventDetail(event: AdminEvent): void {
  selectedEvent.value = event
  eventDetailVisible.value = true
}

async function loadOverview(): Promise<void> {
  const requestId = ++overviewRequestId
  overviewLoading.value = true
  overviewError.value = ''
  try {
    const result = await getAdminOverview(days.value)
    if (requestId === overviewRequestId) overview.value = result
  } catch (error) {
    if (requestId === overviewRequestId) {
      overview.value = null
      overviewError.value = error instanceof Error ? error.message : '概览数据加载失败'
    }
  } finally {
    if (requestId === overviewRequestId) overviewLoading.value = false
  }
}

async function loadEvents(): Promise<void> {
  const requestId = ++eventsRequestId
  const requestedPage = eventPage.value
  eventsLoading.value = true
  eventsError.value = ''
  try {
    const result = await getAdminEvents({ days: days.value, userId: eventUserId.value, module: eventModule.value, page: requestedPage, pageSize: eventPageSize })
    if (requestId !== eventsRequestId) return
    events.value = result.list
    eventTotal.value = result.total
    eventPage.value = result.page || requestedPage
  } catch (error) {
    if (requestId === eventsRequestId) {
      events.value = []
      eventTotal.value = 0
      eventsError.value = error instanceof Error ? error.message : '事件数据加载失败'
    }
  } finally {
    if (requestId === eventsRequestId) eventsLoading.value = false
  }
}

async function loadEventUsers(): Promise<void> {
  try {
    const result = await getAdminUsers({ page: 1, pageSize: 100 })
    userFilterOptions.value = [
      { label: '全部用户', value: '' },
      ...result.list.map((user) => ({ label: `${user.nickname}${user.email ? `（${user.email}）` : ''}`, value: user.id })),
    ]
  } catch {
    // 用户筛选项失败不影响概览和事件主体，请求层会提示原因。
  }
}

function changeDays(value: AdminRangeDays): void {
  if (value === days.value) return
  days.value = value
  eventPage.value = 1
  loadOverview()
  loadEvents()
}

function changeUserFilter(event: { detail: { value: string | number } }): void {
  eventUserId.value = userFilterOptions.value[Number(event.detail.value)]?.value || ''
  eventPage.value = 1
  loadEvents()
}

function changeModuleFilter(event: { detail: { value: string | number } }): void {
  eventModule.value = moduleFilterOptions.value[Number(event.detail.value)]?.value || ''
  eventPage.value = 1
  loadEvents()
}

function clearEventFilters(): void {
  eventUserId.value = ''
  eventModule.value = ''
  eventPage.value = 1
  loadEvents()
}

function changeEventPage(page: number): void {
  eventPage.value = page
  loadEvents()
}

async function refresh(): Promise<void> {
  await Promise.all([loadOverview(), loadEvents(), loadEventUsers()])
}

function backToChat(): void {
  uni.reLaunch({ url: '/pages/chat/index' })
}

function goToModels(): void {
  uni.reLaunch({ url: '/pages/admin/models/index' })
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

onMounted(async () => {
  if (await checkAdminAccess()) await refresh()
})
</script>

<style scoped lang="scss">
.refresh-button, .secondary-button, .clear-filter-button { display: inline-flex; min-height: 40px; align-items: center; justify-content: center; gap: 6px; margin: 0; padding: 0 14px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text-secondary); font-size: 12px; line-height: 1; &::after { border: 0; } &[disabled] { opacity: 0.5; } }
.range-bar { display: flex; align-items: center; justify-content: space-between; gap: 20px; margin-bottom: 20px; padding: 14px 16px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); }
.range-copy { display: flex; flex-direction: column; }
.range-title { color: var(--color-text); font-size: 13px; font-weight: 550; }
.range-description { margin-top: 3px; color: var(--color-text-tertiary); font-size: 11px; }
.range-switch { display: flex; gap: 4px; padding: 3px; border-radius: var(--radius-md); background: var(--color-surface-muted); }
.range-button { box-sizing: border-box; display: inline-flex; min-width: 76px; min-height: 36px; align-items: center; justify-content: center; margin: 0; padding: 0 12px; border: 0; border-radius: var(--radius-sm); background: transparent; color: var(--color-text-tertiary); font-size: 12px; line-height: 1; text-align: center; vertical-align: middle; &::after { border: 0; } &.active { background: var(--color-surface); color: var(--color-primary); box-shadow: var(--shadow-xs); font-weight: 550; } }
.section-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin-bottom: 16px; }
.section-toolbar-copy { display: flex; flex-direction: column; }
.section-toolbar-title { color: var(--color-text); font-size: 14px; font-weight: 600; }
.section-toolbar-description { margin-top: 3px; color: var(--color-text-tertiary); font-size: 11px; }
.primary-action-button { display: inline-flex; min-height: 40px; align-items: center; gap: 6px; margin: 0; padding: 0 16px; border: 0; border-radius: var(--radius-md); background: var(--color-primary); color: #fff; font-size: 12px; font-weight: 550; line-height: 1; &::after { border: 0; } }
/* #ifdef H5 */
.primary-action-button:hover { background: var(--color-primary-hover); }
.primary-action-button:active { background: var(--color-primary-active); }
/* #endif */
.stats-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; margin-bottom: 20px; }
.stat-card { display: flex; min-width: 0; flex-direction: column; padding: 20px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
.stat-icon { display: flex; width: 38px; height: 38px; align-items: center; justify-content: center; margin-bottom: 16px; border-radius: var(--radius-md); background: var(--color-primary-light); color: var(--color-primary); &.purple { background: #f1eafe; color: #8b5cf6; } &.green { background: var(--color-success-light); color: var(--color-success); } &.orange { background: var(--color-warning-light); color: var(--color-warning); } }
.stat-label { color: var(--color-text-secondary); font-size: 12px; }
.stat-value { overflow: hidden; margin: 7px 0 6px; color: var(--color-text); font-size: 25px; font-weight: 600; line-height: 1.25; text-overflow: ellipsis; white-space: nowrap; }
.stat-caption { color: var(--color-text-tertiary); font-size: 10px; line-height: 1.5; }
.chart-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; margin-bottom: 20px; }
.data-card { min-width: 0; padding: 20px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
.module-card { grid-column: 1 / -1; }
.card-heading, .events-heading { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; margin-bottom: 18px; }
.card-heading > view, .events-heading > view { display: flex; flex-direction: column; }
.card-title { color: var(--color-text); font-size: 14px; font-weight: 600; }
.card-description { margin-top: 4px; color: var(--color-text-tertiary); font-size: 11px; line-height: 1.5; }
.state-card { display: flex; flex-direction: column; align-items: center; margin-bottom: 20px; padding: 38px 20px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); text-align: center; }
.error-state { border-color: rgba(217, 75, 96, 0.2); color: var(--color-danger); background: var(--color-danger-light); }
.state-title { margin-top: 10px; font-size: 14px; font-weight: 600; }
.state-description { margin: 7px 0 16px; color: var(--color-text-tertiary); font-size: 12px; }
.events-card { margin-bottom: 20px; }
.updating-label { color: var(--color-primary); font-size: 11px; }
.event-filters { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 18px; padding-bottom: 16px; border-bottom: 1px solid var(--color-border); }
.filter-select { display: flex; min-width: 190px; min-height: 40px; align-items: center; gap: 8px; padding: 0 12px; border: 1px solid var(--color-border); border-radius: var(--radius-md); color: var(--color-text-secondary); font-size: 12px; text:nth-child(2) { flex: 1; max-width: 240px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } }
.clear-filter-button { background: transparent; border-color: transparent; color: var(--color-primary); }
.event-error { display: flex; flex-direction: column; align-items: center; gap: 10px; padding: 32px 16px; border-radius: var(--radius-md); background: var(--color-danger-light); color: var(--color-danger); font-size: 12px; text-align: center; }
.event-list-scroll { max-height: 600px; overflow: auto; border-radius: var(--radius-sm); overscroll-behavior: contain; scrollbar-gutter: stable; scrollbar-width: thin; scrollbar-color: var(--color-border-strong) transparent; -webkit-overflow-scrolling: touch; &:focus-visible { outline: 2px solid var(--color-primary-border); outline-offset: -2px; } }
.event-table { min-width: 1028px; }
.event-row { box-sizing: border-box; display: grid; grid-template-columns: 126px minmax(110px, 0.8fr) minmax(120px, 0.9fr) minmax(190px, 1.4fr) 60px 72px minmax(112px, 0.8fr) 76px; gap: 12px; align-items: center; min-width: 1028px; padding: 13px 8px; border-bottom: 1px solid var(--color-border); color: var(--color-text-secondary); font-size: 11px; &:last-child { border-bottom: 0; } }
.event-data-row { cursor: pointer; transition: background-color var(--duration-fast) var(--ease-standard); &:focus-visible { outline: 2px solid var(--color-primary-border); outline-offset: -2px; } }
.event-header { position: sticky; z-index: 2; top: 0; padding-top: 10px; padding-bottom: 10px; background: var(--color-surface-muted); box-shadow: 0 1px 0 var(--color-border); color: var(--color-text-tertiary); font-size: 10px; font-weight: 500; }
.event-action-column { text-align: right; }
.event-detail-action { display: flex; justify-content: flex-end; }
.event-detail-button { box-sizing: border-box; display: inline-flex; min-height: 30px; align-items: center; justify-content: center; gap: 2px; margin: 0; padding: 0 9px; border: 1px solid var(--color-border); border-radius: var(--radius-sm); background: var(--color-surface); color: var(--color-primary); font-size: 10px; line-height: 1; white-space: nowrap; &::after { border: 0; } }
.event-time { color: var(--color-text-tertiary); font-size: 10px; }
.event-user, .request-info, .token-info { display: flex; min-width: 0; flex-direction: column; }
.event-subtext { display: block; overflow: hidden; margin-top: 4px; color: var(--color-text-tertiary); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.module-line { display: flex; align-items: center; gap: 5px; }
.module-tag, .kind-tag { display: inline-flex; padding: 3px 6px; border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); font-size: 9px; }
.kind-tag { background: var(--color-surface-muted); color: var(--color-text-tertiary); }
.event-action { display: block; margin-top: 4px; color: var(--color-text); font-size: 11px; }
.request-route { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.method { margin-right: 6px; color: var(--color-text); font-weight: 600; }
.status-code { display: inline-flex; justify-content: center; padding: 3px 6px; border-radius: var(--radius-sm); background: var(--color-success-light); color: var(--color-success); font-size: 10px; &.error { background: var(--color-danger-light); color: var(--color-danger); } }
.duration { color: var(--color-text-tertiary); }
.token-info { color: var(--color-text); &.muted { color: var(--color-warning); } }
.mobile-event-list { display: none; }
.unreported-text { color: var(--color-warning); }
.event-card-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-top: 12px; padding-top: 12px; border-top: 1px solid var(--color-border); }
.mobile-token-detail { display: block; min-width: 0; flex: 1; color: var(--color-text-tertiary); font-size: 10px; line-height: 1.5; text-align: left; }
.event-detail-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.event-detail-item { display: flex; min-width: 0; flex-direction: column; align-items: flex-start; gap: 6px; padding: 12px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); }
.detail-span-full { grid-column: 1 / -1; }
.event-detail-label { color: var(--color-text-tertiary); font-size: 10px; }
.event-detail-value { color: var(--color-text); font-size: 12px; line-height: 1.6; word-break: break-word; }
.detail-request-value { display: block; }
.detail-method { margin-right: 8px; color: var(--color-primary); font-weight: 600; }
.detail-monospace { font-family: ui-monospace, SFMono-Regular, Consolas, monospace; word-break: break-all; }
.detail-section-heading { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin: 22px 0 12px; & > view { display: flex; min-width: 0; flex-direction: column; } }
.detail-section-title { color: var(--color-text); font-size: 14px; font-weight: 600; }
.detail-section-description { margin-top: 4px; color: var(--color-text-tertiary); font-size: 10px; line-height: 1.5; }
.usage-badge { display: inline-flex; flex: none; align-items: center; gap: 4px; padding: 5px 8px; border-radius: var(--radius-sm); background: var(--color-success-light); color: var(--color-success); font-size: 10px; &.unreported { background: var(--color-warning-light); color: var(--color-warning); } }
.usage-notice { display: flex; align-items: flex-start; gap: 8px; margin-bottom: 12px; padding: 10px 12px; border: 1px solid rgba(217, 158, 46, 0.2); border-radius: var(--radius-md); background: var(--color-warning-light); color: var(--color-warning); font-size: 11px; line-height: 1.6; }
.detail-token-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; margin-bottom: 16px; }
.detail-token-card { min-width: 0; padding: 14px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); &.prompt { border-color: rgba(139, 92, 246, 0.18); background: #faf8ff; color: #8b5cf6; } &.completion { border-color: rgba(20, 184, 166, 0.18); background: #f0fdfa; color: #0f9488; } &.total { border-color: var(--color-primary-border); background: var(--color-primary-light); color: var(--color-primary); } }
.detail-token-label { display: flex; align-items: center; gap: 6px; font-size: 11px; font-weight: 600; }
.detail-token-value { display: block; margin: 10px 0 4px; color: var(--color-text); font-size: 24px; font-weight: 650; line-height: 1.2; overflow-wrap: anywhere; }
.detail-token-unit { display: block; color: var(--color-text-tertiary); font-size: 9px; line-height: 1.4; word-break: break-all; }
.token-log-panel { overflow: hidden; border: 1px solid #273449; border-radius: var(--radius-md); background: #111827; box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.03); }
.token-log-header { display: flex; align-items: center; gap: 7px; padding: 11px 14px; border-bottom: 1px solid #273449; background: #172033; color: #cbd5e1; font-size: 11px; font-weight: 550; }
.token-log-format { margin-left: auto; color: #718096; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 9px; font-weight: 500; }
.token-log-body { overflow-x: auto; padding: 12px 14px 14px; }
.token-log-line { display: flex; min-width: max-content; gap: 10px; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 11px; line-height: 1.9; white-space: nowrap; }
.token-log-key { flex: 0 0 154px; color: #93c5fd; }
.token-log-value { color: #e5e7eb; }
.token-log-number { color: #6ee7b7; }
.token-log-boolean { color: #fbbf24; }
.event-detail-close-button { min-width: 96px; }
/* #ifdef H5 */
.refresh-button:hover:not([disabled]), .secondary-button:hover:not([disabled]) { border-color: var(--color-primary-border); color: var(--color-primary); background: var(--color-primary-light); }
.range-button:hover:not([disabled]):not(.active) { color: var(--color-text); }
.event-list-scroll::-webkit-scrollbar, .token-log-body::-webkit-scrollbar { width: 8px; height: 8px; }
.event-list-scroll::-webkit-scrollbar-thumb, .token-log-body::-webkit-scrollbar-thumb { border: 2px solid transparent; border-radius: 8px; background: var(--color-border-strong); background-clip: padding-box; }
.event-list-scroll::-webkit-scrollbar-track { background: transparent; }
.token-log-body::-webkit-scrollbar-thumb { background: #475569; background-clip: padding-box; }
.event-data-row:hover { background: var(--color-surface-muted); }
.event-detail-button:hover { border-color: var(--color-primary-border); background: var(--color-primary-light); }
.event-card:hover { border-color: var(--color-primary-border); box-shadow: var(--shadow-xs); }
/* #endif */
@media screen and (max-width: 1200px) {
  .stats-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media screen and (max-width: 768px) {
  .range-bar { align-items: flex-start; flex-direction: column; gap: 12px; }
  .range-switch { width: 100%; }
  .range-button { flex: 1; }
  .chart-grid { grid-template-columns: 1fr; }
  .module-card { grid-column: auto; }
  .data-card { padding: 16px; }
  .event-list-scroll { max-height: 65vh; }
  .event-table { display: none; }
  .mobile-event-list { display: flex; flex-direction: column; gap: 12px; padding: 1px; }
  .event-card { padding: 14px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); cursor: pointer; transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); &:focus-visible { outline: 2px solid var(--color-primary-border); outline-offset: 1px; } }
  .event-card-header, .event-card-title, .event-detail-row { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
  .event-card-title { justify-content: flex-start; margin: 12px 0; padding-bottom: 10px; border-bottom: 1px solid var(--color-border); }
  .event-card-title .event-action { margin-top: 0; }
  .event-detail-row { align-items: flex-start; margin-top: 8px; color: var(--color-text-secondary); font-size: 11px; & > text:first-child { flex: none; color: var(--color-text-tertiary); } & > text:last-child { min-width: 0; text-align: right; word-break: break-all; } }
  .filter-select { min-width: 0; width: 100%; }
  .event-filters picker { width: 100%; }
}
@media screen and (max-width: 480px) {
  .stats-grid { grid-template-columns: 1fr; gap: 12px; }
  .stat-card { display: grid; grid-template-columns: 42px 1fr; column-gap: 12px; padding: 16px; }
  .stat-icon { grid-row: 1 / 4; margin-bottom: 0; }
  .stat-value { margin: 4px 0; font-size: 22px; }
  .stat-caption { grid-column: 2; }
  .range-description { line-height: 1.5; }
  .event-detail-grid { grid-template-columns: 1fr; gap: 8px; }
  .detail-span-full { grid-column: auto; }
  .detail-section-heading { align-items: flex-start; gap: 10px; }
  .detail-token-grid { gap: 6px; }
  .detail-token-card { padding: 12px 8px; }
  .detail-token-label { gap: 4px; font-size: 10px; }
  .detail-token-value { font-size: 20px; }
  .detail-token-unit { font-size: 8px; }
  .token-log-key { flex-basis: 132px; }
  .event-detail-close-button { width: 100%; }
}
</style>