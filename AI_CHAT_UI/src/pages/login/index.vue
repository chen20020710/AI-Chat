<template>
  <view class="login-page">
    <view class="login-layout">
      <view class="brand-panel">
        <view class="brand-lockup">
          <view class="brand-logo"><AppIcon name="sparkles" :size="22" /></view>
          <text class="brand-name">AI Chat</text>
        </view>

        <view class="brand-copy">
          <text class="brand-eyebrow">智能协作工作台</text>
          <text class="brand-title">一个工作台，连接多种智能能力</text>
          <text class="brand-slogan">从日常问答到专业任务，让清晰的上下文与可靠的智能体帮你高效完成工作。</text>
        </view>

        <view class="capability-list">
          <view class="capability-item">
            <view class="capability-icon"><AppIcon name="brain" :size="19" /></view>
            <view class="capability-copy">
              <text class="capability-title">多智能体协作</text>
              <text class="capability-description">按任务选择合适能力，保留各自独立上下文</text>
            </view>
          </view>
          <view class="capability-item">
            <view class="capability-icon"><AppIcon name="globe" :size="19" /></view>
            <view class="capability-copy">
              <text class="capability-title">信息与工具连接</text>
              <text class="capability-description">结合联网与扩展工具，处理更完整的问题</text>
            </view>
          </view>
          <view class="capability-item">
            <view class="capability-icon"><AppIcon name="shield" :size="19" /></view>
            <view class="capability-copy">
              <text class="capability-title">专注且可控</text>
              <text class="capability-description">对话记录清晰管理，生成过程随时可以停止</text>
            </view>
          </view>
        </view>

        <text class="brand-footnote">清晰、专注，让每一次对话更有价值</text>
      </view>

      <view class="login-card">
        <view class="mobile-brand">
          <view class="brand-logo"><AppIcon name="sparkles" :size="20" /></view>
          <text class="brand-name">AI Chat</text>
        </view>
        <view class="card-heading">
          <text class="card-title">欢迎回来</text>
          <text class="card-subtitle">使用邮箱与密码登录，继续你的对话</text>
        </view>

        <EmailLoginForm @success="handleLoginSuccess" />
        <text class="privacy-note">账号信息仅用于身份验证与个性化服务</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import EmailLoginForm from '../../components/user/EmailLoginForm.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import type { LoginResult } from '../../api/auth'
import { useUserStore } from '../../store/user'

const userStore = useUserStore()

function handleLoginSuccess(result: LoginResult): void {
  userStore.loginSuccess(result.token, result.user)
  uni.showToast({ title: '登录成功', icon: 'success', duration: 800 })
  setTimeout(() => {
    uni.reLaunch({ url: '/pages/chat/index' })
  }, 500)
}
</script>

<style scoped lang="scss">
.login-page {
  display: flex;
  box-sizing: border-box;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 32px;
  background: var(--color-background);
}

.login-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 420px;
  width: 100%;
  max-width: 1000px;
  min-height: 600px;
  overflow: hidden;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-xl);
  background: var(--color-surface);
  box-shadow: var(--shadow-card);
}

.brand-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 44px 48px 36px;
  border-right: 1px solid var(--color-border);
  background: var(--color-surface-muted);
}

.brand-lockup,
.mobile-brand {
  display: flex;
  align-items: center;
  gap: 11px;
}

.brand-logo {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  border-radius: var(--radius-md);
  color: #fff;
  background: var(--color-primary);
  box-shadow: var(--shadow-xs);
}

.brand-name {
  color: var(--color-text);
  font-size: 18px;
  font-weight: 650;
  letter-spacing: -0.2px;
}

.brand-copy {
  display: flex;
  flex-direction: column;
  margin-top: 54px;
}

.brand-eyebrow {
  margin-bottom: 12px;
  color: var(--color-primary);
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 1px;
}

.brand-title {
  max-width: 390px;
  color: var(--color-text);
  font-size: 32px;
  font-weight: 650;
  line-height: 1.35;
  letter-spacing: -0.8px;
}

.brand-slogan {
  max-width: 410px;
  margin-top: 16px;
  color: var(--color-text-secondary);
  font-size: 14px;
  line-height: 1.8;
}

.capability-list {
  display: flex;
  flex-direction: column;
  gap: 22px;
  margin-top: 38px;
}

.capability-item {
  display: flex;
  align-items: flex-start;
  gap: 13px;
}

.capability-icon {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: 1px solid var(--color-primary-border);
  border-radius: var(--radius-md);
  color: var(--color-primary);
  background: var(--color-surface);
}

.capability-copy {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding-top: 1px;
}

.capability-title {
  color: var(--color-text);
  font-size: 14px;
  font-weight: 550;
  line-height: 1.5;
}

.capability-description {
  margin-top: 3px;
  color: var(--color-text-tertiary);
  font-size: 12px;
  line-height: 1.6;
}

.brand-footnote {
  margin-top: auto;
  padding-top: 36px;
  color: var(--color-text-tertiary);
  font-size: 11px;
}

.login-card {
  display: flex;
  flex-direction: column;
  justify-content: center;
  min-width: 0;
  padding: 42px 38px;
  background: var(--color-surface);
}

.mobile-brand { display: none; }

.card-heading {
  display: flex;
  flex-direction: column;
  margin-bottom: 30px;
}

.card-title {
  color: var(--color-text);
  font-size: 25px;
  font-weight: 650;
  letter-spacing: -0.4px;
}

.card-subtitle {
  margin-top: 8px;
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1.6;
}


.privacy-note {
  margin-top: 20px;
  color: var(--color-text-tertiary);
  font-size: 11px;
  line-height: 1.6;
  text-align: center;
}

@media screen and (max-width: 900px) {
  .login-layout { grid-template-columns: minmax(0, 1fr) 390px; }
  .brand-panel { padding: 36px; }
  .brand-title { font-size: 28px; }
  .login-card { padding: 36px 30px; }
}

@media screen and (max-width: 720px) {
  .login-page { padding: 28px 20px; }
  .login-layout { display: block; max-width: 440px; min-height: 0; }
  .brand-panel { display: none; }
  .login-card { padding: 34px 36px 30px; }
  .mobile-brand { display: flex; margin-bottom: 34px; }
  .card-heading { margin-bottom: 26px; }
}

@media screen and (max-width: 480px) {
  .login-page { padding: 20px 14px; }
  .login-layout { border-radius: var(--radius-lg); }
  .login-card { padding: 28px 22px 24px; }
  .mobile-brand { margin-bottom: 30px; }
  .card-title { font-size: 23px; }
}
</style>
