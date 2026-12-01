<template>
  <view class="email-form">
    <view class="form-field" :class="{ 'has-error': emailError }">
      <text class="field-label">邮箱</text>
      <view class="input-shell">
        <AppIcon class="field-icon" name="mail" :size="18" />
        <input
          v-model.trim="email"
          class="field-input"
          type="text"
          maxlength="254"
          placeholder="请输入邮箱地址"
          placeholder-class="input-placeholder"
          autocomplete="email"
          :aria-invalid="Boolean(emailError)"
          aria-label="邮箱"
          @input="emailError = ''; formError = ''"
        />
      </view>
      <text v-if="emailError" class="field-error" role="alert">{{ emailError }}</text>
    </view>

    <view class="form-field" :class="{ 'has-error': passwordError }">
      <text class="field-label">密码</text>
      <view class="input-shell">
        <AppIcon class="field-icon" name="lock" :size="18" />
        <input
          v-model="password"
          class="field-input"
          :type="passwordVisible ? 'text' : 'password'"
          placeholder="请输入 8–72 字节密码"
          placeholder-class="input-placeholder"
          autocomplete="current-password"
          :aria-invalid="Boolean(passwordError)"
          aria-label="密码"
          @input="passwordError = ''; formError = ''"
          @keydown="updateCapsLock"
          @keyup="updateCapsLock"
          @blur="capsLockOn = false"
          @confirm="handleLogin"
        />
        <button
          class="password-toggle"
          :aria-label="passwordVisible ? '隐藏密码' : '显示密码'"
          :aria-pressed="passwordVisible"
          @click="passwordVisible = !passwordVisible"
        >
          <AppIcon :name="passwordVisible ? 'eye-off' : 'eye'" :size="18" />
        </button>
      </view>
      <text v-if="passwordError" class="field-error" role="alert">{{ passwordError }}</text>
      <text v-else-if="capsLockOn" class="caps-tip" role="status">大写锁定已开启</text>
    </view>

    <view v-if="formError" class="login-error" role="alert">
      <AppIcon name="alert" :size="16" />
      <text>{{ formError }}</text>
    </view>
    <text class="account-tip">账号由管理员创建，不存在的账号无法登录</text>
    <button class="login-button" :loading="loading" :disabled="loading" @click="handleLogin">
      {{ loading ? '正在登录...' : '登录' }}
    </button>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { emailLogin, type LoginResult } from '../../api/auth'
import { validatePassword } from '@/utils/password'

const emit = defineEmits<{
  (event: 'success', result: LoginResult): void
}>()

const email = ref('')
const password = ref('')
const emailError = ref('')
const passwordError = ref('')
const formError = ref('')
const passwordVisible = ref(false)
const capsLockOn = ref(false)
const loading = ref(false)

function validateEmail(): boolean {
  const normalized = email.value.trim().toLowerCase()
  if (!normalized) emailError.value = '请输入邮箱地址'
  else if (normalized.length > 254 || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalized)) {
    emailError.value = '请输入正确的邮箱地址'
  } else emailError.value = ''
  return !emailError.value
}

function updateCapsLock(event: KeyboardEvent): void {
  if (typeof event.getModifierState === 'function') {
    capsLockOn.value = event.getModifierState('CapsLock')
  }
}

async function handleLogin(): Promise<void> {
  if (loading.value) return
  formError.value = ''
  const emailValid = validateEmail()
  passwordError.value = validatePassword(password.value)
  if (!emailValid || passwordError.value) {
    uni.showToast({ title: emailError.value || passwordError.value, icon: 'none' })
    return
  }

  loading.value = true
  try {
    const result = await emailLogin(email.value, password.value)
    emit('success', result)
  } catch (error) {
    formError.value = error instanceof Error ? error.message : '登录失败，请稍后重试'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
.email-form { width: 100%; }
.form-field { margin-bottom: 20px; }
.field-label { display: block; margin-bottom: 8px; color: var(--color-text); font-size: 13px; font-weight: 550; line-height: 1.5; }
.input-shell { display: flex; box-sizing: border-box; align-items: center; width: 100%; height: 50px; padding: 0 14px; border: 1px solid var(--color-border-strong); border-radius: var(--radius-md); background: var(--color-surface); transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); }
.field-icon { flex: none; margin-right: 10px; color: var(--color-text-tertiary); }
.field-input { flex: 1; min-width: 0; height: 100%; padding: 0; border: 0; outline: none; color: var(--color-text); font-size: 14px; background: transparent; }
.input-placeholder { color: var(--color-text-tertiary); }
.password-toggle { display: flex; flex: none; width: 40px; height: 40px; align-items: center; justify-content: center; margin: 0 -9px 0 4px; padding: 0; border: 0; border-radius: var(--radius-sm); background: transparent; color: var(--color-text-tertiary); line-height: 1; &::after { border: 0; } }
.has-error .input-shell { border-color: var(--color-danger); }
.field-error { display: block; margin-top: 6px; color: var(--color-danger); font-size: 12px; line-height: 1.5; }
.caps-tip { display: block; margin-top: 6px; color: var(--color-warning); font-size: 12px; }
.login-error { display: flex; align-items: flex-start; gap: 8px; margin: 2px 0 16px; padding: 10px 12px; border: 1px solid rgba(217, 75, 96, 0.2); border-radius: var(--radius-md); background: var(--color-danger-light); color: var(--color-danger); font-size: 12px; line-height: 1.55; }
.login-error .app-icon { margin-top: 1px; }
.account-tip { display: block; margin: 0 0 14px; color: var(--color-text-tertiary); font-size: 11px; line-height: 1.6; text-align: center; }
.login-button { display: flex; align-items: center; justify-content: center; width: 100%; height: 48px; margin: 0; border: 0; border-radius: var(--radius-md); color: #fff; font-size: 14px; font-weight: 550; background: var(--color-primary); box-shadow: var(--shadow-xs); &::after { border: 0; } &:active { background: var(--color-primary-hover); } &[disabled] { opacity: 0.58; } }
/* #ifdef H5 */
.input-shell:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); }
.has-error .input-shell:focus-within { box-shadow: 0 0 0 3px rgba(217, 75, 96, 0.1); }
.password-toggle:hover { color: var(--color-text); background: var(--color-surface-muted); }
.login-button:not([disabled]):hover { background: var(--color-primary-hover); }
/* #endif */
</style>