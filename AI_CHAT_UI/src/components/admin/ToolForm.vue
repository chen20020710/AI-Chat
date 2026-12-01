<template>
  <AdminModal v-model:visible="modalVisible" :title="tool ? '编辑工具' : '新建工具'" description="维护工具基础信息与调用配置" :saving="saving" @submit="submit">
    <view class="form-section">
      <view class="section-heading"><text class="section-title">基本信息</text><text class="section-caption">用于工具列表展示与类型识别</text></view>
      <view class="form-field" :class="{ 'has-error': errors.name }">
        <text class="field-label required">工具名称</text>
        <input v-model.trim="form.name" class="field-input" placeholder="请输入工具名称" @input="errors.name = ''" />
        <text v-if="errors.name" class="field-error">{{ errors.name }}</text>
      </view>
      <view class="form-field">
        <text class="field-label">描述</text>
        <input v-model.trim="form.description" class="field-input" placeholder="简要说明工具用途" />
        <text class="field-help">清晰描述工具能力，便于在智能体绑定时识别。</text>
      </view>
      <view class="form-field">
        <text class="field-label">工具类型</text>
        <picker mode="selector" :range="types" :value="typeIndex" @change="handleTypeChange">
          <view class="picker-value"><text class="type-value">{{ form.type }}</text><AppIcon name="chevron-down" :size="16" /></view>
        </picker>
        <text class="field-help">{{ typeDescription }}</text>
      </view>
    </view>

    <view class="form-section">
      <view class="section-heading">
        <text class="section-title">调用配置</text>
        <text class="section-caption">{{ form.type === 'mcp' ? '可通过表单逐项填写，也可直接编辑 JSON 配置' : '以 JSON 格式填写工具初始化参数' }}</text>
      </view>

      <view v-if="form.type === 'mcp'" class="config-tabs">
        <button class="config-tab" :class="{ active: configMode === 'form' }" @click="switchMode('form')">表单填写</button>
        <button class="config-tab" :class="{ active: configMode === 'json' }" @click="switchMode('json')">JSON 配置</button>
      </view>

      <template v-if="form.type === 'mcp' && configMode === 'form'">
        <view class="mcp-inline">
          <view class="form-field">
            <text class="field-label required">传输方式</text>
            <picker mode="selector" :range="transportLabels" :value="transportIndex" @change="(e: any) => singleMCPServer.transport = transportOptions[Number(e.detail.value)].value">
              <view class="picker-value"><text>{{ transportLabel(singleMCPServer.transport) }}</text><AppIcon name="chevron-down" :size="16" /></view>
            </picker>
          </view>

          <view class="form-field" :class="{ 'has-error': serverErrors.url }">
            <text class="field-label required">MCP URL</text>
            <input
              v-model.trim="singleMCPServer.url"
              class="field-input"
              :placeholder="singleMCPServer.transport === 'stdio' ? '本地命令，例如 npx @modelcontextprotocol/server-filesystem' : singleMCPServer.transport === 'sse' ? 'https://example.com/sse' : singleMCPServer.transport === 'openapi_spec' ? 'https://example.com/openapi.json 或 Swagger URL' : 'https://example.com/mcp'"
              @input="serverErrors.url = ''"
            />
            <text v-if="serverErrors.url" class="field-error">{{ serverErrors.url }}</text>
            <text v-else-if="singleMCPServer.transport === 'stdio'" class="field-help">stdio 传输下填写可执行命令路径或 npx 包名。</text>
            <text v-else-if="singleMCPServer.transport === 'openapi_spec'" class="field-help">指向 OpenAPI/Swagger 规范文件的 URL（.json / .yaml）。</text>
          </view>

          <view class="form-field">
            <text class="field-label">访问令牌</text>
            <picker mode="selector" :range="authMethodLabels" :value="authMethodIndex" @change="(e: any) => singleMCPServer.authMethod = authOptions[Number(e.detail.value)].value">
              <view class="picker-value"><text>{{ authMethodLabel(singleMCPServer.authMethod) }}</text><AppIcon name="chevron-down" :size="16" /></view>
            </picker>
          </view>

          <view v-if="singleMCPServer.authMethod !== 'none' || singleMCPServer.hasExistingAuth" class="form-field">
            <text class="field-label">认证信息</text>

            <!-- 已保存凭据 → 显示徽章 + 清除按钮 -->
            <view v-if="singleMCPServer.hasExistingAuth && !singleMCPServer.tokenValue && !singleMCPServer.basicPassword && !singleMCPServer.oauthRawHeader && !singleMCPServer.basicUsername" class="auth-saved-row">
              <view class="auth-saved-badge">
                <AppIcon name="check" :size="12" />
                <text>已配置 {{ authMethodLabel(singleMCPServer.authMethod) }}</text>
              </view>
              <button class="auth-clear-btn" @click="clearExistingAuth">清除凭据</button>
            </view>

            <!-- 用户选择了 none + 清除了凭据 → 不显示认证输入 -->
            <template v-else-if="singleMCPServer.authMethod !== 'none'">
              <!-- Bearer / Token / API Key -->
              <input
                v-if="['bearer', 'token', 'api_key'].includes(singleMCPServer.authMethod)"
                v-model.trim="singleMCPServer.tokenValue"
                class="field-input"
                :placeholder="singleMCPServer.authMethod === 'api_key' ? 'API Key 值' : 'Token 或 Bearer 值'"
              />
              <!-- Basic Auth -->
              <view v-else-if="singleMCPServer.authMethod === 'basic'" class="auth-basic-row">
                <input v-model.trim="singleMCPServer.basicUsername" class="field-input" placeholder="用户名" />
                <input v-model.trim="singleMCPServer.basicPassword" class="field-input" placeholder="密码" />
              </view>
              <!-- OAuth raw header -->
              <textarea
                v-else-if="singleMCPServer.authMethod === 'oauth_raw'"
                v-model="singleMCPServer.oauthRawHeader"
                class="field-textarea"
                auto-height
                :maxlength="-1"
                placeholder='完整 Authorization 头，例如：&#10;Bearer eyJhbGciOi...&#10;或 X-Api-Key: your-key'
              />
            </template>

            <text class="field-help">令牌将写入请求头；编辑时不会回显完整值。</text>
          </view>

          <view class="form-field">
            <text class="field-label">超时时间</text>
            <view class="timeout-row">
              <input
                v-model.trim="singleMCPServer.timeoutMs"
                class="field-input"
                type="number"
                inputmode="numeric"
                placeholder="60000"
              />
              <text class="timeout-unit">ms</text>
            </view>
            <text class="field-help">MCP 工具调用超时上限；默认 60000ms（60 秒），最大 120000ms。</text>
          </view>
        </view>

        <view class="switch-field">
          <view class="switch-copy"><text class="field-label">允许访问私有网络</text><text class="field-help">内网或本机 MCP 服务需开启（allowPrivateNetwork）。</text></view>
          <switch :checked="allowPrivateNetwork" color="#5965E8" @change="handleAllowPrivateChange" />
        </view>
      </template>

      <view v-else class="form-field" :class="{ 'has-error': errors.config }">
        <view class="label-row"><text class="field-label required">配置 JSON</text><text class="json-badge">JSON</text></view>
        <textarea v-model="form.config" class="field-textarea" :maxlength="2000" :placeholder="configPlaceholder" auto-height @input="errors.config = ''" />
        <text v-if="errors.config" class="field-error">{{ errors.config }}</text>
        <text v-else class="field-help">{{ configHelp }} 保存时会进行 JSON 格式校验。</text>
        <text v-if="form.type !== 'function'" class="field-help">私网、环回及云元数据地址默认拒绝；仅可信内网服务可在配置顶层设置 "allowPrivateNetwork": true。</text>
      </view>

      <view class="switch-field">
        <view class="switch-copy"><text class="field-label">启用工具</text><text class="field-help">启用后，可绑定到智能体的能力配置中。</text></view>
        <switch :checked="form.enabled" color="#5965E8" @change="handleEnabledChange" />
      </view>
    </view>
  </AdminModal>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import AdminModal from './AdminModal.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { ToolPayload } from '../../api/admin'
import type { ToolPlugin } from '../../types'

interface PickerChangeEvent { detail: { value: string | number } }
interface SwitchChangeEvent { detail: { value: boolean } }

interface MCPServerForm {
  identifier: string
  transport: string
  url: string
  authMethod: string
  tokenValue: string
  basicUsername: string
  basicPassword: string
  oauthRawHeader: string
  timeoutMs: string       // 毫秒数，留空让后端用默认值
  hasExistingAuth: boolean
  existingRawHeaders: Record<string, any> | null
  existingTimeout: number | null  // 编辑已有工具时保存原 timeout，用于未修改时保留
}

const props = withDefaults(defineProps<{ visible?: boolean; tool?: ToolPlugin | null; saving?: boolean }>(), { visible: false, tool: null, saving: false })
const emit = defineEmits<{
  (event: 'update:visible', value: boolean): void
  (event: 'submit', payload: ToolPayload): void
}>()
const types: ToolPlugin['type'][] = ['function', 'mcp', 'http']
const typeDescriptions: Record<ToolPlugin['type'], string> = {
  function: '本地函数：仅调用服务端白名单 handler，使用 parametersSchema 声明参数；当前可用 current_time。',
  mcp: 'MCP：支持 Streamable HTTP / SSE / stdio / OpenAPI Spec 等传输方式，表单或 JSON 均可配置。',
  http: 'HTTP：调用指定 endpoint，支持 GET/POST、JSON Schema 参数校验及超时配置。',
}
const configHelps: Record<ToolPlugin['type'], string> = {
  function: '请填写 handler 与 parametersSchema，示例使用 current_time 和可选 IANA timezone。',
  mcp: '请在 mcpServers 中填写服务名，并配置 type、url、headers 等字段。',
  http: '请填写 endpoint、method、parametersSchema 和 timeoutMs（默认 15000，最大 60000）。',
}
const configExamples: Record<ToolPlugin['type'], string> = {
  function: JSON.stringify({
    handler: 'current_time',
    parametersSchema: {
      type: 'object',
      properties: {
        timezone: { type: 'string', description: 'IANA 时区，例如 Asia/Shanghai' },
      },
      additionalProperties: false,
    },
  }, null, 2),
  mcp: JSON.stringify({
    mcpServers: {
      'web-search': {
        type: 'streamable_http',
        url: 'http://10.10.4.226:3000/mcp',
      },
    },
    allowPrivateNetwork: true,
  }, null, 2),
  http: JSON.stringify({
    endpoint: 'https://httpbin.org/post',
    method: 'POST',
    parametersSchema: {
      type: 'object',
      properties: {
        query: { type: 'string', description: '要提交的查询内容' },
      },
      required: ['query'],
      additionalProperties: false,
    },
    timeoutMs: 15000,
  }, null, 2),
}

// 传输方式：扩展到 stdio / sse / openapi_spec
const transportOptions = [
  { value: 'streamable_http', label: 'Streamable HTTP' },
  { value: 'sse', label: 'SSE' },
  { value: 'stdio', label: 'stdio' },
  { value: 'openapi_spec', label: 'OpenAPI Spec' },
]
const transportLabels = transportOptions.map((item) => item.label)

// 认证方式
const authOptions = [
  { value: 'none', label: '无 (No)' },
  { value: 'api_key', label: 'API Key' },
  { value: 'bearer', label: 'Bearer Token' },
  { value: 'token', label: 'Token' },
  { value: 'basic', label: 'Basic Auth' },
  { value: 'oauth_raw', label: 'OAuth / 原始 Header' },
]
const authMethodLabels = authOptions.map((item) => item.label)

const form = reactive<ToolPayload>(createDefaultForm())
const errors = reactive({ name: '', config: '' })
const serverErrors = reactive({ identifier: '', url: '' })
const configMode = ref<'form' | 'json'>('form')
const singleMCPServer = ref<MCPServerForm>(createEmptyMCPServer())
const allowPrivateNetwork = ref(true)

const modalVisible = computed({
  get: () => props.visible,
  set: (value: boolean) => { if (value) emit('update:visible', true); else close() },
})
const typeIndex = computed(() => Math.max(0, types.indexOf(form.type)))
const typeDescription = computed(() => typeDescriptions[form.type])
const configHelp = computed(() => configHelps[form.type])
const configPlaceholder = computed(() => configExamples[form.type])
const transportIndex = computed(() => Math.max(0, transportOptions.findIndex((o) => o.value === singleMCPServer.value.transport)))
const authMethodIndex = computed(() => Math.max(0, authOptions.findIndex((o) => o.value === singleMCPServer.value.authMethod)))

function createEmptyMCPServer(): MCPServerForm {
  return {
    identifier: '',
    transport: 'streamable_http',
    url: '',
    authMethod: 'none',
    tokenValue: '',
    basicUsername: '',
    basicPassword: '',
    oauthRawHeader: '',
    timeoutMs: '',
    hasExistingAuth: false,
    existingRawHeaders: null,
    existingTimeout: null,
  }
}
function createDefaultForm(): ToolPayload {
  return { name: '', description: '', type: 'function', config: configExamples.function, enabled: true }
}
function transportLabel(value: string): string {
  return transportOptions.find((item) => item.value === value)?.label || 'Streamable HTTP'
}
function authMethodLabel(value: string): string {
  return authOptions.find((item) => item.value === value)?.label || '无'
}
function resetMCPState(): void {
  serverErrors.identifier = ''
  serverErrors.url = ''
  singleMCPServer.value = createEmptyMCPServer()
  allowPrivateNetwork.value = true
}
function buildHeadersFromAuth(server: MCPServerForm): Record<string, string> | undefined {
  const out: Record<string, string> = {}
  switch (server.authMethod) {
    case 'bearer':
      if (server.tokenValue.trim()) out.Authorization = `Bearer ${server.tokenValue.trim()}`
      break
    case 'token':
      if (server.tokenValue.trim()) out.Authorization = server.tokenValue.trim()
      break
    case 'api_key':
      if (server.tokenValue.trim()) out['X-API-Key'] = server.tokenValue.trim()
      break
    case 'basic':
      if (server.basicUsername || server.basicPassword) {
        const raw = `${server.basicUsername}:${server.basicPassword}`
        const b64 = btoa(unescape(encodeURIComponent(raw)))
        out.Authorization = `Basic ${b64}`
      }
      break
    case 'oauth_raw':
      if (server.oauthRawHeader.trim()) {
        // 支持 "Key: value" 或直接完整 Authorization 头
        const raw = server.oauthRawHeader.trim()
        const colonIdx = raw.indexOf(':')
        if (colonIdx > 0) {
          const key = raw.slice(0, colonIdx).trim()
          const val = raw.slice(colonIdx + 1).trim()
          out[key] = val
        } else {
          out.Authorization = raw
        }
      }
      break
  }
  return Object.keys(out).length > 0 ? out : undefined
}
function parseMCPServerHeaders(headers: Record<string, any> | undefined, server: MCPServerForm): void {
  if (!headers) { server.authMethod = 'none'; return }
  const auth = String(headers.Authorization ?? headers.authorization ?? '')
  if (!auth) {
    const apiKey = String(headers['X-API-Key'] ?? headers['x-api-key'] ?? '')
    if (apiKey) { server.authMethod = 'api_key'; server.tokenValue = apiKey; return }
    server.authMethod = 'none'
    return
  }
  if (/^Bearer\s+/i.test(auth)) { server.authMethod = 'bearer'; server.tokenValue = auth.replace(/^Bearer\s+/i, '').trim(); return }
  if (/^Basic\s+/i.test(auth)) {
    try {
      const raw = atob(auth.replace(/^Basic\s+/i, '').trim())
      const colon = raw.indexOf(':')
      if (colon > 0) { server.authMethod = 'basic'; server.basicUsername = raw.slice(0, colon); server.basicPassword = raw.slice(colon + 1) }
      return
    } catch { /* ignore */ }
  }
  // 直接带 scheme 的原始值 → token 模式
  server.authMethod = 'token'
  server.tokenValue = auth
}
function populateMCPForm(raw: string): void {
  resetMCPState()
  let parsed: any
  try { parsed = JSON.parse(raw) } catch { return }
  if (!parsed || typeof parsed !== 'object') return
  if (parsed.allowPrivateNetwork === true) allowPrivateNetwork.value = true
  const servers = parsed.mcpServers
  if (!servers || typeof servers !== 'object') return
  const firstKey = Object.keys(servers)[0]
  if (!firstKey) return
  const rawServer = (servers as Record<string, any>)[firstKey] || {}
  const rawHeaders = (rawServer.headers || {}) as Record<string, any>
  const hasHeaders = rawHeaders && Object.keys(rawHeaders).length > 0
  const transportType = rawServer.type || 'streamable_http'
  const normalizedTransport = transportOptions.some((t) => t.value === transportType) ? transportType : 'streamable_http'
  // timeoutMs 解析（如果 server 配置里有）
  let existingTimeout: number | null = null
  const rawTimeout = rawServer.timeoutMs
  if (typeof rawTimeout === 'number' && rawTimeout > 0) existingTimeout = rawTimeout
  singleMCPServer.value = {
    identifier: firstKey,
    transport: normalizedTransport,
    url: String(rawServer.url || ''),
    authMethod: 'none',
    tokenValue: '',
    basicUsername: '',
    basicPassword: '',
    oauthRawHeader: '',
    timeoutMs: existingTimeout !== null ? String(existingTimeout) : '',
    hasExistingAuth: hasHeaders,
    existingRawHeaders: hasHeaders ? rawHeaders : null,
    existingTimeout,
  }
  parseMCPServerAuthMethodOnly(rawHeaders, singleMCPServer.value)
}

/** 只识别 authMethod，不回填凭据值（安全脱敏） */
function parseMCPServerAuthMethodOnly(headers: Record<string, any> | undefined, server: MCPServerForm): void {
  if (!headers) { server.authMethod = 'none'; return }
  const auth = String(headers.Authorization ?? headers.authorization ?? '')
  if (!auth) {
    const apiKey = String(headers['X-API-Key'] ?? headers['x-api-key'] ?? '')
    server.authMethod = apiKey ? 'api_key' : 'none'
    return
  }
  if (/^Bearer\s+/i.test(auth)) { server.authMethod = 'bearer'; return }
  if (/^Basic\s+/i.test(auth)) { server.authMethod = 'basic'; return }
  server.authMethod = 'token'
}
function buildMCPConfig(): string {
  const s = singleMCPServer.value
  const identifier = form.name.trim() || s.identifier.trim() || 'mcp'
  const entry: Record<string, unknown> = {
    type: s.transport || 'streamable_http',
    url: s.url.trim(),
  }

  // timeoutMs 处理
  const userTimeout = Number(s.timeoutMs)
  if (!Number.isNaN(userTimeout) && userTimeout > 0) {
    entry.timeoutMs = userTimeout
  } else if (s.existingTimeout !== null && s.existingTimeout > 0) {
    // 用户没改 → 保留原 timeout
    entry.timeoutMs = s.existingTimeout
  }

  // 凭据处理：
  const userExplicitlyChangedAuth =
    (s.authMethod === 'bearer' || s.authMethod === 'token' || s.authMethod === 'api_key') && s.tokenValue.trim() !== ''
    || s.authMethod === 'basic' && (s.basicUsername.trim() !== '' || s.basicPassword.trim() !== '')
    || s.authMethod === 'oauth_raw' && s.oauthRawHeader.trim() !== ''

  if (userExplicitlyChangedAuth) {
    const headers = buildHeadersFromAuth(s)
    if (headers) entry.headers = headers
  } else if (s.hasExistingAuth && s.existingRawHeaders) {
    entry.headers = s.existingRawHeaders
  }

  const config: Record<string, unknown> = { mcpServers: { [identifier]: entry } }
  if (allowPrivateNetwork.value) config.allowPrivateNetwork = true
  return JSON.stringify(config, null, 2)
}
function validateMCPForm(): string {
  serverErrors.identifier = ''
  serverErrors.url = ''
  const s = singleMCPServer.value
  if (s.transport !== 'stdio' && !s.url.trim()) { serverErrors.url = '请填写 MCP URL'; return '请填写 MCP URL' }
  // hasExistingAuth 时：用户未修改凭据就允许提交；用户改了 authMethod 才检查新值
  if (!s.hasExistingAuth) {
    if (s.authMethod === 'bearer' || s.authMethod === 'token' || s.authMethod === 'api_key') {
      if (!s.tokenValue.trim()) return '请填写认证信息'
    }
    if (s.authMethod === 'basic') {
      if (!s.basicUsername.trim()) return '请填写 Basic Auth 用户名'
    }
    if (s.authMethod === 'oauth_raw' && !s.oauthRawHeader.trim()) return '请填写 OAuth / 原始 Header'
  } else {
    // 有已有凭据 + 用户显式换了 authMethod（下拉从 bearer 改成 basic 之类）→ 检查新值
    // 但 authMethod 没变、只是想改值 → 上面 userExplicitlyChangedAuth 没检测时也允许（保留旧值）
    // 简化：hasExistingAuth 时跳过必填，由 buildMCPConfig 的保留/覆盖逻辑处理
  }
  return ''
}

function clearExistingAuth(): void {
  singleMCPServer.value.hasExistingAuth = false
  singleMCPServer.value.existingRawHeaders = null
  singleMCPServer.value.authMethod = 'none'
  singleMCPServer.value.tokenValue = ''
  singleMCPServer.value.basicUsername = ''
  singleMCPServer.value.basicPassword = ''
  singleMCPServer.value.oauthRawHeader = ''
}
function switchMode(mode: 'form' | 'json'): void {
  if (mode === configMode.value) return
  if (mode === 'json') {
    // 表单 -> JSON：把当前表单内容写入 JSON
    form.config = buildMCPConfig()
  } else {
    // JSON -> 表单：尽量解析现有 JSON
    populateMCPForm(form.config)
  }
  configMode.value = mode
}
function handleAllowPrivateChange(event: Event): void { allowPrivateNetwork.value = (event as unknown as SwitchChangeEvent).detail.value }

function resetForm(): void {
  errors.name = ''
  errors.config = ''
  if (!props.tool) {
    Object.assign(form, createDefaultForm())
    configMode.value = 'form'
    resetMCPState()
    return
  }
  Object.assign(form, { name: props.tool.name, description: props.tool.description, type: props.tool.type, config: props.tool.config, enabled: props.tool.enabled })
  if (props.tool.type === 'mcp') {
    configMode.value = 'form'
    populateMCPForm(props.tool.config)
  } else {
    configMode.value = 'json'
    resetMCPState()
  }
}
watch(() => [props.visible, props.tool] as const, ([visible]) => { if (visible) resetForm() })
function close(): void { emit('update:visible', false) }
function handleTypeChange(event: PickerChangeEvent): void {
  form.type = types[Number(event.detail.value)] || 'function'
  if (form.type === 'mcp') {
    configMode.value = 'form'
    populateMCPForm(form.config)
  } else {
    configMode.value = 'json'
    resetMCPState()
  }
}
function handleEnabledChange(event: Event): void { form.enabled = (event as unknown as SwitchChangeEvent).detail.value }
function submit(): void {
  errors.name = ''
  errors.config = ''
  if (!form.name) {
    errors.name = '请输入工具名称'
    uni.showToast({ title: '请输入工具名称', icon: 'none' })
    return
  }
  if (form.type === 'mcp' && configMode.value === 'form') {
    const message = validateMCPForm()
    if (message) {
      uni.showToast({ title: message, icon: 'none' })
      return
    }
    form.config = buildMCPConfig()
  }
  try { JSON.parse(form.config) } catch {
    errors.config = '配置内容不是合法 JSON，请检查括号、引号与逗号。'
    uni.showToast({ title: '配置内容不是合法 JSON', icon: 'none' })
    return
  }
  emit('submit', { ...form })
}
</script>

<style scoped lang="scss">
.form-section + .form-section { margin-top: 24px; padding-top: 22px; border-top: 1px solid var(--color-border); }
.section-heading { display: flex; flex-direction: column; margin-bottom: 18px; }
.section-title { color: var(--color-text); font-size: 14px; font-weight: 600; }
.section-caption { margin-top: 4px; color: var(--color-text-tertiary); font-size: 11px; }
.form-field { min-width: 0; margin-bottom: 17px; &:last-child { margin-bottom: 0; } }
.field-label { display: flex; align-items: center; gap: 6px; margin-bottom: 8px; color: var(--color-text-secondary); font-size: 12px; font-weight: 500; line-height: 1.5; }
.required::after { content: '*'; color: var(--color-danger); }
.field-input, .picker-value, .field-textarea { box-sizing: border-box; width: 100%; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text); font-size: 13px; transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); }
.field-input { height: 42px; padding: 0 12px; }
.picker-value { display: flex; min-height: 42px; align-items: center; justify-content: space-between; gap: 12px; padding: 0 12px; }
.type-value { text-transform: uppercase; }
.field-input:focus, .field-input:focus-within, .picker-value:focus-within, .field-textarea:focus, .field-textarea:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); outline: none; }
.has-error .field-input, .has-error .field-textarea { border-color: var(--color-danger); }
.label-row { display: flex; align-items: center; justify-content: space-between; }
.json-badge { margin-bottom: 8px; padding: 2px 6px; border-radius: var(--radius-sm); background: var(--color-surface-muted); color: var(--color-text-tertiary); font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 9px; }
.field-textarea { min-height: 180px; max-height: 340px; padding: 12px; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 12px; line-height: 1.65; overflow-wrap: anywhere; }
.field-help, .field-error { display: block; margin-top: 6px; font-size: 11px; line-height: 1.5; }
.field-help { color: var(--color-text-tertiary); }
.field-error { color: var(--color-danger); }
.switch-field { display: flex; min-height: 64px; align-items: center; justify-content: space-between; gap: 16px; margin-top: 20px; padding: 12px 14px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); }
.switch-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; .field-label { margin-bottom: 0; color: var(--color-text); } .field-help { margin-top: 3px; } }
.switch-field switch { flex: none; transform: scale(0.88); }

.config-tabs { display: flex; gap: 4px; margin-bottom: 14px; padding: 3px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); }
.config-tab {
  flex: 1;
  display: flex; align-items: center; justify-content: center;
  min-height: 34px;
  margin: 0; padding: 0 12px;
  border: 0; border-radius: calc(var(--radius-md) - 3px);
  color: var(--color-text-secondary);
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  background: transparent;
  transition: color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &.active { color: var(--color-primary); background: var(--color-surface); box-shadow: var(--shadow-xs); }
}
.mcp-inline { padding: 8px 0 4px; }
.mcp-inline .form-field { margin-bottom: 18px; }
.mcp-inline .form-field:last-child { margin-bottom: 0; }
.auth-basic-row { display: flex; gap: 8px; }
.auth-basic-row .field-input { flex: 1; height: 36px; padding: 0 10px; border: 1px solid var(--color-border); border-radius: var(--radius-md); font-size: 13px; color: var(--color-text); background: var(--color-surface-muted); }

.auth-saved-row { display: flex; align-items: center; justify-content: space-between; gap: 10px; min-height: 36px; padding: 0 10px; border: 1px dashed var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); }
.auth-saved-badge {
  display: flex; align-items: center; gap: 6px;
  font-size: 12px; color: var(--color-success);
  :deep(svg) { flex-shrink: 0; }
}
.auth-clear-btn {
  display: inline-flex; align-items: center; justify-content: center;
  min-height: 28px; margin: 0; padding: 0 10px;
  border: 1px solid var(--color-border); border-radius: var(--radius-sm);
  font-size: 11px; color: var(--color-text-secondary); background: var(--color-surface);
  &::after { border: 0; }
  &:active { color: var(--color-danger); border-color: var(--color-danger); }
}
@media screen and (max-width: 480px) { .field-textarea { min-height: 160px; } .switch-field { padding: 11px 12px; } }
</style>
