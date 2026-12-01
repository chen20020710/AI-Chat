<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import AppIcon from '@/components/common/AppIcon.vue'
import Loading from '@/components/common/Loading.vue'
import Empty from '@/components/common/Empty.vue'
import { getTools } from '@/api/admin'
import { dispatchMCPTool, discoverMCPTools, flattenMCPTools } from '@/api/mcp'
import type { MCPFlattenedTool, MCPDispatchResponse } from '@/api/mcp'
import { buildSchemaFieldList, initSchemaValues, normalizeSchemaValues, type SchemaFieldDef } from '@/utils/mcp-schema'
import { useUserStore } from '@/store/user'
import type { ToolPlugin } from '@/types'

const userStore = useUserStore()

interface ResultState {
  status: 'idle' | 'loading' | 'success' | 'error'
  rawJson: string
  durationMs: number
  errorMessage: string
}

// 基础状态
const tools = ref<ToolPlugin[]>([])
const loadingTools = ref(false)
const discoverLoading = ref(false)
const discoverWarning = ref('')
const discoveredTools = ref<MCPFlattenedTool[]>([])
const manualMode = ref(false)
const toolSearch = ref('')

const selectedToolId = ref('')
const selectedToolIndex = ref(0)

const form = reactive<{ values: Record<string, any>; errors: Record<string, string> }>({ values: {}, errors: {} })
const schemaFields = ref<SchemaFieldDef[]>([])

const result = reactive<ResultState>({
  status: 'idle',
  rawJson: '',
  durationMs: 0,
  errorMessage: '',
})

// Computed
const mcpTools = computed(() => tools.value.filter((t) => t.type === 'mcp' && t.enabled))
const toolOptions = computed(() => {
  if (mcpTools.value.length === 0) return ['没有可用的 MCP 工具']
  return ['请选择 MCP 工具', ...mcpTools.value.map((t) => t.name)]
})
const currentToolPlugin = computed(() => mcpTools.value.find((t) => t.id === selectedToolId.value))

const filteredDiscoveredTools = computed(() => {
  const q = toolSearch.value.trim().toLowerCase()
  if (!q) return discoveredTools.value
  return discoveredTools.value.filter((t) =>
    t.displayName.toLowerCase().includes(q)
    || t.toolDescription.toLowerCase().includes(q)
    || t.serverName.toLowerCase().includes(q),
  )
})

const selectedDiscoveredTool = computed<MCPFlattenedTool | null>(() => discoveredTools.value[selectedToolIndex.value] ?? null)
const canSubmit = computed(() => Boolean(selectedToolId.value && selectedDiscoveredTool.value && !discoverLoading.value))

// Schema
function rebuildSchemaForm(tool: MCPFlattenedTool | null): void {
  if (!tool) { schemaFields.value = []; form.values = {}; form.errors = {}; return }
  const fields = buildSchemaFieldList(tool.toolInputSchema)
  schemaFields.value = fields
  form.values = initSchemaValues(fields)
  form.errors = {}
}
function validateRequired(): boolean {
  form.errors = {}
  let ok = true
  for (const field of schemaFields.value) {
    if (!field.required) continue
    const v = form.values[field.key]
    if (v === '' || v === undefined || v === null) { form.errors[field.key] = '必填'; ok = false }
  }
  return ok
}

function toolHasMCPServers(tool: ToolPlugin): boolean {
  try {
    const c = JSON.parse(tool.config) as Record<string, unknown>
    return typeof c.mcpServers === 'object' && c.mcpServers !== null && Object.keys(c.mcpServers as Record<string, unknown>).length > 0
  } catch { return false }
}
function resetDiscoverState(): void {
  discoverLoading.value = false; discoverWarning.value = ''; discoveredTools.value = []
  selectedToolIndex.value = 0; manualMode.value = false
}
async function runDiscover(toolPluginId: string): Promise<void> {
  if (!toolPluginId) { resetDiscoverState(); return }
  const tool = mcpTools.value.find((t) => t.id === toolPluginId)
  if (!tool) { resetDiscoverState(); return }
  if (!toolHasMCPServers(tool)) {
    discoverWarning.value = '插件未配置 MCP servers。'; discoveredTools.value = []; manualMode.value = true; return
  }
  discoverLoading.value = true; discoverWarning.value = ''
  try {
    const list = flattenMCPTools(await discoverMCPTools(toolPluginId))
    discoveredTools.value = list; manualMode.value = false
    if (list.length === 0) { discoverWarning.value = 'discover 完成但未发现工具。'; manualMode.value = true }
    else { selectedToolIndex.value = 0; rebuildSchemaForm(list[0]) }
  } catch {
    discoverWarning.value = 'MCP 自动发现失败，请检查插件配置。'
    discoveredTools.value = []; manualMode.value = true
  } finally { discoverLoading.value = false }
}

// Events
function handleToolPluginChange(event: { detail: { value: string | number } }) {
  const idx = Number(event.detail.value)
  if (idx === 0) { selectedToolId.value = ''; rebuildSchemaForm(null); discoveredTools.value = []; selectedToolIndex.value = 0; return }
  const tool = mcpTools.value[idx - 1]
  if (tool) { selectedToolId.value = tool.id; void runDiscover(tool.id) }
}
function pickTool(index: number) {
  const entry = discoveredTools.value[index]
  if (entry) { selectedToolIndex.value = index; rebuildSchemaForm(entry) }
}

async function handleSubmit() {
  if (!canSubmit.value || !selectedDiscoveredTool.value) return
  if (!validateRequired()) { uni.showToast({ title: '请填写必填参数', icon: 'none' }); return }
  const args = normalizeSchemaValues(schemaFields.value, form.values)
  if (Object.keys(args).length === 0) { uni.showToast({ title: '请至少填写一个参数', icon: 'none' }); return }

  result.status = 'loading'; result.rawJson = ''; result.errorMessage = ''; result.durationMs = 0
  const tool = selectedDiscoveredTool.value
  const start = Date.now()
  try {
    const resp: MCPDispatchResponse = await dispatchMCPTool({ toolPluginId: selectedToolId.value, toolName: tool.toolName, args })
    result.status = 'success'
    result.durationMs = Date.now() - start
    result.rawJson = buildPrettyJsonForDisplay(resp.rawResult ?? {
      tool: { name: tool.displayName, description: tool.toolDescription },
      args,
      durationMs: resp.durationMs || result.durationMs,
      output: resp.content,
    })
  } catch (err) {
    result.status = 'error'
    result.errorMessage = err instanceof Error ? err.message : '调用失败'
  }
}

/**
 * 把 JSON 数据格式化成 2 空格缩进 + 字符串值里的 \n / \t 等转成真实换行/制表符
 * —— <pre> 渲染时就能看到多行效果，而不是字面量 \n
 *
 * 实现原理：先用 JSON.stringify(root, null, 2) 得到标准缩进 JSON，
 * 然后只在 JSON 字符串值的范围内，把标准转义序列换成真实字符。
 * 字符串边界靠引号识别，转义靠 \ 前缀识别。
 */
function buildPrettyJsonForDisplay(root: any, fallbackText?: string): string {
  if (root === undefined || root === null) root = { content: fallbackText || '' }
  const pretty = JSON.stringify(root, null, 2)
  const out: string[] = []
  let inString = false
  let escaped = false
  for (let i = 0; i < pretty.length; i++) {
    const ch = pretty[i]
    if (!inString) {
      if (ch === '"') inString = true
      out.push(ch)
      continue
    }
    // 字符串内部
    if (escaped) {
      switch (ch) {
        case 'n': out.push('\n'); break
        case 't': out.push('\t'); break
        case 'r': out.push('\r'); break
        case 'b': out.push('\b'); break
        case 'f': out.push('\f'); break
        case '"': out.push('"'); break
        case '\\': out.push('\\'); break
        case '/': out.push('/'); break
        case 'u': {
          // \uXXXX —— 读后面 4 位 hex 转 unicode
          const hex = pretty.substring(i + 1, i + 5)
          const code = parseInt(hex, 16)
          if (!Number.isNaN(code) && hex.length === 4) {
            out.push(String.fromCharCode(code))
            i += 4  // 跳过 4 位 hex
          } else {
            out.push('\\u')
          }
          break
        }
        default: out.push('\\' + ch)
      }
      escaped = false
      continue
    }
    if (ch === '\\') { escaped = true; continue }
    if (ch === '"') { inString = false; out.push(ch); continue }
    out.push(ch)
  }
  return out.join('')
}

function copyResult(text: string) {
  uni.setClipboardData({ data: text, success: () => uni.showToast({ title: '已复制', icon: 'none' }) })
}
function goBack() { uni.navigateBack({ fail: () => uni.reLaunch({ url: '/pages/chat/index' }) }) }

onLoad(() => {
  if (!userStore.isLogin) { uni.showToast({ title: '请先登录', icon: 'none' }); setTimeout(() => uni.reLaunch({ url: '/pages/login/index' }), 600); return }
  void loadTools()
})
onMounted(() => {})
async function loadTools() {
  loadingTools.value = true
  try {
    const list = await getTools(); tools.value = list
    const firstMcp = list.find((t) => t.type === 'mcp' && t.enabled)
    if (firstMcp) { selectedToolId.value = firstMcp.id; void runDiscover(firstMcp.id) }
  } catch { /* request 层已 toast */ } finally { loadingTools.value = false }
}

watch(selectedDiscoveredTool, (tool) => rebuildSchemaForm(tool))
</script>

<template>
  <view class="mcp-lab-page">
    <!-- Header -->
    <view class="mcp-header">
      <button class="back-button" aria-label="返回" @click="goBack">
        <AppIcon name="chevron-left" :size="22" />
      </button>
      <text class="header-title">MCP 试炼场</text>
      <view class="header-spacer" />
    </view>

    <!-- 三列主区域 1:1:3 -->
    <view class="main-grid">
      <!-- 左：工具列表 -->
      <view class="col col-left">
        <view class="panel-section">
          <text class="section-label">选择插件</text>
          <picker mode="selector" :range="toolOptions" :value="selectedToolId ? mcpTools.findIndex(t=>t.id===selectedToolId)+1 : 0" :disabled="loadingTools" @change="handleToolPluginChange">
            <view class="picker-wrap">
              <view class="picker-leading-icon"><AppIcon name="plug" :size="14" /></view>
              <text class="picker-label">{{ currentToolPlugin?.name || '请选择 MCP 工具' }}</text>
              <AppIcon name="chevron-down" :size="13" class="picker-chevron" />
            </view>
          </picker>
        </view>

        <view v-if="discoveredTools.length > 0" class="panel-section">
          <view class="search-wrap">
            <AppIcon name="search" :size="13" class="search-icon" />
            <input v-model="toolSearch" class="search-input" placeholder="搜索工具..." />
          </view>
        </view>

        <scroll-view v-if="currentToolPlugin" scroll-y enhanced class="tool-list" :show-scrollbar="false">
          <view v-if="discoverLoading" class="list-state">
            <Loading text="发现工具" :size="18" />
          </view>
          <view v-else-if="discoverWarning" class="list-state warn">
            <AppIcon name="alert" :size="15" />
            <text>{{ discoverWarning }}</text>
          </view>
          <view v-else-if="filteredDiscoveredTools.length === 0" class="list-state">
            <text>没有匹配的工具</text>
          </view>
          <view v-else class="tool-cards">
            <view
              v-for="(entry, i) in filteredDiscoveredTools"
              :key="`${entry.serverName}-${entry.toolName}`"
              class="tool-card"
              :class="{ selected: entry === discoveredTools[selectedToolIndex] }"
              @click="pickTool(discoveredTools.indexOf(entry))"
            >
              <view class="tool-card-head">
                <text class="tool-name">{{ entry.displayName }}</text>
                <text class="tool-server">{{ entry.serverName }}</text>
              </view>
              <text v-if="entry.toolDescription" class="tool-desc">{{ entry.toolDescription }}</text>
              <AppIcon v-if="entry === discoveredTools[selectedToolIndex]" name="check" :size="13" class="tool-check" />
            </view>
          </view>
        </scroll-view>
        <Empty v-else-if="!loadingTools" icon="plug" title="选择 MCP 插件" description="选择后自动发现工具" />
      </view>

      <!-- 中：参数表单 -->
      <view class="col col-center">
        <view v-if="!selectedDiscoveredTool" class="panel-empty">
          <Empty icon="wrench" title="未选择工具" description="从左侧列表点选工具开始配置" />
        </view>
        <template v-else>
          <view class="tool-header">
            <view class="tool-title-row">
              <text class="tool-title">{{ selectedDiscoveredTool.displayName }}</text>
              <text class="tool-server-tag">{{ selectedDiscoveredTool.serverName }}</text>
            </view>
          </view>
          <scroll-view
            v-if="selectedDiscoveredTool.toolDescription"
            scroll-y
            class="tool-desc-scroll"
            :show-scrollbar="false"
          >
            <text class="tool-desc-long">{{ selectedDiscoveredTool.toolDescription }}</text>
          </scroll-view>

          <scroll-view v-if="schemaFields.length > 0" scroll-y enhanced class="param-scroll" :show-scrollbar="false">
            <text class="param-section-label">输入参数</text>

            <view v-for="field in schemaFields" :key="field.key" class="param-field" :class="{ error: form.errors[field.key] }">
              <view class="param-label-row">
                <text class="param-label">{{ field.description || field.key }}</text>
                <text v-if="field.required" class="param-required">*</text>
              </view>

              <input
                v-if="field.widget === 'text'"
                v-model="form.values[field.key]"
                class="field-input"
                :placeholder="field.placeholder"
                @input="form.errors[field.key] = ''"
              />
              <textarea
                v-else-if="field.widget === 'textarea'"
                v-model="form.values[field.key]"
                class="field-textarea"
                auto-height
                :maxlength="-1"
                :placeholder="field.placeholder"
                @input="form.errors[field.key] = ''"
              />
              <input
                v-else-if="field.widget === 'number'"
                v-model="form.values[field.key]"
                class="field-input"
                type="number"
                :placeholder="field.placeholder"
                @input="form.errors[field.key] = ''"
              />
              <view v-else-if="field.widget === 'boolean'" class="switch-row">
                <text class="switch-value">{{ form.values[field.key] ? 'true' : 'false' }}</text>
                <switch :checked="!!form.values[field.key]" color="#5965E8" @change="(e: any) => form.values[field.key] = e.detail.value" />
              </view>
              <picker
                v-else-if="field.widget === 'enum'"
                mode="selector"
                :range="field.enumOptions"
                :value="Math.max(0, field.enumOptions.indexOf(String(form.values[field.key])))"
                @change="(e: any) => form.values[field.key] = field.enumOptions[Number(e.detail.value)]"
              >
                <view class="field-picker">{{ form.values[field.key] || field.enumOptions[0] }}</view>
              </picker>
              <textarea
                v-else-if="field.widget === 'array-json' || field.widget === 'object-json'"
                v-model="form.values[field.key]"
                class="field-textarea json"
                auto-height
                :maxlength="-1"
                :placeholder="field.placeholder"
              />
              <input v-else v-model="form.values[field.key]" class="field-input" :placeholder="field.placeholder" />

              <view class="param-foot">
                <text class="param-key">{{ field.key }}</text>
                <text v-if="form.errors[field.key]" class="param-error">{{ form.errors[field.key] }}</text>
              </view>
            </view>
          </scroll-view>
          <view v-else class="panel-empty panel-empty-sm">
            <Empty icon="sparkles" title="该工具无输入参数" description="直接点击 Call Again 调用" />
          </view>

          <view class="action-bar">
            <button class="submit-btn" :disabled="!canSubmit || result.status === 'loading'" @click="handleSubmit">
              <text>{{ result.status === 'loading' ? '执行中…' : 'Call Again' }}</text>
              <AppIcon v-if="result.status !== 'loading'" name="send" :size="14" />
            </button>
          </view>
        </template>
      </view>

      <!-- 右：工具结果（只保留 JSON 一种格式） -->
      <view class="col col-right">
        <view class="result-header">
          <view class="result-title-row">
            <view class="result-status" :class="result.status">
              <view v-if="result.status === 'loading'" class="result-spinner" />
              <AppIcon v-else-if="result.status === 'success'" name="check" :size="14" />
              <AppIcon v-else-if="result.status === 'error'" name="alert" :size="14" />
              <AppIcon v-else name="bot" :size="14" />
            </view>
            <text class="result-title">
              {{ result.status === 'idle' ? '等待调用' : result.status === 'loading' ? '工具执行中' : result.status === 'success' ? '执行成功' : '执行失败' }}
            </text>
            <text v-if="result.durationMs" class="result-duration">· {{ result.durationMs }}ms</text>
          </view>
          <button
            v-if="result.status === 'success' && result.rawJson"
            class="result-copy-btn"
            @click="copyResult(result.rawJson)"
          >
            <AppIcon name="copy" :size="12" /><text>复制</text>
          </button>
        </view>

        <scroll-view scroll-y enhanced class="result-scroll" :show-scrollbar="false">
          <view v-if="result.status === 'idle'" class="result-empty">
            <Empty icon="bot" title="工具结果" description="调用后结果会在这里显示" />
          </view>
          <view v-else-if="result.status === 'loading'" class="result-loading">
            <Loading text="工具执行中，请稍候" :size="22" />
          </view>
          <view v-else-if="result.status === 'error'" class="result-error">
            <text class="result-error-title">调用失败</text>
            <text class="result-error-msg">{{ result.errorMessage }}</text>
          </view>
          <pre v-else-if="result.rawJson" class="result-json">{{ result.rawJson }}</pre>
          <view v-else class="result-empty"><text>(工具返回了空内容)</text></view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>

<style scoped lang="scss">
.mcp-lab-page {
  display: flex; flex-direction: column;
  width: 100%; height: 100vh;
  padding-top: var(--status-bar-height, 0px);
  background: var(--color-surface);
}

.mcp-header {
  display: flex; flex-shrink: 0; align-items: center; height: 52px;
  padding: 0 12px; border-bottom: 1px solid var(--color-border); background: var(--color-surface);
}
.back-button { display: flex; align-items: center; justify-content: center; width: 38px; height: 38px; margin: 0; padding: 0; border: 0; border-radius: var(--radius-md); color: var(--color-text-secondary); background: transparent; &::after { border: 0; } }
.header-title { flex: 1; margin-left: 4px; font-size: 15px; font-weight: 600; color: var(--color-text); }
.header-spacer { width: 38px; }

/* 三列 1:1:3 */
.main-grid {
  display: grid;
  grid-template-columns: 1fr 1fr 3fr;
  gap: 0;
  flex: 1; min-height: 0;
  border-top: 1px solid var(--color-border);
}
.col { display: flex; flex-direction: column; min-height: 0; min-width: 0; border-right: 1px solid var(--color-border); &:last-child { border-right: 0; } }
.col-left { background: var(--color-surface-muted); }
.col-center { background: var(--color-surface); }
.col-right { background: var(--color-surface-muted); }

/* ===== 左 ===== */
.panel-section { padding: 12px; }
.section-label { display: block; margin-bottom: 6px; font-size: 11px; color: var(--color-text-tertiary); font-weight: 500; }
.picker-wrap { display: flex; align-items: center; gap: 8px; min-height: 32px; padding: 0 10px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); }
.picker-leading-icon { display: flex; width: 22px; height: 22px; align-items: center; justify-content: center; border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); }
.picker-label { flex: 1; min-width: 0; font-size: 12px; color: var(--color-text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.picker-chevron { color: var(--color-text-tertiary); flex: none; }

.search-wrap { display: flex; align-items: center; gap: 6px; padding: 0 10px; height: 32px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); }
.search-icon { color: var(--color-text-tertiary); flex: none; }
.search-input { flex: 1; min-width: 0; font-size: 12px; color: var(--color-text); background: transparent; }

.tool-list { flex: 1; min-height: 0; padding: 4px 8px 8px; }
.list-state { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; padding: 24px 8px; color: var(--color-text-tertiary); font-size: 12px; text-align: center; &.warn { color: var(--color-danger); } }

.tool-cards { display: flex; flex-direction: column; gap: 6px; }
.tool-card {
  position: relative; padding: 10px 12px; border-radius: var(--radius-md); border: 1px solid transparent; background: var(--color-surface);
  transition: border-color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard);
  &.selected { border-color: var(--color-primary); background: var(--color-primary-light); }
  .tool-card-head { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
  .tool-name { font-size: 12px; font-weight: 600; color: var(--color-text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tool-server { font-size: 10px; color: var(--color-text-tertiary); padding: 1px 6px; border-radius: 10px; background: var(--color-surface-muted); }
  .tool-desc { display: block; font-size: 11px; color: var(--color-text-secondary); line-height: 1.45; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
  .tool-check { position: absolute; top: 8px; right: 8px; color: var(--color-primary); }
}

/* ===== 中 ===== */
.panel-empty { flex: 1; display: flex; align-items: center; justify-content: center; padding: 24px; }
.panel-empty-sm { padding: 16px 8px; }

.tool-header { flex-shrink: 0; padding: 12px 16px; border-bottom: 1px solid var(--color-border); background: var(--color-surface); }
.tool-title-row { display: flex; align-items: center; gap: 8px; }
.tool-title { font-size: 14px; font-weight: 700; color: var(--color-text); }
.tool-server-tag { font-size: 10px; padding: 2px 8px; border-radius: 10px; background: var(--color-primary-light); color: var(--color-primary); flex-shrink: 0; }

.tool-desc-scroll { flex: 0 0 20%; min-height: 40px; border-bottom: 1px dashed var(--color-border); background: var(--color-surface-muted); padding: 8px 16px; }
.tool-desc-long { display: block; font-size: 11px; color: var(--color-text-secondary); line-height: 1.55; }

.param-scroll { flex: 1; min-height: 0; padding: 12px 16px; overflow-x: hidden; }
.param-section-label { display: block; margin-bottom: 10px; font-size: 11px; color: var(--color-text-tertiary); font-weight: 600; letter-spacing: 0.4px; }

.param-field { margin-bottom: 12px; }
.param-label-row { display: flex; align-items: center; gap: 4px; margin-bottom: 5px; }
.param-label { font-size: 12px; color: var(--color-text); }
.param-required { color: var(--color-danger); font-size: 13px; line-height: 1; }

.field-input, .field-textarea, .field-picker {
  width: 100%; box-sizing: border-box;
  border: 1px solid var(--color-border); border-radius: var(--radius-md);
  font-size: 12px; color: var(--color-text); background: var(--color-surface-muted);
  transition: border-color var(--duration-fast) var(--ease-standard);
}
.field-input { height: 34px; padding: 0 10px; }
.field-textarea { min-height: 56px; padding: 7px 10px; line-height: 1.5; }
.field-textarea.json { font-family: ui-monospace, monospace; font-size: 11px; }
.field-picker { display: flex; align-items: center; min-height: 34px; padding: 0 10px; }
.param-field.error .field-input, .param-field.error .field-textarea { border-color: var(--color-danger); }

.switch-row { display: flex; align-items: center; justify-content: space-between; gap: 12px; min-height: 34px; padding: 0 10px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); }
.switch-value { font-family: ui-monospace, monospace; font-size: 11px; color: var(--color-text-secondary); }

.param-foot { display: flex; justify-content: space-between; align-items: center; margin-top: 3px; }
.param-key { font-size: 10px; color: var(--color-text-tertiary); font-family: ui-monospace, monospace; }
.param-error { font-size: 10px; color: var(--color-danger); }

.action-bar { padding: 10px 16px; border-top: 1px solid var(--color-border); background: var(--color-surface); }
.submit-btn {
  display: flex; align-items: center; justify-content: center; gap: 8px;
  width: 100%; min-height: 40px; margin: 0; padding: 0;
  border: 0; border-radius: var(--radius-md);
  font-size: 12px; font-weight: 600; color: #fff; background: var(--color-primary);
  transition: background var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &[disabled] { opacity: 0.5; background: var(--color-border-strong); color: var(--color-text-tertiary); }
}

/* ===== 右 ===== */
.result-header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 10px 14px; border-bottom: 1px solid var(--color-border); background: var(--color-surface);
}
.result-title-row { display: flex; align-items: center; gap: 8px; }
.result-status {
  display: flex; align-items: center; justify-content: center;
  width: 20px; height: 20px; flex: none; border-radius: 50%;
  &.loading { color: var(--color-primary); }
  &.success { color: var(--color-success); }
  &.error { color: var(--color-danger); }
  &.idle { color: var(--color-text-tertiary); }
}
.result-spinner { width: 12px; height: 12px; border: 2px solid var(--color-border); border-top-color: var(--color-primary); border-radius: 50%; animation: discover-spin 0.7s linear infinite; }
@keyframes discover-spin { to { transform: rotate(360deg); } }
.result-title { font-size: 12px; font-weight: 600; color: var(--color-text); }
.result-duration { font-size: 10px; color: var(--color-text-tertiary); }

.result-copy-btn {
  display: flex; align-items: center; gap: 4px;
  min-height: 24px; margin: 0; padding: 0 8px;
  border: 1px solid var(--color-border); border-radius: var(--radius-sm);
  font-size: 10px; color: var(--color-text-secondary); background: var(--color-surface-muted);
  &::after { border: 0; }
}

.result-scroll { flex: 1; min-height: 0; padding: 12px 14px; overflow-x: hidden; }
.result-empty { display: flex; flex: 1; flex-direction: column; align-items: center; justify-content: center; padding: 24px 12px; }
.result-loading { display: flex; align-items: center; justify-content: center; padding: 40px 0; }
.result-error { padding: 14px; border: 1px solid rgba(220, 68, 76, 0.2); border-radius: var(--radius-md); background: rgba(220, 68, 76, 0.05); }
.result-error-title { display: block; font-size: 12px; font-weight: 600; color: var(--color-danger); margin-bottom: 6px; }
.result-error-msg { font-size: 11px; color: var(--color-text-secondary); line-height: 1.6; word-break: break-all; }
.result-json {
  margin: 0; padding: 10px;
  border-radius: var(--radius-md);
  font-family: ui-monospace, Consolas, SFMono-Regular, monospace;
  font-size: 11px; line-height: 1.55;
  color: var(--color-text-secondary); background: var(--color-surface);
  white-space: pre-wrap; word-break: break-all;
}

/* 响应式 */
@media screen and (max-width: 1024px) {
  .main-grid { grid-template-columns: 200px 1fr 2fr; }
}
@media screen and (max-width: 767px) {
  .main-grid { grid-template-columns: 1fr; grid-template-rows: auto 1fr auto; }
  .col { border-right: 0; border-bottom: 1px solid var(--color-border); }
  .col-left { max-height: 35vh; }
  .col-right { max-height: 40vh; }
}
</style>
