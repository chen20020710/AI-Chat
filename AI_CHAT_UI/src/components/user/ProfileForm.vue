<template>
  <view class="profile-form">
    <view class="identity-card">
      <view
        class="avatar-wrapper"
        role="button"
        aria-label="更换头像"
        :aria-disabled="saving || uploading"
        @click="handleChooseAvatar"
      >
        <image v-if="form.avatar" class="avatar" :src="form.avatar" mode="aspectFill" />
        <view v-else class="avatar avatar-placeholder">{{ avatarText }}</view>
        <view class="avatar-edit"><AppIcon name="upload" :size="14" /></view>
      </view>
      <view class="identity-copy">
        <text class="identity-title">个人头像</text>
        <text class="avatar-tip">点击头像更换，建议使用清晰的方形图片</text>
      </view>
      <text v-if="uploading" class="uploading-label">处理中...</text>
    </view>

    <view class="section-heading">
      <text class="section-title">基本资料</text>
      <text class="section-description">昵称会展示在你的对话工作台中</text>
    </view>
    <view class="form-card">
      <view class="form-field">
        <text class="field-label">昵称</text>
        <view class="input-shell">
          <AppIcon class="field-icon" name="user" :size="18" />
          <input
            v-model.trim="form.nickname"
            class="field-input"
            maxlength="30"
            placeholder="请输入昵称"
            placeholder-class="input-placeholder"
            aria-label="昵称"
            :disabled="saving"
          />
          <text class="character-count">{{ form.nickname.length }}/30</text>
        </view>
      </view>
      <view class="form-field readonly-field">
        <view class="field-copy">
          <text class="field-label">邮箱</text>
          <text class="field-hint">用于登录与身份验证</text>
        </view>
        <view class="readonly-value contact-value">
          <AppIcon name="mail" :size="16" />
          <text>{{ user?.email || '未绑定邮箱' }}</text>
        </view>
      </view>
      <view class="form-field readonly-field">
        <view class="field-copy">
          <text class="field-label">手机号</text>
          <text class="field-hint">存量账号的兼容登录标识</text>
        </view>
        <view class="readonly-value contact-value">
          <AppIcon name="phone" :size="16" />
          <text>{{ user?.phone || '未绑定' }}</text>
        </view>
      </view>
      <view class="form-field readonly-field">
        <view class="field-copy">
          <text class="field-label">账号角色</text>
          <text class="field-hint">由平台统一分配</text>
        </view>
        <text class="role-tag" :class="{ admin: user?.role === 'admin' }">
          <AppIcon name="shield" :size="14" />
          {{ user?.role === 'admin' ? '管理员' : '普通用户' }}
        </text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { uploadFile } from '../../api/request'
import type { ProfilePayload } from '../../api/user'
import type { User } from '../../types'

const props = withDefaults(
  defineProps<{
    user: User | null
    saving?: boolean
  }>(),
  { saving: false },
)

const emit = defineEmits<{
  (event: 'save', payload: ProfilePayload): void
  (event: 'update:dirty', value: boolean): void
  (event: 'update:uploading', value: boolean): void
}>()

const form = reactive<ProfilePayload>({ nickname: '', avatar: '' })
const uploading = ref(false)

const avatarText = computed(() => {
  const nickname = form.nickname || props.user?.nickname || 'U'
  return nickname.slice(0, 1).toUpperCase()
})
const dirty = computed(() =>
  form.nickname !== (props.user?.nickname || '') || form.avatar !== (props.user?.avatar || ''),
)

watch(
  () => props.user,
  (user) => {
    form.nickname = user?.nickname || ''
    form.avatar = user?.avatar || ''
  },
  { immediate: true },
)
watch(dirty, (value) => emit('update:dirty', value), { immediate: true })
watch(uploading, (value) => emit('update:uploading', value), { immediate: true })

// H5 使用 base64 开发占位；小程序/App 通过统一 uploadFile 上传。
function fileToBase64(file: File): Promise<string> {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result || ''))
    reader.onerror = () => reject(new Error('头像读取失败'))
    reader.readAsDataURL(file)
  })
}

function handleChooseAvatar(): void {
  if (uploading.value || props.saving) return
  uni.chooseImage({
    count: 1,
    sizeType: ['compressed'],
    success: async (result) => {
      const filePath = result.tempFilePaths[0]
      if (!filePath) return
      uploading.value = true
      try {
        // #ifdef H5
        const tempFiles = result.tempFiles as unknown
        const selectedFile = Array.isArray(tempFiles) ? tempFiles[0] : tempFiles
        if (typeof File !== 'undefined' && selectedFile instanceof File) {
          form.avatar = await fileToBase64(selectedFile)
        } else {
          form.avatar = filePath
        }
        // #endif
        // #ifndef H5
        form.avatar = await uploadFile(filePath)
        // #endif
      } catch {
        uni.showToast({ title: '头像处理失败，请重试', icon: 'none' })
      } finally {
        uploading.value = false
      }
    },
  })
}

function submit(): void {
  if (props.saving || uploading.value) return
  const nickname = form.nickname.trim()
  if (!nickname) {
    uni.showToast({ title: '请输入昵称', icon: 'none' })
    return
  }
  form.nickname = nickname
  emit('save', { nickname, avatar: form.avatar })
}

defineExpose({ submit })
</script>

<style scoped lang="scss">
.profile-form { width: 100%; }
.identity-card { display: flex; align-items: center; gap: 18px; padding: 24px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
.avatar-wrapper { position: relative; flex: none; width: 80px; height: 80px; cursor: pointer; }
.avatar { box-sizing: border-box; width: 80px; height: 80px; border: 3px solid var(--color-surface); border-radius: var(--radius-round); background: var(--color-primary-light); box-shadow: 0 0 0 1px var(--color-border); }
.avatar-placeholder { display: flex; align-items: center; justify-content: center; color: var(--color-primary); font-size: 28px; font-weight: 600; }
.avatar-edit { position: absolute; right: -2px; bottom: -2px; display: flex; align-items: center; justify-content: center; width: 28px; height: 28px; border: 3px solid var(--color-surface); border-radius: var(--radius-round); color: #fff; background: var(--color-primary); }
.identity-copy { display: flex; flex: 1; flex-direction: column; min-width: 0; }
.identity-title { color: var(--color-text); font-size: 15px; font-weight: 600; }
.avatar-tip { margin-top: 6px; color: var(--color-text-tertiary); font-size: 12px; line-height: 1.6; }
.uploading-label { flex: none; color: var(--color-primary); font-size: 12px; }
.section-heading { display: flex; align-items: baseline; justify-content: space-between; gap: 16px; margin: 26px 2px 10px; }
.section-title { color: var(--color-text); font-size: 14px; font-weight: 600; }
.section-description { color: var(--color-text-tertiary); font-size: 11px; text-align: right; }
.form-card { padding: 0 22px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
.form-field { padding: 20px 0; border-bottom: 1px solid var(--color-border); &:last-child { border-bottom: 0; } }
.field-label { display: block; margin-bottom: 9px; color: var(--color-text-secondary); font-size: 12px; font-weight: 550; }
.input-shell { display: flex; box-sizing: border-box; align-items: center; height: 46px; padding: 0 12px; border: 1px solid var(--color-border-strong); border-radius: var(--radius-md); background: var(--color-surface); transition: border-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); }
.field-icon { flex: none; margin-right: 9px; color: var(--color-text-tertiary); }
.field-input { flex: 1; min-width: 0; height: 100%; padding: 0; border: 0; outline: none; color: var(--color-text); font-size: 14px; background: transparent; }
.input-placeholder { color: var(--color-text-tertiary); }
.character-count { flex: none; margin-left: 8px; color: var(--color-text-tertiary); font-size: 11px; }
.readonly-field { display: flex; align-items: center; justify-content: space-between; gap: 20px; }
.field-copy { min-width: 0; }
.field-copy .field-label { margin-bottom: 3px; }
.field-hint { color: var(--color-text-tertiary); font-size: 11px; line-height: 1.5; }
.readonly-value { display: flex; flex: none; min-width: 0; align-items: center; gap: 7px; color: var(--color-text); font-size: 14px; }
.contact-value { max-width: 62%; }
.contact-value text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.readonly-value :first-child { color: var(--color-text-tertiary); }
.role-tag { display: inline-flex; flex: none; align-items: center; gap: 5px; padding: 5px 9px; border-radius: var(--radius-sm); color: var(--color-text-secondary); font-size: 12px; background: var(--color-surface-muted); &.admin { color: var(--color-primary); background: var(--color-primary-light); } }
/* #ifdef H5 */
.input-shell:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); }
.avatar-wrapper:hover .avatar { box-shadow: 0 0 0 2px var(--color-primary-border); }
/* #endif */
@media screen and (max-width: 520px) {
  .identity-card { gap: 15px; padding: 20px 16px; }
  .avatar-wrapper, .avatar { width: 68px; height: 68px; }
  .section-heading { align-items: flex-start; flex-direction: column; gap: 4px; }
  .section-description { text-align: left; }
  .form-card { padding: 0 16px; }
  .readonly-field { gap: 12px; }
  .field-hint { display: block; max-width: 150px; }
  .contact-value { max-width: 56%; }
}
@media screen and (max-width: 360px) {
  .identity-card { padding: 16px 12px; }
  .avatar-tip { font-size: 11px; }
  .readonly-field { align-items: flex-start; flex-direction: column; gap: 8px; }
  .contact-value { max-width: 100%; }
}
</style>