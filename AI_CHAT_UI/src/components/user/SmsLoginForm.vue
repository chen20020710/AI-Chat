<template>
  <view class="sms-form">
    <view class="form-field" :class="{ 'has-error': phoneError }">
      <text class="field-label">手机号</text>
      <view class="input-shell">
        <AppIcon class="field-icon" name="phone" :size="18" />
        <input
          v-model.trim="phone"
          class="field-input"
          type="number"
          maxlength="11"
          placeholder="请输入 11 位手机号"
          placeholder-class="input-placeholder"
          :aria-invalid="Boolean(phoneError)"
          aria-label="手机号"
          @input="phoneError = ''"
        />
      </view>
      <text v-if="phoneError" class="field-error" role="alert">{{ phoneError }}</text>
    </view>

    <view class="form-field" :class="{ 'has-error': codeError }">
      <text class="field-label">验证码</text>
      <view class="code-row">
        <view class="input-shell code-input">
          <AppIcon class="field-icon" name="lock" :size="18" />
          <input
            v-model.trim="code"
            class="field-input"
            type="number"
            maxlength="6"
            placeholder="请输入验证码"
            placeholder-class="input-placeholder"
            :aria-invalid="Boolean(codeError)"
            aria-label="短信验证码"
            @input="codeError = ''"
            @confirm="handleLogin"
          />
        </view>
        <button
          class="code-button"
          :disabled="countdown > 0 || sending"
          :loading="sending"
          @click="handleSendCode"
        >
          {{ countdown > 0 ? `${countdown}s 后重试` : '获取验证码' }}
        </button>
      </view>
      <text v-if="codeError" class="field-error" role="alert">{{ codeError }}</text>
    </view>

    <button
      class="login-button"
      :loading="loading"
      :disabled="loading"
      @click="handleLogin"
    >
      {{ loading ? '正在登录...' : '登录' }}
    </button>
  </view>
</template>

<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { sendSmsCode, smsLogin, type LoginResult } from '../../api/auth'

const emit = defineEmits<{
  (event: 'success', result: LoginResult): void
}>()

const phone = ref('')
const code = ref('')
const phoneError = ref('')
const codeError = ref('')
const sending = ref(false)
const loading = ref(false)
const countdown = ref(0)
let countdownTimer: ReturnType<typeof setInterval> | null = null

function validatePhone(): boolean {
  if (!/^1\d{10}$/.test(phone.value)) {
    phoneError.value = '请输入正确的 11 位手机号'
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return false
  }
  phoneError.value = ''
  return true
}

function stopCountdown(): void {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
}

function startCountdown(expire: number): void {
  stopCountdown()
  countdown.value = expire > 0 ? expire : 60
  countdownTimer = setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) {
      countdown.value = 0
      stopCountdown()
    }
  }, 1000)
}

async function handleSendCode(): Promise<void> {
  if (!validatePhone() || sending.value || countdown.value > 0) return

  sending.value = true
  try {
    const result = await sendSmsCode(phone.value)
    startCountdown(result.expire)
    uni.showToast({ title: '验证码已发送', icon: 'success' })
  } catch {
    // 请求层已统一展示失败原因。
  } finally {
    sending.value = false
  }
}

async function handleLogin(): Promise<void> {
  if (!validatePhone()) return
  if (!code.value) {
    codeError.value = '请输入短信验证码'
    uni.showToast({ title: '请输入验证码', icon: 'none' })
    return
  }
  codeError.value = ''
  if (loading.value) return

  loading.value = true
  try {
    const result = await smsLogin(phone.value, code.value)
    emit('success', result)
  } catch {
    // 请求层已统一展示失败原因。
  } finally {
    loading.value = false
  }
}

onUnmounted(stopCountdown)
</script>

<style scoped lang="scss">
.sms-form { width: 100%; }

.form-field { margin-bottom: 20px; }

.field-label {
  display: block;
  margin-bottom: 8px;
  color: var(--color-text);
  font-size: 13px;
  font-weight: 550;
  line-height: 1.5;
}

.input-shell {
  display: flex;
  box-sizing: border-box;
  align-items: center;
  width: 100%;
  height: 50px;
  padding: 0 14px;
  border: 1px solid var(--color-border-strong);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard);
}

.field-icon {
  flex: none;
  margin-right: 10px;
  color: var(--color-text-tertiary);
}

.field-input {
  flex: 1;
  min-width: 0;
  height: 100%;
  padding: 0;
  border: 0;
  outline: none;
  color: var(--color-text);
  font-size: 14px;
  background: transparent;
}

.input-placeholder { color: var(--color-text-tertiary); }

.has-error .input-shell { border-color: var(--color-danger); }

.field-error {
  display: block;
  margin-top: 6px;
  color: var(--color-danger);
  font-size: 12px;
  line-height: 1.5;
}

.code-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.code-input { flex: 1; min-width: 0; }

.code-button,
.login-button {
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
  border: 0;
  font-weight: 550;
  transition: background var(--duration-fast) var(--ease-standard), border-color var(--duration-fast) var(--ease-standard), opacity var(--duration-fast) var(--ease-standard);

  &::after { border: 0; }
}

.code-button {
  flex: none;
  width: 116px;
  height: 50px;
  padding: 0 8px;
  border: 1px solid var(--color-primary-border);
  border-radius: var(--radius-md);
  color: var(--color-primary);
  font-size: 12px;
  line-height: 1.3;
  background: var(--color-primary-light);

  &[disabled] {
    border-color: var(--color-border);
    color: var(--color-text-tertiary);
    background: var(--color-surface-muted);
    opacity: 1;
  }
}

.login-button {
  width: 100%;
  height: 48px;
  margin-top: 8px;
  border-radius: var(--radius-md);
  color: #fff;
  font-size: 14px;
  background: var(--color-primary);
  box-shadow: var(--shadow-xs);

  &:active { background: var(--color-primary-hover); }
  &[disabled] { opacity: 0.58; }
}

/* #ifdef H5 */
.input-shell:focus-within {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px var(--color-primary-light);
}

.has-error .input-shell:focus-within { box-shadow: 0 0 0 3px rgba(220, 68, 76, 0.1); }
.code-button:not([disabled]):hover,
.login-button:not([disabled]):hover { background: var(--color-primary-hover); }
.code-button:not([disabled]):hover { color: #fff; border-color: var(--color-primary-hover); }
/* #endif */

@media screen and (max-width: 380px) {
  .code-row { gap: 8px; }
  .code-button { width: 104px; font-size: 11px; }
  .input-shell { padding: 0 11px; }
  .field-icon { margin-right: 8px; }
}
</style>
