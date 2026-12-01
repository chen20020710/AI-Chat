<template>
  <view class="admin-shell">
    <view class="mobile-header">
      <view class="mobile-brand">
        <view class="mobile-brand-icon"><AppIcon name="shield" :size="19" /></view>
        <view class="mobile-brand-copy">
          <text class="mobile-brand-name">AI Chat</text>
          <text class="mobile-brand-caption">管理工作台</text>
        </view>
      </view>
      <button
        class="menu-button"
        aria-label="打开管理导航"
        :aria-expanded="menuOpen"
        @click="menuOpen = !menuOpen"
      >
        <AppIcon :name="menuOpen ? 'close' : 'menu'" :size="21" />
      </button>
    </view>

    <view v-if="menuOpen" class="nav-backdrop" @click="menuOpen = false" />

    <view class="admin-sidebar" :class="{ 'is-open': menuOpen }">
      <view class="sidebar-brand">
        <view class="brand-icon"><AppIcon name="shield" :size="22" /></view>
        <view class="brand-copy">
          <text class="brand-name">AI Chat</text>
          <text class="brand-caption">管理工作台</text>
        </view>
        <button class="sidebar-close" aria-label="关闭管理导航" @click="menuOpen = false">
          <AppIcon name="close" :size="19" />
        </button>
      </view>

      <view class="nav-caption">工作空间</view>
      <view class="sidebar-nav" role="navigation" aria-label="后台管理导航">
        <button
          v-for="item in navItems"
          :key="item.key"
          class="nav-item"
          :class="{ active: active === item.key }"
          :aria-current="active === item.key ? 'page' : undefined"
          @click="openSection(item.key, item.url)"
        >
          <AppIcon :name="item.icon" :size="18" />
          <text class="nav-label">{{ item.label }}</text>
          <AppIcon v-if="active === item.key" name="chevron-right" :size="15" />
        </button>
      </view>

      <view class="sidebar-footer">
        <view class="security-note">
          <AppIcon name="lock" :size="15" />
          <text>仅限管理员安全访问</text>
        </view>
        <button class="back-button" @click="emit('back')">
          <AppIcon name="arrow-left" :size="18" />
          <text>返回对话</text>
        </button>
      </view>
    </view>

    <view class="admin-main">
      <view class="admin-content"><slot /></view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'

type AdminSection = 'overview' | 'models' | 'agents' | 'tools' | 'users'

const props = defineProps<{
  active: AdminSection
}>()

const emit = defineEmits<{
  (event: 'back'): void
}>()

const menuOpen = ref(false)
const navItems = [
  { key: 'overview', label: '概览', icon: 'layout', url: '/pages/admin/index' },
  { key: 'models', label: '模型配置', icon: 'cpu', url: '/pages/admin/models/index' },
  { key: 'agents', label: '智能体', icon: 'bot', url: '/pages/admin/agents/index' },
  { key: 'tools', label: '工具插件', icon: 'wrench', url: '/pages/admin/tools/index' },
  { key: 'users', label: '用户管理', icon: 'users', url: '/pages/admin/users/index' },
] as const

function openSection(section: AdminSection, url: string): void {
  menuOpen.value = false
  if (section === props.active) return
  uni.navigateTo({ url })
}
</script>

<style scoped lang="scss">
.admin-shell {
  min-height: 100vh;
  background: var(--color-background);
  color: var(--color-text);
}

/* #ifdef H5 */
.admin-shell {
  height: 100vh;
  overflow-y: auto;
}
/* #endif */

.mobile-header,
.sidebar-close,
.nav-backdrop {
  display: none;
}

.admin-sidebar {
  position: fixed;
  z-index: 100;
  top: 0;
  bottom: 0;
  left: 0;
  box-sizing: border-box;
  display: flex;
  width: 200px;
  flex-direction: column;
  padding: 24px 14px 18px;
  border-right: 1px solid var(--color-border);
  background: var(--color-surface);
}

.sidebar-brand,
.mobile-brand {
  display: flex;
  align-items: center;
}

.sidebar-brand {
  min-height: 44px;
  padding: 0 10px;
}

.brand-icon,
.mobile-brand-icon {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-md);
  background: var(--color-primary);
  color: var(--color-surface);
  box-shadow: var(--shadow-xs);
}

.brand-icon {
  width: 38px;
  height: 38px;
}

.brand-copy,
.mobile-brand-copy {
  display: flex;
  min-width: 0;
  flex-direction: column;
  margin-left: 11px;
}

.brand-name,
.mobile-brand-name {
  color: var(--color-text);
  font-size: 16px;
  font-weight: 700;
  letter-spacing: -0.2px;
  line-height: 1.3;
}

.brand-caption,
.mobile-brand-caption {
  margin-top: 3px;
  color: var(--color-text-tertiary);
  font-size: 11px;
  line-height: 1.2;
}

.nav-caption {
  margin: 32px 12px 10px;
  color: var(--color-text-tertiary);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
}

.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.nav-item,
.back-button,
.menu-button,
.sidebar-close {
  box-sizing: border-box;
  display: flex;
  align-items: center;
  margin: 0;
  border: 0;
  background: transparent;
  line-height: 1;
  text-align: left;
  transition: color var(--duration-fast) var(--ease-standard),
    background-color var(--duration-fast) var(--ease-standard);

  &::after {
    border: 0;
  }
}

/* 必须位于上方 display:flex 组规则之后，否则会被覆盖导致桌面端异常显示 × */
.sidebar-close {
  display: none;
}

.nav-item {
  width: 100%;
  min-height: 44px;
  gap: 11px;
  padding: 0 12px;
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  font-size: 13px;
  font-weight: 500;

  &.active {
    background: var(--color-primary-light);
    color: var(--color-primary);
    font-weight: 600;
  }

  /* #ifdef H5 */
  &:hover:not(.active) {
    background: var(--color-surface-muted);
    color: var(--color-text);
  }
  /* #endif */
}

.nav-label {
  flex: 1;
}

.sidebar-footer {
  margin-top: auto;
  padding-top: 20px;
  border-top: 1px solid var(--color-border);
}

.security-note {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 0 11px 14px;
  color: var(--color-text-tertiary);
  font-size: 11px;
}

.back-button {
  width: 100%;
  min-height: 42px;
  gap: 10px;
  padding: 0 12px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  font-size: 13px;

  /* #ifdef H5 */
  &:hover {
    border-color: var(--color-primary-border);
    background: var(--color-primary-light);
    color: var(--color-primary);
  }
  /* #endif */
}

.admin-main {
  box-sizing: border-box;
  min-height: 100vh;
  margin-left: 200px;
}

.admin-content {
  box-sizing: border-box;
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
  padding: 28px 28px 48px;
}

@media screen and (min-width: 1100px) {
  .admin-sidebar {
    width: 232px;
    padding-right: 16px;
    padding-left: 16px;
  }

  .admin-main {
    margin-left: 232px;
  }

  .admin-content {
    padding: 32px 36px 56px;
  }
}

@media screen and (min-width: 1440px) {
  .admin-content {
    padding-right: 44px;
    padding-left: 44px;
  }
}

@media screen and (max-width: 767px) {
  .mobile-header {
    position: sticky;
    z-index: 90;
    top: 0;
    box-sizing: border-box;
    display: flex;
    height: 64px;
    align-items: center;
    justify-content: space-between;
    padding: 0 16px;
    border-bottom: 1px solid var(--color-border);
    background: var(--color-surface);
  }

  .mobile-brand-icon {
    width: 34px;
    height: 34px;
  }

  .mobile-brand-name {
    font-size: 15px;
  }

  .menu-button,
  .sidebar-close {
    display: flex;
    width: 40px;
    height: 40px;
    align-items: center;
    justify-content: center;
    padding: 0;
    border-radius: var(--radius-md);
    color: var(--color-text-secondary);
  }

  .nav-backdrop {
    position: fixed;
    z-index: 998;
    inset: 0;
    display: block;
    background: rgba(24, 32, 51, 0.42);
  }

  .admin-sidebar {
    z-index: 999;
    width: min(292px, 84vw);
    padding: 18px 14px;
    box-shadow: var(--shadow-popover);
    transform: translateX(-102%);
    transition: transform var(--duration-normal) var(--ease-standard);

    &.is-open {
      transform: translateX(0);
    }
  }

  .sidebar-brand {
    padding: 0 6px;
  }

  .sidebar-close {
    flex: none;
    margin-left: auto;
  }

  .nav-caption {
    margin-top: 26px;
  }

  .admin-main {
    margin-left: 0;
  }

  .admin-content {
    padding: 22px 16px 40px;
  }
}

@media screen and (max-width: 480px) {
  .admin-content {
    padding: 18px 14px 32px;
  }
}
</style>
