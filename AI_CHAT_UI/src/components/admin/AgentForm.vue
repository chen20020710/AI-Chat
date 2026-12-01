<template>
  <AdminModal v-model:visible="modalVisible" :title="agent ? '编辑智能体' : '新建智能体'" description="配置智能体身份、提示词与可调用的能力" :saving="saving" wide @submit="submit">
    <view class="form-section">
      <view class="section-heading">
        <view class="section-title-row"><view class="section-icon"><AppIcon name="settings" :size="16" /></view><text class="section-title">基本配置</text></view>
        <text class="section-caption">设置智能体展示信息与默认模型</text>
      </view>
      <view class="field-grid">
        <view class="form-field" :class="{ 'has-error': errors.name }">
          <text class="field-label required">名称</text>
          <input v-model.trim="form.name" class="field-input" placeholder="请输入智能体名称" @input="errors.name = ''" />
          <text v-if="errors.name" class="field-error">{{ errors.name }}</text>
        </view>
        <view class="form-field">
          <text class="field-label">描述</text>
          <input v-model.trim="form.description" class="field-input" placeholder="简要说明智能体用途" />
        </view>
      </view>
      <view class="form-field">
        <text class="field-label">头像 URL</text>
        <input v-model.trim="form.avatar" class="field-input" placeholder="https://...（可选）" />
        <text class="field-help">建议使用正方形图片；留空时显示默认智能体图标。</text>
      </view>
      <view class="field-grid">
        <view v-if="form.type !== 'mcp'" class="form-field" :class="{ 'has-error': errors.modelId }">
          <text class="field-label required">绑定模型</text>
          <picker class="model-picker" mode="selector" :range="modelNames" :value="modelIndex" @change="handleModelChange">
            <view class="picker-value model-picker-value" :class="{ placeholder: !form.modelId }">
              <view class="picker-main">
                <view class="picker-leading-icon"><AppIcon name="cpu" :size="16" /></view>
                <text class="picker-label">{{ modelNames[modelIndex] }}</text>
              </view>
              <view class="picker-chevron"><AppIcon name="chevron-down" :size="16" /></view>
            </view>
          </picker>
          <text v-if="errors.modelId" class="field-error">{{ errors.modelId }}</text>
        </view>
        <view class="form-field">
          <text class="field-label">类型</text>
          <picker mode="selector" :range="typeOptions" range-key="label" :value="typeIndex" @change="handleTypeChange">
            <view class="picker-value"><text>{{ getTypeLabel(form.type) }}</text><AppIcon name="chevron-down" :size="16" /></view>
          </picker>
          <text class="field-help">{{ form.type === 'mcp' ? '直接转发给 MCP 工具，不经过 LLM' : '用于区分平台内置与外部智能体。' }}</text>
        </view>
      </view>

      <!-- MCP 专属配置 -->
      <view v-if="form.type === 'mcp'" class="mcp-config-block">
        <!-- discover warning banner -->
        <view v-if="mcpDiscoverWarning" class="mcp-warning">
          <AppIcon name="alert" :size="14" />
          <text>{{ mcpDiscoverWarning }}</text>
        </view>
        <view v-if="mcpNoServersWarning" class="mcp-warning mcp-warning--info">
          <AppIcon name="info" :size="14" />
          <text>{{ mcpNoServersWarning }}</text>
        </view>

        <view class="field-grid">
          <view class="form-field" :class="{ 'has-error': errors.toolPlugin }">
            <text class="field-label required">MCP 工具插件</text>
            <picker mode="selector" :range="mcpToolNames" :value="mcpToolIndex" :disabled="mcpDiscoverLoading" @change="handleMCPPToolChange">
              <view class="picker-value" :class="{ placeholder: !form.config?.toolPlugin }">
                <text>{{ mcpToolNames[mcpToolIndex] }}</text>
                <AppIcon name="chevron-down" :size="16" />
              </view>
            </picker>
            <text v-if="errors.toolPlugin" class="field-error">{{ errors.toolPlugin }}</text>
            <text class="field-help">选择后自动发现可用工具。</text>
          </view>

          <!-- 远程工具名 -->
          <view class="form-field" :class="{ 'has-error': errors.toolName }">
            <view class="label-row">
              <text class="field-label required">远程工具名</text>
              <label v-if="!mcpDiscoverLoading && mcpDiscoveredTools.length > 0" class="mcp-toggle">
                <checkbox :checked="mcpManualToolName" color="#5965E8" @change="toggleManualToolName" />
                <text>手动输入</text>
              </label>
            </view>

            <!-- discover 中：loading -->
            <view v-if="mcpDiscoverLoading" class="mcp-loading-inline">
              <view class="mcp-spinner" />
              <text>正在发现 MCP 工具…</text>
            </view>

            <!-- picker 模式 -->
            <picker
              v-else-if="!mcpManualToolName && mcpDiscoveredTools.length > 0"
              mode="selector"
              :range="mcpToolPickerLabels"
              :value="mcpToolPickerIndex"
              @change="handleMCPToolChange"
            >
              <view class="picker-value" :class="{ placeholder: !form.config?.toolName }">
                <text>{{ mcpToolPickerLabels[mcpToolPickerIndex] }}</text>
                <AppIcon name="chevron-down" :size="16" />
              </view>
            </picker>

            <!-- 手动输入 / discover 失败降级 -->
            <input
              v-else
              v-model.trim="form.config!.toolName"
              class="field-input"
              :placeholder="mcpDiscoveredTools.length === 0 && !mcpDiscoverLoading ? 'discover 不可用，请手动填写' : 'chat / query / direct_chat'"
              @input="errors.toolName = ''"
            />

            <text v-if="errors.toolName" class="field-error">{{ errors.toolName }}</text>
            <text v-if="mcpSelectedToolDescription" class="field-help mcp-tool-desc">
              {{ mcpSelectedToolDescription }}
            </text>
            <text v-else class="field-help">MCP 服务端暴露的工具名称。</text>
          </view>
        </view>

        <!-- 参数键名 -->
        <view class="form-field">
          <view class="label-row">
            <text class="field-label">参数键名</text>
            <label v-if="mcpSchemaParamNames.length > 0" class="mcp-toggle">
              <checkbox :checked="mcpManualArgKey" color="#5965E8" @change="toggleManualArgKey" />
              <text>手动输入</text>
            </label>
          </view>

          <picker
            v-if="!mcpManualArgKey && mcpSchemaParamNames.length > 0"
            mode="selector"
            :range="['(不使用消息参数)', ...mcpSchemaParamNames]"
            :value="mcpArgKeyPickerIndex"
            @change="handleMCPArgKeyChange"
          >
            <view class="picker-value" :class="{ placeholder: !form.config?.toolArgKey }">
              <text>{{ form.config?.toolArgKey || '(不使用消息参数)' }}</text>
              <AppIcon name="chevron-down" :size="16" />
            </view>
          </picker>
          <input
            v-else
            v-model.trim="form.config!.toolArgKey"
            class="field-input"
            placeholder="message"
          />
          <text class="field-help">用户输入将作为 JSON 的该键值传递给工具，默认为 message。</text>
        </view>
      </view>
      <view class="switch-field">
        <view class="switch-copy"><text class="field-label">启用智能体</text><text class="field-help">启用后，用户可以在对话中选择该智能体。</text></view>
        <switch :checked="form.enabled" color="#5965E8" @change="handleEnabledChange" />
      </view>
    </view>

    <view class="form-section">
      <view class="section-heading">
        <view class="section-title-row"><view class="section-icon"><AppIcon name="brain" :size="16" /></view><text class="section-title">系统提示词</text></view>
        <text class="section-caption">明确智能体的角色、任务、事实边界与输出要求</text>
      </view>
      <view class="form-field prompt-field">
        <view class="label-row"><text class="field-label">系统提示词</text><text class="character-count">{{ form.systemPrompt.length }} / 4000</text></view>
        <textarea v-model="form.systemPrompt" class="field-textarea prompt-textarea" maxlength="4000" auto-height placeholder="请输入系统提示词，建议包含角色定位、任务目标、事实边界与输出要求。" />
        <text class="field-help">请说明角色、任务、事实边界和输出要求；提示词会作为系统指令发送，请勿填入账号密钥等敏感信息。</text>
      </view>
    </view>

    <view class="form-section capability-section">
      <view class="section-heading">
        <view class="section-title-row"><view class="section-icon"><AppIcon name="wrench" :size="16" /></view><text class="section-title">能力绑定</text></view>
        <text class="section-caption">选择该智能体执行任务时可调用的工具插件</text>
      </view>
      <view v-if="form.type === 'builtin'" class="form-field tools-field">
        <view class="label-row"><text class="field-label">工具插件（多选）</text><text class="selection-count">已选 {{ form.tools.length }} 项</text></view>
        <checkbox-group class="tool-options" @change="handleToolsChange">
          <label v-for="tool in tools" :key="tool.id" class="tool-option" :class="{ checked: form.tools.includes(tool.id) }">
            <checkbox :value="tool.id" :checked="form.tools.includes(tool.id)" color="#5965E8" />
            <view class="tool-info">
              <view class="tool-title-row"><text class="tool-name">{{ tool.name }}</text><text class="tool-type">{{ getToolTypeLabel(tool.type) }}</text></view>
              <text class="tool-description">{{ tool.description || getToolTypeLabel(tool.type) }}</text>
              <text v-if="toolStatuses[tool.id]" class="tool-status" :class="{ 'is-disabled': !tool.enabled }">{{ toolStatuses[tool.id] }}</text>
            </view>
            <view v-if="form.tools.includes(tool.id)" class="checked-icon"><AppIcon name="check" :size="15" /></view>
          </label>
          <view v-if="tools.length === 0" class="empty-tools"><AppIcon name="wrench" :size="20" /><text>暂无可选工具，请先在工具插件中创建。</text></view>
        </checkbox-group>
      </view>
      <view v-else-if="form.type === 'mcp'" class="empty-tools"><AppIcon name="plug" :size="20" /><text>MCP 智能体直接转发到指定工具，无需绑定额外平台工具。</text></view>
      <view v-else class="empty-tools"><AppIcon name="wrench" :size="20" /><text>仅内置智能体支持平台工具；第三方智能体由其 webhook 服务自行处理。</text></view>
    </view>
  </AdminModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import AdminModal from './AdminModal.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { AgentPayload } from '../../api/admin'
import { discoverMCPTools, flattenMCPTools } from '../../api/mcp'
import type { MCPDiscoverResult, MCPFlattenedTool } from '../../api/mcp'
import { extractSchemaParamNames, guessMessageParamName } from '../../utils/mcp-schema'
import type { Agent, ModelConfig, ToolPlugin } from '../../types'

interface PickerChangeEvent { detail: { value: string | number } }
interface CheckboxGroupChangeEvent { detail: { value: string[] } }
interface SwitchChangeEvent { detail: { value: boolean } }

const props = withDefaults(defineProps<{ visible?: boolean; agent?: Agent | null; saving?: boolean; models?: ModelConfig[]; tools?: ToolPlugin[] }>(), {
  visible: false,
  agent: null,
  saving: false,
  models: () => [],
  tools: () => [],
})
const emit = defineEmits<{
  (event: 'update:visible', value: boolean): void
  (event: 'submit', payload: AgentPayload): void
}>()
const DEFAULT_SYSTEM_PROMPT = `角色：你是一名严谨、友好的中文智能助手。
任务：准确理解并完成用户请求，按需调用已绑定且可用的工具。
事实边界：仅依据已知事实和工具真实返回作答，不编造信息、调用过程或结果；不确定或失败时如实说明。
输出要求：使用简洁中文，先给结论，必要时分点说明步骤与依据。`
const typeOptions: Array<{ label: string; value: Agent['type'] }> = [
  { label: '内置', value: 'builtin' },
  { label: '第三方', value: 'thirdparty' },
  { label: 'MCP 直接对话', value: 'mcp' },
]
function getTypeLabel(type: Agent['type']): string {
  return typeOptions.find((o) => o.value === type)?.label ?? type
}
const toolTypeLabels: Record<ToolPlugin['type'], string> = {
  function: '本地函数',
  mcp: 'MCP',
  http: 'HTTP',
}
const form = reactive<AgentPayload>(createDefaultForm())
const errors = reactive({ name: '', modelId: '', toolPlugin: '', toolName: '' })

// ---- MCP discover 状态 ----
const mcpDiscoverLoading = ref(false)
const mcpDiscoverWarning = ref('')          // discover 失败的 warning（降级提示）
const mcpNoServersWarning = ref('')          // config 里没配 mcpServers 的 info
const mcpDiscoverResult = ref<MCPDiscoverResult | null>(null)
const mcpDiscoveredTools = ref<MCPFlattenedTool[]>([])
const mcpManualToolName = ref(false)
const mcpManualArgKey = ref(false)

const mcpToolPickerLabels = computed(() => {
  if (mcpDiscoveredTools.value.length === 0) return []
  return mcpDiscoveredTools.value.map((t) => {
    const dupName = mcpDiscoveredTools.value.filter((x) => x.displayName === t.displayName).length > 1
    return dupName ? `${t.displayName} (${t.serverName})` : t.displayName
  })
})
const mcpToolPickerIndex = computed(() => {
  const idx = mcpDiscoveredTools.value.findIndex(
    (t) => t.toolName === form.config?.toolName,
  )
  return idx < 0 ? 0 : idx
})
const mcpSelectedTool = computed<MCPFlattenedTool | null>(() => {
  if (mcpDiscoveredTools.value.length === 0) return null
  const idx = mcpDiscoveredTools.value.findIndex(
    (t) => t.toolName === form.config?.toolName,
  )
  return idx < 0 ? mcpDiscoveredTools.value[0] : mcpDiscoveredTools.value[idx]
})
const mcpSelectedToolDescription = computed(() => mcpSelectedTool.value?.toolDescription || '')

const mcpSchemaParamNames = computed(() => {
  const t = mcpSelectedTool.value
  if (!t) return []
  return extractSchemaParamNames(t.toolInputSchema)
})
const mcpArgKeyPickerIndex = computed(() => {
  const keys = mcpSchemaParamNames.value
  if (!form.config?.toolArgKey) return 0
  const idx = keys.indexOf(form.config.toolArgKey)
  return idx < 0 ? 0 : idx + 1
})
const modalVisible = computed({
  get: () => props.visible,
  set: (value: boolean) => { if (value) emit('update:visible', true); else close() },
})
const modelNames = computed(() => ['请选择模型', ...props.models.map((model) => model.name)])
const modelIndex = computed(() => {
  const index = props.models.findIndex((model) => model.id === form.modelId)
  return index < 0 ? 0 : index + 1
})
const typeIndex = computed(() => typeOptions.findIndex((o) => o.value === form.type))
const mcpTools = computed(() => props.tools.filter((t) => t.type === 'mcp'))
const mcpToolNames = computed(() => ['请选择 MCP 工具插件', ...mcpTools.value.map((t) => t.name)])
const mcpToolIndex = computed(() => {
  const idx = mcpTools.value.findIndex((t) => t.id === form.config?.toolPlugin)
  return idx < 0 ? 0 : idx + 1
})
const toolStatuses = computed<Record<string, string>>(() => {
  const statuses: Record<string, string> = {}
  for (const tool of props.tools) {
    if (!tool.enabled) statuses[tool.id] = '停用'
    else if (!isToolConfigComplete(tool)) statuses[tool.id] = '配置不完整，不会执行'
  }
  return statuses
})

function getToolTypeLabel(type: ToolPlugin['type']): string { return toolTypeLabels[type] }
function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}
function isToolConfigComplete(tool: ToolPlugin): boolean {
  try {
    const config: unknown = JSON.parse(tool.config)
    if (!isRecord(config)) return false
    if (tool.type === 'function') {
      return typeof config.handler === 'string' && config.handler.trim().length > 0 && isRecord(config.parametersSchema)
    }
    if (tool.type === 'mcp') return isRecord(config.mcpServers) && Object.keys(config.mcpServers).length > 0
    return typeof config.endpoint === 'string' && config.endpoint.trim().length > 0
  } catch {
    return false
  }
}
function createDefaultForm(): AgentPayload {
  return {
    name: '',
    description: '',
    avatar: '',
    modelId: '',
    systemPrompt: DEFAULT_SYSTEM_PROMPT,
    tools: [],
    type: 'builtin',
    enabled: true,
    config: { toolPlugin: '', toolName: '', toolArgKey: 'message' },
  }
}
function resetForm(): void {
  errors.name = ''
  errors.modelId = ''
  errors.toolPlugin = ''
  errors.toolName = ''
  resetMCPDiscoverState()
  if (!props.agent) { Object.assign(form, createDefaultForm()); return }
  const src = props.agent
  form.name = src.name
  form.description = src.description
  form.avatar = src.avatar
  form.modelId = src.modelId
  form.systemPrompt = src.systemPrompt
  form.tools = [...src.tools]
  form.type = src.type
  form.enabled = src.enabled
  form.config = {
    toolPlugin: src.config?.toolPlugin ?? '',
    toolName: src.config?.toolName ?? '',
    toolArgKey: src.config?.toolArgKey ?? 'message',
  }
  // 编辑已有 MCP agent：加载后自动 discover 以填充工具 picker
  if (src.type === 'mcp' && form.config.toolPlugin) {
    void runMCPDiscover(form.config.toolPlugin)
  }
}
watch(() => [props.visible, props.agent] as const, ([visible]) => { if (visible) resetForm() })
function close(): void { emit('update:visible', false) }
function handleModelChange(event: PickerChangeEvent): void {
  const index = Number(event.detail.value)
  form.modelId = index > 0 ? props.models[index - 1]?.id || '' : ''
  errors.modelId = ''
}
function resetMCPDiscoverState(): void {
  mcpDiscoverLoading.value = false
  mcpDiscoverWarning.value = ''
  mcpNoServersWarning.value = ''
  mcpDiscoverResult.value = null
  mcpDiscoveredTools.value = []
  mcpManualToolName.value = false
  mcpManualArgKey.value = false
}

/** 校验 tool config JSON 里是否配了 mcpServers */
function toolHasMCPServers(tool: ToolPlugin): boolean {
  try {
    const config = JSON.parse(tool.config) as Record<string, unknown>
    return typeof config.mcpServers === 'object' && config.mcpServers !== null
      && Object.keys(config.mcpServers as Record<string, unknown>).length > 0
  } catch {
    return false
  }
}

async function runMCPDiscover(toolPluginId: string): Promise<void> {
  if (!toolPluginId) { resetMCPDiscoverState(); return }

  const tool = props.tools.find((t) => t.id === toolPluginId)
  if (!tool) { resetMCPDiscoverState(); return }
  if (tool.type !== 'mcp') { resetMCPDiscoverState(); return }

  mcpDiscoverWarning.value = ''
  mcpNoServersWarning.value = ''

  if (!toolHasMCPServers(tool)) {
    mcpNoServersWarning.value = '该插件未配置 MCP servers，discover 无法执行。'
    mcpDiscoveredTools.value = []
    return
  }

  mcpDiscoverLoading.value = true
  try {
    const result = await discoverMCPTools(toolPluginId)
    mcpDiscoverResult.value = result
    const tools = flattenMCPTools(result)
    mcpDiscoveredTools.value = tools
    mcpDiscoverWarning.value = ''

    if (tools.length === 0) {
      mcpDiscoverWarning.value = 'discover 完成但未发现可用工具，请手动填写。'
      return
    }

    const currentName = form.config?.toolName || ''
    const hasMatch = tools.some((t) => t.toolName === currentName)
    if (!hasMatch) {
      if (!props.agent || !currentName) {
        const picked = tools[0]
        form.config!.toolName = picked.toolName
        form.config!.toolArgKey = guessMessageParamName(picked.toolInputSchema) || 'message'
      } else {
        mcpManualToolName.value = true
        mcpManualArgKey.value = true
      }
    }
  } catch (err) {
    mcpDiscoverWarning.value = 'MCP 自动发现功能暂不可用，请手动填写。'
    mcpDiscoveredTools.value = []
  } finally {
    mcpDiscoverLoading.value = false
  }
}

function toggleManualToolName(event: Event): void {
  mcpManualToolName.value = (event as unknown as SwitchChangeEvent).detail.value
}
function toggleManualArgKey(event: Event): void {
  mcpManualArgKey.value = (event as unknown as SwitchChangeEvent).detail.value
}

function handleMCPToolChange(event: PickerChangeEvent): void {
  const index = Number(event.detail.value)
  const entry = mcpDiscoveredTools.value[index]
  if (!entry) return
  form.config!.toolName = entry.toolName
  errors.toolName = ''
  if (!mcpManualArgKey.value) {
    form.config!.toolArgKey = guessMessageParamName(entry.toolInputSchema) || 'message'
  }
}

function handleMCPArgKeyChange(event: PickerChangeEvent): void {
  const index = Number(event.detail.value)
  if (index === 0) {
    // "(不使用消息参数)"
    form.config!.toolArgKey = ''
  } else {
    const keys = mcpSchemaParamNames.value
    form.config!.toolArgKey = keys[index - 1] ?? ''
  }
}

function handleTypeChange(event: PickerChangeEvent): void {
  const value = typeOptions[Number(event.detail.value)]?.value || 'builtin'
  // 切换到 mcp 时清空模型和工具；切换出 mcp 时清空 MCP 配置
  if (value === 'mcp') {
    form.modelId = ''
    form.tools = []
    // 如果已选了 toolPlugin，触发 discover
    if (form.config?.toolPlugin) {
      void runMCPDiscover(form.config.toolPlugin)
    }
  } else if (form.type === 'mcp') {
    form.config = { toolPlugin: '', toolName: '', toolArgKey: 'message' }
    resetMCPDiscoverState()
  }
  form.type = value
  errors.toolPlugin = ''
  errors.toolName = ''
  errors.modelId = ''
}

function handleMCPPToolChange(event: PickerChangeEvent): void {
  const index = Number(event.detail.value)
  const newPluginId = index > 0 ? mcpTools.value[index - 1]?.id || '' : ''
  const changed = newPluginId !== (form.config?.toolPlugin || '')
  form.config!.toolPlugin = newPluginId
  errors.toolPlugin = ''
  if (changed) {
    // toolPlugin 变了，重置 toolName/toolArgKey 并重新 discover
    form.config!.toolName = ''
    form.config!.toolArgKey = 'message'
    mcpManualToolName.value = false
    mcpManualArgKey.value = false
    void runMCPDiscover(newPluginId)
  }
}
function handleToolsChange(event: CheckboxGroupChangeEvent): void { form.tools = [...event.detail.value] }
function handleEnabledChange(event: Event): void { form.enabled = (event as unknown as SwitchChangeEvent).detail.value }
function submit(): void {
  errors.name = ''
  errors.modelId = ''
  errors.toolPlugin = ''
  errors.toolName = ''
  let valid = true
  if (!form.name) { errors.name = '请输入智能体名称'; valid = false }
  if (form.type === 'mcp') {
    if (!form.config?.toolPlugin) { errors.toolPlugin = '请选择 MCP 工具插件'; valid = false }
    if (!form.config?.toolName) { errors.toolName = '请填写远程工具名'; valid = false }
  } else {
    if (!form.modelId) { errors.modelId = '请选择绑定模型'; valid = false }
  }
  if (!valid) {
    uni.showToast({ title: '请完善必填项', icon: 'none' })
    return
  }
  // MCP 类型清理无关字段
  const payload: AgentPayload = { ...form, tools: [...form.tools] }
  if (form.type === 'mcp') {
    payload.modelId = ''
    payload.tools = []
  } else {
    // 非 mcp 类型清理 config 中的 mcp 字段
    if (payload.config) {
      payload.config.toolPlugin = ''
      payload.config.toolName = ''
      payload.config.toolArgKey = ''
    }
  }
  emit('submit', payload)
}
</script>

<style scoped lang="scss">
.form-section + .form-section { margin-top: 24px; padding-top: 22px; border-top: 1px solid var(--color-border); }
.section-heading { display: flex; flex-direction: column; margin-bottom: 18px; }
.section-title-row { display: flex; align-items: center; gap: 8px; }
.section-icon { display: flex; width: 28px; height: 28px; align-items: center; justify-content: center; border-radius: var(--radius-md); background: var(--color-primary-light); color: var(--color-primary); }
.section-title { color: var(--color-text); font-size: 14px; font-weight: 600; }
.section-caption { margin-top: 5px; color: var(--color-text-tertiary); font-size: 11px; }
.field-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
.form-field { min-width: 0; margin-bottom: 17px; &:last-child { margin-bottom: 0; } }
.field-grid .form-field { margin-bottom: 0; }
.field-grid + .form-field, .form-field + .field-grid { margin-top: 17px; }
.field-label { display: flex; align-items: center; gap: 6px; margin-bottom: 8px; color: var(--color-text-secondary); font-size: 12px; font-weight: 500; line-height: 1.5; }
.required::after { content: '*'; color: var(--color-danger); }
.field-input, .picker-value, .field-textarea { box-sizing: border-box; width: 100%; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text); font-size: 13px; transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); }
.field-input { height: 42px; padding: 0 12px; }
.picker-value { display: flex; min-height: 42px; align-items: center; justify-content: space-between; gap: 12px; padding: 0 12px; > text { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } &.placeholder { color: var(--color-text-tertiary); } }
.model-picker-value { min-height: 44px; gap: 0; padding: 0; overflow: hidden; box-shadow: var(--shadow-xs); }
.picker-main { display: flex; min-width: 0; flex: 1; align-items: center; gap: 9px; padding-left: 12px; }
.picker-leading-icon { display: flex; width: 28px; height: 28px; flex: none; align-items: center; justify-content: center; border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); }
.picker-label { min-width: 0; overflow: hidden; color: var(--color-text); font-weight: 500; text-overflow: ellipsis; white-space: nowrap; }
.model-picker-value.placeholder .picker-label { color: var(--color-text-tertiary); font-weight: 400; }
.picker-chevron { display: flex; width: 40px; flex: none; align-self: stretch; align-items: center; justify-content: center; border-left: 1px solid var(--color-border); background: var(--color-surface-muted); color: var(--color-text-tertiary); }
.model-picker-value:hover { border-color: var(--color-primary-border); background: var(--color-surface-muted); }
.field-input:focus, .field-input:focus-within, .picker-value:focus-within, .model-picker:focus-within .model-picker-value, .field-textarea:focus, .field-textarea:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); outline: none; }
.has-error .field-input, .has-error .picker-value { border-color: var(--color-danger); }
.field-help, .field-error { display: block; margin-top: 6px; font-size: 11px; line-height: 1.5; }
.field-help { color: var(--color-text-tertiary); }
.field-error { color: var(--color-danger); }
.switch-field { display: flex; min-height: 64px; align-items: center; justify-content: space-between; gap: 16px; margin-top: 20px; padding: 12px 14px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); }
.switch-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; .field-label { margin-bottom: 0; color: var(--color-text); } .field-help { margin-top: 3px; } }
.switch-field switch { flex: none; transform: scale(0.88); }
.label-row { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.character-count, .selection-count { margin-bottom: 8px; color: var(--color-text-tertiary); font-size: 10px; }
.field-textarea { min-height: 160px; padding: 12px; line-height: 1.65; }
.prompt-textarea { max-height: 280px; overflow-y: auto; }
.tool-options { display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; }
.tool-option { box-sizing: border-box; display: flex; min-width: 0; min-height: 60px; align-items: center; padding: 10px 12px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); cursor: pointer; transition: border-color var(--duration-fast) var(--ease-standard), background-color var(--duration-fast) var(--ease-standard); &.checked { border-color: var(--color-primary-border); background: var(--color-primary-light); } }
.tool-option checkbox { flex: none; transform: scale(0.86); }
.tool-info { display: flex; min-width: 0; flex: 1; flex-direction: column; margin-left: 9px; }
.tool-title-row { display: flex; min-width: 0; align-items: center; gap: 7px; }
.tool-name { min-width: 0; color: var(--color-text); font-size: 12px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tool-type { flex: none; padding: 1px 5px; border-radius: var(--radius-sm); background: var(--color-surface-muted); color: var(--color-text-tertiary); font-size: 9px; text-transform: uppercase; }
.tool-description { margin-top: 4px; color: var(--color-text-tertiary); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tool-status { margin-top: 4px; color: var(--color-danger); font-size: 10px; line-height: 1.5; }
.tool-status.is-disabled { color: var(--color-text-tertiary); }
.checked-icon { display: flex; flex: none; align-items: center; justify-content: center; margin-left: 8px; color: var(--color-primary); }
.empty-tools { display: flex; min-height: 88px; align-items: center; justify-content: center; flex-direction: column; gap: 8px; border: 1px dashed var(--color-border-strong); border-radius: var(--radius-md); background: var(--color-surface-muted); color: var(--color-text-tertiary); font-size: 11px; }

/* MCP discover 相关 */
.mcp-config-block { margin-top: 12px; }
.mcp-warning {
  display: flex; align-items: center; gap: 6px;
  margin-bottom: 12px; padding: 8px 12px;
  border-radius: var(--radius-md); font-size: 11px; line-height: 1.5;
  border: 1px solid rgba(220, 68, 76, 0.2);
  color: var(--color-danger); background: rgba(220, 68, 76, 0.05);
}
.mcp-warning--info {
  border-color: rgba(89, 101, 232, 0.2);
  color: var(--color-primary); background: rgba(89, 101, 232, 0.06);
}
.mcp-toggle {
  display: inline-flex; align-items: center; gap: 4px; cursor: pointer;
  color: var(--color-text-tertiary); font-size: 11px; font-weight: 400;
  checkbox { transform: scale(0.78); transform-origin: left center; }
}
.mcp-loading-inline {
  display: flex; align-items: center; gap: 8px;
  height: 42px; padding: 0 12px;
  border: 1px solid var(--color-border); border-radius: var(--radius-md);
  background: var(--color-surface-muted);
  color: var(--color-text-tertiary); font-size: 12px;
}
.mcp-spinner {
  width: 14px; height: 14px; flex: none;
  border: 2px solid var(--color-border-strong);
  border-top-color: var(--color-primary);
  border-radius: 50%;
  animation: mcp-spin 0.7s linear infinite;
}
@keyframes mcp-spin { to { transform: rotate(360deg); } }
.mcp-tool-desc { margin-top: 6px; color: var(--color-text-secondary); }
.prompt-field, .tools-field { margin-bottom: 0; }
@media screen and (min-width: 768px) { .field-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .tool-options { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media screen and (max-width: 480px) { .field-textarea { min-height: 144px; } .prompt-textarea { max-height: 240px; } .switch-field { padding: 11px 12px; } .tool-option { padding: 9px 10px; } }
</style>
