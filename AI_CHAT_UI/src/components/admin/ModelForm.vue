<template>
  <AdminModal
    v-model:visible="modalVisible"
    :title="model ? '编辑模型' : '新建模型'"
    description="配置模型服务连接与默认生成参数"
    :saving="saving"
    @submit="submit"
  >
    <view class="form-section">
      <view class="section-heading"><text class="section-title">服务配置</text><text class="section-caption">填写模型提供方与调用凭据</text></view>
      <view class="field-grid">
        <view class="form-field" :class="{ 'has-error': errors.name }">
          <text class="field-label required">模型名称</text>
          <input v-model.trim="form.name" class="field-input" placeholder="如：DeepSeek 通用模型" @input="errors.name = ''" />
          <text v-if="errors.name" class="field-error">{{ errors.name }}</text>
        </view>
        <view class="form-field">
          <text class="field-label">服务提供商</text>
          <picker mode="selector" :range="providers" :value="providerIndex" @change="handleProviderChange">
            <view class="picker-value"><text>{{ form.provider }}</text><AppIcon name="chevron-down" :size="16" /></view>
          </picker>
          <text class="field-help">选择服务商协议类型，自定义服务请选择 custom。</text>
        </view>
      </view>
      <view class="form-field" :class="{ 'has-error': errors.baseUrl }">
        <text class="field-label required">Base URL</text>
        <input v-model.trim="form.baseUrl" class="field-input" placeholder="https://api.example.com/v1" @input="errors.baseUrl = ''" />
        <text v-if="errors.baseUrl" class="field-error">{{ errors.baseUrl }}</text>
        <text v-else class="field-help">请输入兼容模型服务的完整 API 基础地址。</text>
      </view>
      <view class="form-field">
        <text class="field-label"><AppIcon name="lock" :size="14" />API Key</text>
        <input v-model.trim="form.apiKey" class="field-input" password placeholder="请输入 API Key" />
        <text class="field-help">密钥仅用于服务端调用，输入内容将被隐藏。</text>
      </view>
      <view class="form-field" :class="{ 'has-error': errors.model }">
        <text class="field-label required">模型标识</text>
        <input v-model.trim="form.model" class="field-input" placeholder="如：deepseek-chat" @input="errors.model = ''" />
        <text v-if="errors.model" class="field-error">{{ errors.model }}</text>
      </view>
    </view>

    <view class="form-section">
      <view class="section-heading"><text class="section-title">生成参数</text><text class="section-caption">设置该模型的默认调用参数</text></view>
      <view class="field-grid parameter-grid">
        <view class="form-field temperature-field">
          <view class="label-row"><text class="field-label">Temperature</text><text class="field-value">{{ form.temperature.toFixed(1) }}</text></view>
          <slider :value="form.temperature" :min="0" :max="1" :step="0.1" activeColor="#5965E8" backgroundColor="#E7EAF0" block-color="#5965E8" :block-size="18" @changing="handleTemperatureChange" @change="handleTemperatureChange" />
          <text class="field-help">数值越高，生成内容越具随机性。</text>
        </view>
        <view class="form-field" :class="{ 'has-error': errors.maxTokens }">
          <text class="field-label">最大 Token 数</text>
          <input v-model.number="form.maxTokens" class="field-input" type="number" placeholder="2048" @input="errors.maxTokens = ''" />
          <text v-if="errors.maxTokens" class="field-error">{{ errors.maxTokens }}</text>
          <text v-else class="field-help">单次生成允许的最大 Token 数量。</text>
        </view>
      </view>
      <view class="switch-field">
        <view class="switch-copy"><text class="field-label">启用模型</text><text class="field-help">停用后，该模型将不可用于新的配置。</text></view>
        <switch :checked="form.enabled" color="#5965E8" @change="handleEnabledChange" />
      </view>
    </view>
  </AdminModal>
</template>

<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import AdminModal from './AdminModal.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { ModelPayload } from '../../api/admin'
import type { ModelConfig } from '../../types'

interface PickerChangeEvent { detail: { value: string | number } }
interface SliderChangeEvent { detail: { value: number } }
interface SwitchChangeEvent { detail: { value: boolean } }

const props = withDefaults(defineProps<{ visible?: boolean; model?: ModelConfig | null; saving?: boolean }>(), { visible: false, model: null, saving: false })
const emit = defineEmits<{
  (event: 'update:visible', value: boolean): void
  (event: 'submit', payload: ModelPayload): void
}>()
const providers = ['openai', 'deepseek', 'qwen', 'custom']
const form = reactive<ModelPayload>(createDefaultForm())
const errors = reactive({ name: '', baseUrl: '', model: '', maxTokens: '' })
const modalVisible = computed({
  get: () => props.visible,
  set: (value: boolean) => { if (value) emit('update:visible', true); else close() },
})
const providerIndex = computed(() => Math.max(0, providers.indexOf(form.provider)))

function createDefaultForm(): ModelPayload {
  return { name: '', provider: 'openai', baseUrl: '', apiKey: '', model: '', temperature: 0.7, maxTokens: 2048, enabled: true }
}
function clearErrors(): void { errors.name = ''; errors.baseUrl = ''; errors.model = ''; errors.maxTokens = '' }
function resetForm(): void {
  clearErrors()
  if (!props.model) { Object.assign(form, createDefaultForm()); return }
  Object.assign(form, {
    name: props.model.name,
    provider: props.model.provider,
    baseUrl: props.model.baseUrl,
    apiKey: props.model.apiKey,
    model: props.model.model,
    temperature: props.model.temperature,
    maxTokens: props.model.maxTokens,
    enabled: props.model.enabled,
  })
}
watch(() => [props.visible, props.model] as const, ([visible]) => { if (visible) resetForm() })
function close(): void { emit('update:visible', false) }
function handleProviderChange(event: PickerChangeEvent): void { form.provider = providers[Number(event.detail.value)] || 'custom' }
function handleTemperatureChange(event: SliderChangeEvent): void { form.temperature = Number(event.detail.value) }
function handleEnabledChange(event: Event): void { form.enabled = (event as unknown as SwitchChangeEvent).detail.value }
function submit(): void {
  clearErrors()
  if (!form.name || !form.model || !form.baseUrl) {
    if (!form.name) errors.name = '请输入模型名称'
    if (!form.baseUrl) errors.baseUrl = '请输入 Base URL'
    if (!form.model) errors.model = '请输入模型标识'
    uni.showToast({ title: '请填写名称、Base URL 和模型标识', icon: 'none' })
    return
  }
  if (form.maxTokens <= 0) {
    errors.maxTokens = '最大 Token 数必须大于 0'
    uni.showToast({ title: '最大 Token 数必须大于 0', icon: 'none' })
    return
  }
  emit('submit', { ...form, maxTokens: Number(form.maxTokens) })
}
</script>

<style scoped lang="scss">
.form-section + .form-section { margin-top: 24px; padding-top: 22px; border-top: 1px solid var(--color-border); }
.section-heading { display: flex; flex-direction: column; margin-bottom: 18px; }
.section-title { color: var(--color-text); font-size: 14px; font-weight: 600; }
.section-caption { margin-top: 4px; color: var(--color-text-tertiary); font-size: 11px; }
.field-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; }
.form-field { min-width: 0; margin-bottom: 17px; &:last-child { margin-bottom: 0; } }
.field-grid .form-field { margin-bottom: 0; }
.field-grid + .form-field, .form-field + .form-field { margin-top: 17px; }
.field-label { display: flex; align-items: center; gap: 6px; margin-bottom: 8px; color: var(--color-text-secondary); font-size: 12px; font-weight: 500; line-height: 1.5; }
.required::after { content: '*'; color: var(--color-danger); }
.field-input, .picker-value { box-sizing: border-box; width: 100%; min-height: 42px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text); font-size: 13px; transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); }
.field-input { height: 42px; padding: 0 12px; }
.picker-value { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 0 12px; }
.field-input:focus, .field-input:focus-within, .picker-value:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); outline: none; }
.has-error .field-input { border-color: var(--color-danger); }
.field-help, .field-error { display: block; margin-top: 6px; font-size: 11px; line-height: 1.5; }
.field-help { color: var(--color-text-tertiary); }
.field-error { color: var(--color-danger); }
.label-row { display: flex; align-items: center; justify-content: space-between; }
.field-value { min-width: 34px; padding: 3px 7px; border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); font-size: 12px; font-weight: 600; text-align: center; }
.temperature-field slider { margin: 8px 0 0; }
.switch-field { display: flex; min-height: 64px; align-items: center; justify-content: space-between; gap: 16px; margin-top: 20px; padding: 12px 14px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface-muted); }
.switch-copy { display: flex; min-width: 0; flex: 1; flex-direction: column; .field-label { margin-bottom: 0; color: var(--color-text); } .field-help { margin-top: 3px; } }
.switch-field switch { flex: none; transform: scale(0.88); }
@media screen and (min-width: 768px) { .field-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .parameter-grid { align-items: start; } }
@media screen and (max-width: 480px) { .section-heading { margin-bottom: 15px; } .form-field { margin-bottom: 15px; } .switch-field { padding: 11px 12px; } }
</style>
