<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { useUserStore } from '@/store/user'

const userStore = useUserStore()
const emit = defineEmits<{(event: 'open-profile'): void}>()
const menuVisible = ref(false)
const nickname = computed(() => userStore.userInfo?.nickname || '未登录用户')
const avatarText = computed(() => nickname.value.slice(0, 1).toUpperCase())

function openProfile() {
  menuVisible.value = false
  emit('open-profile')
}

function navigate(url: string) {
  menuVisible.value = false
  uni.navigateTo({ url })
}

function logout() {
  menuVisible.value = false
  uni.showModal({
    title: '退出登录',
    content: '确定退出当前账号吗？',
    confirmText: '退出',
    success: (result) => {
      if (!result.confirm) return
      userStore.logout()
    },
  })
}
</script>

<template>
  <view class="user-panel">
    <view v-if="menuVisible" class="menu-mask" @click="menuVisible = false" />
    <view v-if="menuVisible" class="user-menu" role="menu">
      <view class="menu-header">
        <text class="menu-header-name">{{ nickname }}</text>
        <text class="menu-header-caption">{{ userStore.isAdmin ? '管理员账号' : '个人账号' }}</text>
      </view>
      <button class="menu-item" role="menuitem" @click="openProfile">
        <AppIcon name="user" :size="17" /><text>个人信息</text>
      </button>
      <button v-if="userStore.isAdmin" class="menu-item" role="menuitem" @click="navigate('/pages/admin/index')">
        <AppIcon name="layout" :size="17" /><text>管理后台</text>
      </button>
      <view class="menu-divider" />
      <button class="menu-item danger" role="menuitem" @click="logout">
        <AppIcon name="logout" :size="17" /><text>退出登录</text>
      </button>
    </view>

    <button class="user-trigger" aria-label="打开用户菜单" :aria-expanded="menuVisible" @click="menuVisible = !menuVisible">
      <image v-if="userStore.userInfo?.avatar" class="avatar" :src="userStore.userInfo.avatar" mode="aspectFill" />
      <view v-else class="avatar avatar-fallback">{{ avatarText }}</view>
      <view class="user-copy">
        <text class="nickname">{{ nickname }}</text>
        <text class="user-caption">{{ userStore.isAdmin ? '管理员' : '个人账号' }}</text>
      </view>
      <AppIcon class="more" name="more" :size="18" />
    </button>
  </view>
</template>

<style scoped lang="scss">
.user-panel {
  position: relative;
  flex-shrink: 0;
  padding: 10px 12px calc(10px + env(safe-area-inset-bottom));
  border-top: 1px solid var(--color-border);
  background: var(--color-sidebar);
}

.user-trigger {
  display: flex;
  box-sizing: border-box;
  align-items: center;
  width: 100%;
  min-height: 50px;
  margin: 0;
  padding: 6px 8px;
  border: 0;
  border-radius: var(--radius-md);
  line-height: 1.3;
  text-align: left;
  background: transparent;
  transition: background var(--duration-fast) var(--ease-standard);
  &::after { border: 0; }
  &:active { background: var(--color-surface-muted); }
}

.avatar { flex-shrink: 0; width: 34px; height: 34px; border-radius: var(--radius-round); }
.avatar-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--color-primary-border);
  color: var(--color-primary);
  font-size: 14px;
  font-weight: 600;
  background: var(--color-primary-light);
}

.user-copy { display: flex; flex: 1; flex-direction: column; min-width: 0; margin-left: 10px; }
.nickname { overflow: hidden; color: var(--color-text); font-size: 13px; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
.user-caption { margin-top: 2px; color: var(--color-text-tertiary); font-size: 10px; }
.more { flex: none; margin-left: 8px; color: var(--color-text-tertiary); }

.menu-mask { position: fixed; z-index: 90; inset: 0; }
.user-menu {
  position: absolute;
  z-index: 100;
  right: 12px;
  bottom: calc(72px + env(safe-area-inset-bottom));
  left: 12px;
  padding: 6px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  background: var(--color-surface);
  box-shadow: var(--shadow-popover);
  animation: menu-in 180ms var(--ease-standard);
}
.menu-header { display: flex; flex-direction: column; padding: 9px 10px 11px; border-bottom: 1px solid var(--color-border); margin-bottom: 5px; }
.menu-header-name { overflow: hidden; color: var(--color-text); font-size: 13px; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.menu-header-caption { margin-top: 3px; color: var(--color-text-tertiary); font-size: 10px; }
.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 40px;
  margin: 0;
  padding: 0 10px;
  border: 0;
  border-radius: var(--radius-sm);
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1;
  text-align: left;
  background: transparent;
  &::after { border: 0; }
  &:active { background: var(--color-surface-muted); }
  &.danger { color: var(--color-danger); }
}
.menu-divider { height: 1px; margin: 5px 6px; background: var(--color-border); }

/* #ifdef H5 */
.user-trigger:hover, .menu-item:hover { color: var(--color-text); background: var(--color-surface-muted); }
.menu-item.danger:hover { color: var(--color-danger); background: rgba(220, 68, 76, 0.06); }
/* #endif */

@keyframes menu-in {
  from { opacity: 0; transform: translateY(6px) scale(0.99); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

@media screen and (max-width: 767px) {
  .menu-item { min-height: 44px; }
}
</style>
