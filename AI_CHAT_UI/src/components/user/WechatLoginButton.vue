<template>
  <view class="wechat-login">
    <button
      class="wechat-button"
      :loading="loading"
      :disabled="loading"
      @click="handleClick"
    >
      <view class="wechat-button-content">
        <AppIcon name="wechat" :size="20" />
        <text>
          <!-- #ifdef MP-WEIXIN -->
          微信一键登录
          <!-- #endif -->
          <!-- #ifdef H5 -->
          微信扫码登录
          <!-- #endif -->
          <!-- #ifdef APP-PLUS -->
          微信登录
          <!-- #endif -->
        </text>
      </view>
    </button>

    <!-- #ifdef H5 -->
    <view v-if="showMock" class="modal-mask">
      <view class="mock-modal" role="dialog" aria-modal="true" aria-label="微信扫码登录">
        <view class="modal-heading">
          <view class="modal-title-wrap">
            <view class="modal-icon"><AppIcon name="wechat" :size="20" /></view>
            <text class="modal-title">微信扫码登录</text>
          </view>
          <button class="modal-close" aria-label="关闭微信登录" @click="showMock = false">
            <AppIcon name="close" :size="18" />
          </button>
        </view>
        <text class="modal-description">
          正式环境请在微信公众平台或微信开放平台配置网页授权。开发期间可输入 mock code 模拟微信登录。
        </text>
        <text class="mock-label">开发 Mock Code</text>
        <input
          v-model.trim="mockCode"
          class="mock-input"
          placeholder="请输入开发 mock code"
          placeholder-class="input-placeholder"
          aria-label="开发 mock code"
          @confirm="handleMockLogin"
        />
        <view class="modal-actions">
          <button class="modal-button cancel-button" @click="showMock = false">取消</button>
          <button
            class="modal-button confirm-button"
            :loading="loading"
            :disabled="loading"
            @click="handleMockLogin"
          >
            使用 Code 登录
          </button>
        </view>
      </view>
    </view>
    <!-- #endif -->
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import {
  wechatLogin,
  type LoginResult,
  type WechatPlatform,
} from '../../api/auth'

const emit = defineEmits<{
  (event: 'success', result: LoginResult): void
}>()

const loading = ref(false)
const showMock = ref(false)
const mockCode = ref('')
let platform: WechatPlatform = 'h5'

// #ifdef MP-WEIXIN
platform = 'mp-weixin'
// #endif
// #ifdef APP-PLUS
platform = 'app'
// #endif

async function loginByCode(code: string): Promise<void> {
  if (loading.value) return
  loading.value = true
  try {
    const result = await wechatLogin(code, platform)
    showMock.value = false
    mockCode.value = ''
    emit('success', result)
  } catch {
    // 请求层已统一展示失败原因。
  } finally {
    loading.value = false
  }
}

function startNativeLogin(): void {
  if (loading.value) return
  uni.login({
    provider: 'weixin',
    success: (result) => {
      if (!result.code) {
        uni.showToast({ title: '未获取到微信授权 code', icon: 'none' })
        return
      }
      void loginByCode(result.code)
    },
    fail: () => {
      uni.showToast({ title: '微信授权失败，请重试', icon: 'none' })
    },
  })
}

function handleClick(): void {
  // #ifdef H5
  showMock.value = true
  // #endif
  // #ifndef H5
  startNativeLogin()
  // #endif
}

function handleMockLogin(): void {
  if (!mockCode.value) {
    uni.showToast({ title: '请输入 mock code', icon: 'none' })
    return
  }
  void loginByCode(mockCode.value)
}
</script>

<style scoped lang="scss">
.wechat-login { width: 100%; }

.wechat-button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 48px;
  margin: 0;
  padding: 0;
  border: 1px solid var(--color-border-strong);
  border-radius: var(--radius-md);
  color: #188b52;
  font-size: 14px;
  font-weight: 550;
  background: var(--color-surface);
  transition: border-color var(--duration-fast) var(--ease-standard), background var(--duration-fast) var(--ease-standard), opacity var(--duration-fast) var(--ease-standard);

  &::after { border: 0; }
  &:active { background: #f1faf5; }
  &[disabled] { opacity: 0.58; }
}

.wechat-button-content {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.modal-mask {
  position: fixed;
  z-index: 1000;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(24, 32, 51, 0.42);
  animation: mask-in var(--duration-normal) var(--ease-standard);
}

.mock-modal {
  box-sizing: border-box;
  width: 100%;
  max-width: 420px;
  padding: 24px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  box-shadow: var(--shadow-popover);
  animation: modal-in var(--duration-normal) var(--ease-standard);
}

.modal-heading,
.modal-title-wrap {
  display: flex;
  align-items: center;
}

.modal-heading { justify-content: space-between; }
.modal-title-wrap { gap: 10px; }

.modal-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: var(--radius-md);
  color: #188b52;
  background: #edf8f2;
}

.modal-title {
  color: var(--color-text);
  font-size: 17px;
  font-weight: 600;
}

.modal-close {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  margin: -8px -8px -8px 0;
  padding: 0;
  border: 0;
  border-radius: var(--radius-md);
  color: var(--color-text-tertiary);
  background: transparent;

  &::after { border: 0; }
}

.modal-description {
  display: block;
  margin-top: 18px;
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1.75;
}

.mock-label {
  display: block;
  margin: 22px 0 8px;
  color: var(--color-text);
  font-size: 12px;
  font-weight: 550;
}

.mock-input {
  box-sizing: border-box;
  width: 100%;
  height: 46px;
  padding: 0 13px;
  border: 1px solid var(--color-border-strong);
  border-radius: var(--radius-md);
  outline: none;
  color: var(--color-text);
  font-size: 14px;
  background: var(--color-surface);
}

.input-placeholder { color: var(--color-text-tertiary); }

.modal-actions {
  display: flex;
  gap: 10px;
  margin-top: 24px;
}

.modal-button {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  height: 44px;
  margin: 0;
  border: 0;
  border-radius: var(--radius-md);
  font-size: 13px;
  font-weight: 550;

  &::after { border: 0; }
}

.cancel-button { color: var(--color-text-secondary); background: var(--color-surface-muted); }
.confirm-button { color: #fff; background: #1b9c5c; }

/* #ifdef H5 */
.wechat-button:not([disabled]):hover { border-color: #9ed6b9; background: #f4fbf7; }
.modal-close:hover { color: var(--color-text); background: var(--color-surface-muted); }
.mock-input:focus { border-color: #1b9c5c; box-shadow: 0 0 0 3px rgba(27, 156, 92, 0.1); }
.cancel-button:hover { color: var(--color-text); background: var(--color-border); }
.confirm-button:not([disabled]):hover { background: #15834d; }
/* #endif */

@keyframes mask-in { from { opacity: 0; } to { opacity: 1; } }
@keyframes modal-in { from { opacity: 0; transform: translateY(8px) scale(0.985); } to { opacity: 1; transform: translateY(0) scale(1); } }

@media screen and (max-width: 480px) {
  .mock-modal { padding: 22px 18px; }
  .modal-actions { flex-direction: column-reverse; }
  .modal-button { flex: none; width: 100%; }
}
</style>
