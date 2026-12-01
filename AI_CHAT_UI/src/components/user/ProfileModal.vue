<template>
  <AdminModal
    :visible="visible"
    title="个人中心"
    description="管理头像、昵称与账号信息"
    :saving="saving"
    @update:visible="handleModalVisibility"
  >
    <Loading v-if="loading && !user" text="正在加载账号资料" :size="24" />
    <ProfileForm
      v-else-if="user"
      ref="profileForm"
      :user="user"
      :saving="saving"
      @save="emit('save', $event)"
      @update:dirty="dirty = $event"
      @update:uploading="uploading = $event"
    />
    <Empty v-else icon="user" title="资料暂不可用" description="请关闭弹窗后重新打开。" />

    <template #footer>
      <view class="profile-footer">
        <button class="logout-button" :disabled="saving" @click="confirmLogout">
          <AppIcon name="logout" :size="16" />
          <text>退出登录</text>
        </button>
        <view class="footer-spacer" />
        <button class="footer-button cancel-button" :disabled="saving" @click="requestClose">取消</button>
        <button
          class="footer-button submit-button"
          :loading="saving"
          :disabled="saving || loading || uploading || !user"
          @click="profileForm?.submit()"
        >
          {{ saving ? '保存中' : '保存' }}
        </button>
      </view>
    </template>
  </AdminModal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import AdminModal from '@/components/admin/AdminModal.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import Empty from '@/components/common/Empty.vue'
import Loading from '@/components/common/Loading.vue'
import ProfileForm from '@/components/user/ProfileForm.vue'
import type { ProfilePayload } from '@/api/user'
import type { User } from '@/types'

const props = withDefaults(
  defineProps<{
    visible: boolean
    user: User | null
    loading?: boolean
    saving?: boolean
  }>(),
  { loading: false, saving: false },
)

const emit = defineEmits<{
  (event: 'update:visible', value: boolean): void
  (event: 'save', payload: ProfilePayload): void
  (event: 'logout'): void
}>()

const profileForm = ref<{ submit: () => void } | null>(null)
const dirty = ref(false)
const uploading = ref(false)

watch(
  () => props.visible,
  (visible) => {
    if (visible) dirty.value = false
  },
)

function close(): void {
  dirty.value = false
  emit('update:visible', false)
}

function requestClose(): void {
  if (props.saving) return
  if (!dirty.value) {
    close()
    return
  }
  uni.showModal({
    title: '退出编辑',
    content: '资料尚未保存，确定退出吗？',
    confirmText: '退出',
    confirmColor: '#d94b60',
    success: (result) => {
      if (result.confirm) close()
    },
  })
}

function handleModalVisibility(visible: boolean): void {
  if (visible) emit('update:visible', true)
  else requestClose()
}

function confirmLogout(): void {
  if (props.saving) return
  uni.showModal({
    title: '退出登录',
    content: dirty.value ? '确定退出当前账号吗？未保存的资料将丢失。' : '确定退出当前账号吗？',
    confirmText: '退出',
    confirmColor: '#d94b60',
    success: (result) => {
      if (!result.confirm) return
      dirty.value = false
      emit('logout')
    },
  })
}
</script>

<style scoped lang="scss">
.profile-footer { display: flex; width: 100%; align-items: center; gap: 10px; }
.footer-spacer { flex: 1; }
.footer-button, .logout-button { display: flex; box-sizing: border-box; min-width: 88px; min-height: 40px; align-items: center; justify-content: center; gap: 6px; margin: 0; padding: 0 16px; border-radius: var(--radius-md); font-size: 13px; font-weight: 500; line-height: 1; &::after { border: 0; } &[disabled] { opacity: 0.55; } }
.cancel-button { border: 1px solid var(--color-border); background: var(--color-surface); color: var(--color-text-secondary); }
.submit-button { border: 1px solid var(--color-primary); background: var(--color-primary); color: var(--color-surface); }
.logout-button { min-width: 0; padding: 0 10px; border: 1px solid transparent; background: transparent; color: var(--color-danger); }
/* #ifdef H5 */
.cancel-button:hover:not([disabled]) { border-color: var(--color-border-strong); background: var(--color-surface-muted); }
.submit-button:hover:not([disabled]) { border-color: var(--color-primary-hover); background: var(--color-primary-hover); }
.logout-button:hover:not([disabled]) { background: var(--color-danger-light); }
/* #endif */
@media screen and (max-width: 520px) {
  .profile-footer { flex-wrap: wrap; }
  .logout-button { order: 3; width: 100%; min-height: 40px; border-top: 1px solid var(--color-border); border-radius: 0; padding-top: 8px; }
  .footer-spacer { display: none; }
  .footer-button { flex: 1; min-width: 0; }
}
</style>