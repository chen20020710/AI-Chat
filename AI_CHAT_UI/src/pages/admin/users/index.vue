<template>
  <AdminShell active="users" @back="backToChat">
    <AdminPageHeader title="用户管理" description="查询用户、调整权限与账号状态，执行密码和账号维护。" />

    <view class="toolbar">
      <view class="search-field">
        <AppIcon name="search" :size="18" />
        <input
          v-model="keyword"
          class="search-input"
          placeholder="搜索昵称、邮箱或手机号"
          placeholder-class="search-placeholder"
          confirm-type="search"
          aria-label="搜索用户"
          @confirm="handleSearch"
        />
      </view>
      <button class="secondary-button" :disabled="loading" @click="handleSearch">搜索</button>
      <button class="primary-button" :disabled="loading" @click="openCreateModal">
        <AppIcon name="plus" :size="16" />
        <text>新建用户</text>
      </button>
    </view>

    <view v-if="loadError" class="error-state" role="alert">
      <AppIcon name="alert" :size="24" />
      <text>{{ loadError }}</text>
      <button class="secondary-button" @click="loadUsers">重试</button>
    </view>
    <Loading v-else-if="loading && users.length === 0" text="正在加载用户列表" :size="26" />
    <Empty
      v-else-if="users.length === 0"
      icon="user"
      :title="keyword ? '未找到匹配用户' : '暂无用户'"
      :description="keyword ? '请尝试其他昵称、邮箱或手机号。' : '暂无用户，请点击右上角「+ 新建用户」创建账号。'"
    />

    <template v-else>
      <view class="user-table">
        <view class="user-row table-header">
          <text>用户</text><text>联系方式</text><text>角色</text><text>注册时间</text><text>状态</text><text>操作</text>
        </view>
        <view v-for="item in users" :key="item.id" class="user-row">
          <view class="user-identity">
            <image v-if="item.avatar" class="avatar" :src="item.avatar" mode="aspectFill" />
            <view v-else class="avatar avatar-placeholder">{{ getUserAvatarText(item) }}</view>
            <view class="user-copy">
              <view class="nickname-line"><text class="nickname">{{ item.nickname }}</text><text v-if="isSelf(item)" class="self-tag">自己</text></view>
              <text class="user-id">ID: {{ item.id }}</text>
            </view>
          </view>
          <view class="contact-info">
            <view v-if="item.email" class="contact-line"><AppIcon name="mail" :size="14" /><text :title="item.email">{{ item.email }}</text></view>
            <view class="contact-line" :class="{ muted: !item.phone }"><AppIcon name="phone" :size="14" /><text>{{ item.phone || '未绑定手机' }}</text></view>
          </view>
          <picker
            class="role-picker"
            :range="roleOptions"
            range-key="label"
            :value="roleIndex(item)"
            :disabled="isSelf(item)"
            @change="changeRole(item, $event)"
          >
            <view class="role-select" :class="[item.role === 'admin' ? 'is-admin' : 'is-user', { disabled: isSelf(item) }]" :title="isSelf(item) ? '不能修改自己的角色' : ''">
              <view class="role-select-icon"><AppIcon name="shield" :size="14" /></view>
              <text class="role-select-label">{{ item.role === 'admin' ? '管理员' : '普通用户' }}</text>
              <view class="role-chevron"><AppIcon name="chevron-down" :size="14" /></view>
            </view>
          </picker>
          <text class="date-text">{{ formatDate(item.createdAt) }}</text>
          <view class="status-switch" @click="notifySelfStatus(item)">
            <switch
              :checked="item.status === 1"
              :disabled="isSelf(item) || updatingUserId === item.id"
              color="#4f46e5"
              :aria-label="`${item.nickname} 的账号状态`"
              @change="changeUserStatus(item, $event)"
            />
          </view>
          <view class="row-actions">
            <button class="action-button" :disabled="updatingUserId === item.id" @click="openPasswordModal(item)">改密</button>
            <button
              class="action-button danger-button"
              :disabled="isSelf(item) || updatingUserId === item.id"
              :title="isSelf(item) ? '不能删除当前登录账号' : ''"
              @click="openDeleteModal(item)"
            >删除</button>
          </view>
        </view>
      </view>

      <view class="mobile-user-list">
        <view v-for="item in users" :key="item.id" class="user-card">
          <view class="mobile-card-header">
            <view class="user-identity">
              <image v-if="item.avatar" class="avatar" :src="item.avatar" mode="aspectFill" />
              <view v-else class="avatar avatar-placeholder">{{ getUserAvatarText(item) }}</view>
              <view class="user-copy">
                <view class="nickname-line"><text class="nickname">{{ item.nickname }}</text><text v-if="isSelf(item)" class="self-tag">自己</text></view>
                <text class="date-text">{{ formatDate(item.createdAt) }} 注册</text>
              </view>
            </view>
            <switch
              :checked="item.status === 1"
              :disabled="isSelf(item) || updatingUserId === item.id"
              color="#4f46e5"
              :aria-label="`${item.nickname} 的账号状态`"
              @change="changeUserStatus(item, $event)"
            />
          </view>
          <view class="mobile-contact">
            <view v-if="item.email" class="contact-line"><AppIcon name="mail" :size="15" /><text>{{ item.email }}</text></view>
            <view class="contact-line muted"><AppIcon name="phone" :size="15" /><text>{{ item.phone || '未绑定手机' }}</text></view>
          </view>
          <view class="mobile-card-footer">
            <picker class="role-picker" :range="roleOptions" range-key="label" :value="roleIndex(item)" :disabled="isSelf(item)" @change="changeRole(item, $event)">
              <view class="role-select" :class="[item.role === 'admin' ? 'is-admin' : 'is-user', { disabled: isSelf(item) }]" :title="isSelf(item) ? '不能修改自己的角色' : ''">
                <view class="role-select-icon"><AppIcon name="shield" :size="14" /></view>
                <text class="role-select-label">{{ item.role === 'admin' ? '管理员' : '普通用户' }}</text>
                <view class="role-chevron"><AppIcon name="chevron-down" :size="14" /></view>
              </view>
            </picker>
            <view class="row-actions">
              <button class="action-button" @click="openPasswordModal(item)">修改密码</button>
              <button class="action-button danger-button" :disabled="isSelf(item)" @click="openDeleteModal(item)">删除</button>
            </view>
          </view>
          <text v-if="isSelf(item)" class="self-note">不能降低自己的权限、禁用自己的账号或删除自己</text>
        </view>
      </view>

      <AdminPagination :page="page" :total="total" :page-size="pageSize" :disabled="loading" @change="changePage" />
    </template>

    <AdminModal
      :visible="passwordModalVisible"
      title="修改用户密码"
      :description="passwordTarget ? `为 ${passwordTarget.nickname} 设置新密码` : ''"
      :saving="passwordSaving"
      @update:visible="handlePasswordVisibility"
    >
      <view class="modal-form">
        <view v-if="passwordTarget" class="target-account">
          <AppIcon name="user" :size="17" /><text>{{ passwordTarget.email || passwordTarget.phone || passwordTarget.id }}</text>
        </view>
        <text class="modal-label">新密码</text>
        <view class="password-field" :class="{ invalid: passwordError }">
          <AppIcon name="lock" :size="18" />
          <input
            v-model="newPassword"
            class="password-input"
            :type="showPassword ? 'text' : 'password'"
            placeholder="请输入 8–72 字节的新密码"
            autocomplete="new-password"
            :aria-invalid="Boolean(passwordError)"
            @input="passwordError = ''"
            @keydown="updateCapsLock"
            @keyup="updateCapsLock"
            @confirm="handlePasswordSubmit"
          />
          <button class="password-toggle" :aria-label="showPassword ? '隐藏密码' : '显示密码'" @click="showPassword = !showPassword">
            <AppIcon :name="showPassword ? 'eye-off' : 'eye'" :size="18" />
          </button>
        </view>
        <text v-if="passwordError" class="modal-error" role="alert">{{ passwordError }}</text>
        <text v-else-if="capsLockOn" class="caps-tip" role="status">大写锁定已开启</text>
        <text class="password-hint">{{ isSelf(passwordTarget) ? '修改自己的密码后，需要重新登录。' : '修改后该用户需使用新密码登录。' }}</text>
      </view>
      <template #footer>
        <button class="modal-button cancel-modal-button" :disabled="passwordSaving" @click="closePasswordModal">取消</button>
        <button class="modal-button confirm-modal-button" :loading="passwordSaving" :disabled="passwordSaving" @click="handlePasswordSubmit">
          {{ passwordSaving ? '提交中' : '确认修改' }}
        </button>
      </template>
    </AdminModal>

    <AdminModal
      :visible="deleteModalVisible"
      title="删除用户"
      description="此操作不可恢复，请再次确认。"
      :saving="deleteSaving"
      @update:visible="handleDeleteVisibility"
    >
      <view v-if="deleteTarget" class="delete-confirmation">
        <view class="delete-icon"><AppIcon name="trash" :size="24" /></view>
        <text class="delete-title">确定删除「{{ deleteTarget.nickname }}」吗？</text>
        <text class="delete-description">将删除其会话与消息；历史调用日志保留但匿名化。已删除用户无法登录。</text>
      </view>
      <template #footer>
        <button class="modal-button cancel-modal-button" :disabled="deleteSaving" @click="closeDeleteModal">取消</button>
        <button class="modal-button delete-confirm-button" :loading="deleteSaving" :disabled="deleteSaving" @click="handleDelete">
          {{ deleteSaving ? '删除中' : '确认删除' }}
        </button>
      </template>
    </AdminModal>

    <AdminModal
      :visible="roleModalVisible"
      title="修改用户角色"
      description="调整后立即生效，影响该用户可访问的功能范围。"
      :saving="roleSaving"
      @update:visible="handleRoleVisibility"
    >
      <view v-if="roleTarget" class="role-confirmation">
        <view class="role-icon"><AppIcon name="user" :size="24" /></view>
        <text class="role-title">确定将「{{ roleTarget.nickname }}」设为{{ pendingRoleLabel }}吗？</text>
        <text class="role-description">{{ roleHint }}</text>
      </view>
      <template #footer>
        <button class="modal-button cancel-modal-button" :disabled="roleSaving" @click="closeRoleModal">取消</button>
        <button class="modal-button confirm-modal-button" :loading="roleSaving" :disabled="roleSaving" @click="confirmRoleChange">
          {{ roleSaving ? '提交中' : '确认修改' }}
        </button>
      </template>
    </AdminModal>

    <AdminModal
      :visible="createModalVisible"
      title="新建用户"
      description="由管理员创建的账号，邮箱和手机号至少填一项。"
      :saving="createSaving"
      @update:visible="handleCreateVisibility"
    >
      <view class="modal-form">
        <text class="modal-label">昵称 *</text>
        <input v-model.trim="createForm.nickname" class="create-field" placeholder="1-64 个字符" @input="createErrors.nickname = ''" />
        <text v-if="createErrors.nickname" class="modal-error">{{ createErrors.nickname }}</text>

        <text class="modal-label">邮箱</text>
        <input v-model.trim="createForm.email" class="create-field" placeholder="user@example.com" type="email" @input="createErrors.email = ''" />
        <text v-if="createErrors.email" class="modal-error">{{ createErrors.email }}</text>

        <text class="modal-label">手机号</text>
        <input v-model.trim="createForm.phone" class="create-field" placeholder="+86 手机号" @input="createErrors.phone = ''" />
        <text v-if="createErrors.phone" class="modal-error">{{ createErrors.phone }}</text>

        <text class="modal-label">密码 *</text>
        <input v-model="createForm.password" class="create-field" :type="createShowPassword ? 'text' : 'password'" placeholder="8–72 字节" @input="createErrors.password = ''" />
        <text v-if="createErrors.password" class="modal-error">{{ createErrors.password }}</text>

        <text class="modal-label">角色</text>
        <picker class="role-picker" :range="roleOptions" range-key="label" :value="createRoleIndex" @change="onCreateRoleChange">
          <view class="role-select" :class="[createForm.role === 'admin' ? 'is-admin' : 'is-user']">
            <view class="role-select-icon"><AppIcon name="shield" :size="14" /></view>
            <text class="role-select-label">{{ roleOptions[createRoleIndex]?.label || '普通用户' }}</text>
            <view class="role-chevron"><AppIcon name="chevron-down" :size="14" /></view>
          </view>
        </picker>

        <view class="create-switch-row">
          <text class="modal-label-inline">创建后即启用</text>
          <switch :checked="createForm.status === 1" color="#4f46e5" @change="onCreateStatusChange" />
        </view>
      </view>
      <template #footer>
        <button class="modal-button cancel-modal-button" :disabled="createSaving" @click="closeCreateModal">取消</button>
        <button class="modal-button confirm-modal-button" :loading="createSaving" :disabled="createSaving" @click="handleCreateSubmit">
          {{ createSaving ? '创建中' : '确认创建' }}
        </button>
      </template>
    </AdminModal>
  </AdminShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AdminModal from '@/components/admin/AdminModal.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminShell from '@/components/admin/AdminShell.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import Empty from '@/components/common/Empty.vue'
import Loading from '@/components/common/Loading.vue'
import { createAdminUser, deleteAdminUser, getAdminUsers, updateAdminUser, updateAdminUserPassword } from '@/api/admin'
import { useUserStore } from '@/store/user'
import type { User } from '@/types'
import { validatePassword } from '@/utils/password'

const userStore = useUserStore()
const roleOptions: Array<{ label: string; value: User['role'] }> = [
  { label: '普通用户', value: 'user' },
  { label: '管理员', value: 'admin' },
]
const users = ref<User[]>([])
const keyword = ref('')
const page = ref(1)
const pageSize = 20
const total = ref(0)
const loading = ref(false)
const loadError = ref('')
const updatingUserId = ref('')

const passwordModalVisible = ref(false)
const passwordTarget = ref<User | null>(null)
const newPassword = ref('')
const showPassword = ref(false)
const passwordError = ref('')
const passwordSaving = ref(false)
const capsLockOn = ref(false)
const deleteModalVisible = ref(false)
const deleteTarget = ref<User | null>(null)
const deleteSaving = ref(false)
const roleModalVisible = ref(false)
const roleTarget = ref<User | null>(null)
const pendingRole = ref<User['role']>('user')
const roleSaving = ref(false)

// 新建用户
const createModalVisible = ref(false)
const createSaving = ref(false)
const createShowPassword = ref(false)
const createRoleIndex = ref(0)
const createForm = ref<{ nickname: string; email: string; phone: string; password: string; role: User['role']; status: number }>({
  nickname: '',
  email: '',
  phone: '',
  password: '',
  role: 'user',
  status: 1,
})
const createErrors = ref<{ nickname: string; email: string; phone: string; password: string }>({ nickname: '', email: '', phone: '', password: '' })

const isSelf = (user: User | null): boolean => Boolean(user && userStore.userInfo?.id === user.id)
const roleIndex = (user: User): number => Math.max(0, roleOptions.findIndex((option) => option.value === user.role))
const formatDate = (value: string): string => value ? value.slice(0, 10) : '-'
const getUserAvatarText = (user: User): string => (user.nickname || user.email || 'U').slice(0, 1).toUpperCase()
const pendingRoleLabel = computed(() => pendingRole.value === 'admin' ? '管理员' : '普通用户')
const roleHint = computed(() => pendingRole.value === 'admin'
  ? '该用户将获得管理后台的完整访问权限，请谨慎授予。'
  : '该用户将仅能使用对话功能，无法访问管理后台。')

async function loadUsers(): Promise<void> {
  if (loading.value) return
  loading.value = true
  loadError.value = ''
  try {
    const result = await getAdminUsers({ keyword: keyword.value.trim(), page: page.value, pageSize })
    users.value = result.list
    total.value = result.total
  } catch (error) {
    users.value = []
    total.value = 0
    loadError.value = error instanceof Error ? error.message : '用户列表加载失败'
  } finally {
    loading.value = false
  }
}

function handleSearch(): void {
  page.value = 1
  loadUsers()
}

function changePage(nextPage: number): void {
  page.value = nextPage
  loadUsers()
}

function changeRole(user: User, event: { detail: { value: string | number } }): void {
  if (isSelf(user)) {
    uni.showToast({ title: '不能修改自己的角色', icon: 'none' })
    return
  }
  const role = roleOptions[Number(event.detail.value)]?.value
  if (!role || role === user.role) return
  roleTarget.value = user
  pendingRole.value = role
  roleModalVisible.value = true
}

function closeRoleModal(): void {
  if (roleSaving.value) return
  roleModalVisible.value = false
  roleTarget.value = null
}

function handleRoleVisibility(visible: boolean): void {
  if (visible) roleModalVisible.value = true
  else closeRoleModal()
}

async function confirmRoleChange(): Promise<void> {
  if (!roleTarget.value || roleSaving.value) return
  roleSaving.value = true
  const target = roleTarget.value
  const role = pendingRole.value
  try {
    await updateAdminUser(target.id, { role })
    uni.showToast({ title: '角色已更新', icon: 'success' })
    roleModalVisible.value = false
    await loadUsers()
  } catch {
    // 请求层统一展示错误。
  } finally {
    roleSaving.value = false
  }
}

function notifySelfStatus(user: User): void {
  if (isSelf(user)) uni.showToast({ title: '不能禁用自己的账号', icon: 'none' })
}

async function changeUserStatus(user: User, event: Event): Promise<void> {
  const checked = (event as unknown as { detail: { value: boolean } }).detail.value
  if (isSelf(user)) {
    notifySelfStatus(user)
    return
  }
  if (updatingUserId.value) return
  const previousStatus = user.status
  user.status = checked ? 1 : 0
  updatingUserId.value = user.id
  try {
    // 保留现有状态更新请求方式与字段，不改写为另一种提交格式。
    await updateAdminUser(user.id, { status: user.status })
    uni.showToast({ title: '状态已更新', icon: 'success' })
  } catch {
    user.status = previousStatus
  } finally {
    updatingUserId.value = ''
  }
}

function openPasswordModal(user: User): void {
  passwordTarget.value = user
  newPassword.value = ''
  passwordError.value = ''
  capsLockOn.value = false
  showPassword.value = false
  passwordModalVisible.value = true
}

function closePasswordModal(): void {
  if (passwordSaving.value) return
  passwordModalVisible.value = false
  passwordError.value = ''
  newPassword.value = ''
}

function handlePasswordVisibility(visible: boolean): void {
  if (visible) passwordModalVisible.value = true
  else closePasswordModal()
}

function updateCapsLock(event: KeyboardEvent): void {
  if (typeof event.getModifierState === 'function') capsLockOn.value = event.getModifierState('CapsLock')
}

async function handlePasswordSubmit(): Promise<void> {
  if (!passwordTarget.value || passwordSaving.value) return
  passwordError.value = validatePassword(newPassword.value)
  if (passwordError.value) return
  const target = passwordTarget.value
  passwordSaving.value = true
  try {
    await updateAdminUserPassword(target.id, newPassword.value)
    newPassword.value = ''
    passwordModalVisible.value = false
    if (isSelf(target)) {
      userStore.logout()
      uni.showToast({ title: '密码已修改，请重新登录', icon: 'none', duration: 1200 })
    } else {
      uni.showToast({ title: '密码已修改', icon: 'success' })
    }
  } catch {
    // 请求层统一展示错误，弹窗保留当前输入。
  } finally {
    passwordSaving.value = false
  }
}

function openDeleteModal(user: User): void {
  if (isSelf(user)) {
    uni.showToast({ title: '不能删除当前登录账号', icon: 'none' })
    return
  }
  deleteTarget.value = user
  deleteModalVisible.value = true
}

function closeDeleteModal(): void {
  if (deleteSaving.value) return
  deleteModalVisible.value = false
}

function handleDeleteVisibility(visible: boolean): void {
  if (visible) deleteModalVisible.value = true
  else closeDeleteModal()
}

async function handleDelete(): Promise<void> {
  if (!deleteTarget.value || deleteSaving.value || isSelf(deleteTarget.value)) return
  deleteSaving.value = true
  const shouldGoBack = users.value.length === 1 && page.value > 1
  try {
    await deleteAdminUser(deleteTarget.value.id)
    deleteModalVisible.value = false
    if (shouldGoBack) page.value -= 1
    uni.showToast({ title: '用户已删除', icon: 'success' })
    await loadUsers()
  } catch {
    // 请求层统一展示错误。
  } finally {
    deleteSaving.value = false
  }
}

function backToChat(): void {
  uni.reLaunch({ url: '/pages/chat/index' })
}

function resetCreateForm(): void {
  createForm.value = { nickname: '', email: '', phone: '', password: '', role: 'user', status: 1 }
  createErrors.value = { nickname: '', email: '', phone: '', password: '' }
  createRoleIndex.value = 0
  createShowPassword.value = false
}

function openCreateModal(): void {
  resetCreateForm()
  createModalVisible.value = true
}

function closeCreateModal(): void {
  if (createSaving.value) return
  createModalVisible.value = false
  resetCreateForm()
}

function handleCreateVisibility(visible: boolean): void {
  if (visible) createModalVisible.value = true
  else closeCreateModal()
}

function onCreateRoleChange(event: Event): void {
  const value = Number((event as unknown as { detail: { value: string | number } }).detail.value)
  createRoleIndex.value = value
  const picked = roleOptions[value]?.value
  if (picked) createForm.value.role = picked
}

function onCreateStatusChange(event: Event): void {
  const checked = (event as unknown as { detail: { value: boolean } }).detail.value
  createForm.value.status = checked ? 1 : 0
}

async function handleCreateSubmit(): Promise<void> {
  const f = createForm.value
  // 前端基础校验（后端也会校验）
  if (!f.nickname.trim()) { createErrors.value.nickname = '请填写昵称'; return }
  if (f.nickname.trim().length > 64) { createErrors.value.nickname = '昵称不超过 64 字符'; return }
  if (!f.password) { createErrors.value.password = '请填写密码'; return }
  const pwdErr = validatePassword(f.password)
  if (pwdErr) { createErrors.value.password = pwdErr; return }
  if (!f.email.trim() && !f.phone.trim()) {
    uni.showToast({ title: '邮箱或手机号至少填一项', icon: 'none' }); return
  }

  createSaving.value = true
  try {
    await createAdminUser({
      nickname: f.nickname.trim(),
      email: f.email.trim() || undefined,
      phone: f.phone.trim() || undefined,
      password: f.password,
      role: f.role,
      status: f.status,
    })
    createModalVisible.value = false
    uni.showToast({ title: '用户已创建', icon: 'success' })
    await loadUsers()
  } catch (err) {
    const msg = err instanceof Error ? err.message : '创建失败'
    if (msg.includes('邮箱') || msg.includes('email')) createErrors.value.email = msg
    else if (msg.includes('手机')) createErrors.value.phone = msg
    else if (msg.includes('昵称')) createErrors.value.nickname = msg
    else if (msg.includes('密码')) createErrors.value.password = msg
    else uni.showToast({ title: msg, icon: 'none' })
  } finally {
    createSaving.value = false
  }
}

async function checkAdminAccess(): Promise<boolean> {
  if (!userStore.isLogin) {
    uni.showToast({ title: '请先登录', icon: 'none' })
    uni.reLaunch({ url: '/pages/login/index' })
    return false
  }
  if (!userStore.userInfo) {
    try {
      await userStore.fetchProfile()
    } catch {
      return false
    }
  }
  if (!userStore.isAdmin) {
    uni.showToast({ title: '无权限访问管理后台', icon: 'none' })
    setTimeout(backToChat, 700)
    return false
  }
  return true
}

onMounted(async () => {
  if (await checkAdminAccess()) await loadUsers()
})
</script>

<style scoped lang="scss">
.toolbar { display: flex; gap: 10px; margin-bottom: 18px; }
.search-field { display: flex; flex: 1; align-items: center; gap: 9px; height: 44px; padding: 0 13px; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); color: var(--color-text-tertiary); }
.search-input { flex: 1; min-width: 0; color: var(--color-text); font-size: 13px; }
.search-placeholder { color: var(--color-text-tertiary); }
.secondary-button, .action-button, .modal-button, .primary-button { display: inline-flex; align-items: center; justify-content: center; gap: 6px; margin: 0; border-radius: var(--radius-md); line-height: 1; &::after { border: 0; } &[disabled] { opacity: 0.45; } }
.secondary-button { min-width: 76px; min-height: 40px; border: 1px solid var(--color-border); background: var(--color-surface); color: var(--color-text-secondary); font-size: 13px; }
.primary-button { min-height: 40px; padding: 0 14px; border: 1px solid var(--color-primary); background: var(--color-primary); color: #fff; font-size: 13px; font-weight: 500; }
/* #ifdef H5 */
.primary-button:hover:not([disabled]) { opacity: 0.88; }
/* #endif */
.create-field {
  display: block; width: 100%; box-sizing: border-box;
  height: 40px; margin-bottom: 14px; padding: 0 12px;
  border: 1px solid var(--color-border); border-radius: var(--radius-md);
  background: var(--color-surface); color: var(--color-text); font-size: 13px;
}
.create-switch-row { display: flex; align-items: center; justify-content: space-between; margin-top: 10px; padding: 6px 0; }
.modal-label-inline { color: var(--color-text); font-size: 13px; font-weight: 550; }

.user-table { overflow-x: auto; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
.user-row { display: grid; grid-template-columns: minmax(170px, 1.35fr) minmax(180px, 1.35fr) 144px 106px 72px 132px; gap: 14px; align-items: center; min-width: 952px; padding: 14px 18px; border-bottom: 1px solid var(--color-border); &:last-child { border-bottom: 0; } }
.table-header { padding-top: 12px; padding-bottom: 12px; background: var(--color-surface-muted); color: var(--color-text-tertiary); font-size: 11px; font-weight: 500; }
.user-identity { display: flex; min-width: 0; align-items: center; gap: 10px; }
.avatar { flex: none; width: 40px; height: 40px; border-radius: var(--radius-round); background: var(--color-primary-light); }
.avatar-placeholder { display: flex; align-items: center; justify-content: center; color: var(--color-primary); font-size: 14px; font-weight: 600; }
.user-copy { min-width: 0; }
.nickname-line { display: flex; min-width: 0; align-items: center; gap: 6px; }
.nickname { display: block; overflow: hidden; color: var(--color-text); font-size: 13px; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
.self-tag { flex: none; padding: 2px 5px; border-radius: var(--radius-sm); background: var(--color-primary-light); color: var(--color-primary); font-size: 9px; }
.user-id { display: block; overflow: hidden; margin-top: 3px; color: var(--color-text-tertiary); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.contact-info { min-width: 0; }
.contact-line { display: flex; min-width: 0; align-items: center; gap: 6px; color: var(--color-text-secondary); font-size: 11px; & + .contact-line { margin-top: 5px; } text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } .app-icon { flex: none; color: var(--color-text-tertiary); } &.muted { color: var(--color-text-tertiary); } }
.role-picker { width: 100%; min-width: 0; }
.role-select { box-sizing: border-box; display: flex; width: 100%; min-height: 40px; align-items: center; overflow: hidden; border: 1px solid var(--color-border); border-radius: var(--radius-md); background: var(--color-surface); box-shadow: var(--shadow-xs); color: var(--color-text-secondary); font-size: 11px; transition: border-color var(--duration-fast) var(--ease-standard), background-color var(--duration-fast) var(--ease-standard), box-shadow var(--duration-fast) var(--ease-standard); &.is-admin { border-color: var(--color-primary-border); background: var(--color-primary-light); color: var(--color-primary); } &.disabled { border-color: var(--color-border); background: var(--color-surface-muted); box-shadow: none; color: var(--color-text-tertiary); cursor: not-allowed; opacity: 0.62; } }
.role-select-icon { display: flex; flex: none; align-items: center; justify-content: center; margin-left: 9px; color: var(--color-text-tertiary); }
.is-admin .role-select-icon { color: var(--color-primary); }
.role-select-label { min-width: 0; flex: 1; padding-left: 7px; font-weight: 500; text-align: left; white-space: nowrap; }
.role-chevron { display: flex; width: 30px; flex: none; align-self: stretch; align-items: center; justify-content: center; margin-left: 6px; border-left: 1px solid var(--color-border); background: var(--color-surface-muted); color: var(--color-text-tertiary); }
.is-admin .role-chevron { border-left-color: var(--color-primary-border); background: rgba(255, 255, 255, 0.45); color: var(--color-primary); }
.date-text { color: var(--color-text-tertiary); font-size: 11px; }
.status-switch { transform: scale(0.78); transform-origin: left center; }
.row-actions { display: flex; align-items: center; gap: 6px; }
.action-button { min-width: 50px; min-height: 36px; padding: 0 10px; border: 1px solid var(--color-border); background: var(--color-surface); color: var(--color-text-secondary); font-size: 11px; }
.danger-button { border-color: rgba(217, 75, 96, 0.2); color: var(--color-danger); background: var(--color-danger-light); }
.mobile-user-list { display: none; }
.error-state { display: flex; flex-direction: column; align-items: center; gap: 12px; padding: 42px 20px; border: 1px solid rgba(217, 75, 96, 0.2); border-radius: var(--radius-lg); background: var(--color-danger-light); color: var(--color-danger); font-size: 13px; text-align: center; }
.modal-form { width: 100%; }
.target-account { display: flex; align-items: center; gap: 8px; margin-bottom: 20px; padding: 12px; border-radius: var(--radius-md); background: var(--color-surface-muted); color: var(--color-text-secondary); font-size: 12px; word-break: break-all; }
.modal-label { display: block; margin-bottom: 8px; color: var(--color-text); font-size: 13px; font-weight: 550; }
.password-field { display: flex; height: 46px; align-items: center; gap: 9px; padding: 0 12px; border: 1px solid var(--color-border-strong); border-radius: var(--radius-md); color: var(--color-text-tertiary); &.invalid { border-color: var(--color-danger); } }
.password-input { flex: 1; min-width: 0; height: 100%; color: var(--color-text); font-size: 14px; }
.password-toggle { display: flex; flex: none; width: 40px; height: 40px; align-items: center; justify-content: center; margin: 0 -8px 0 0; padding: 0; border: 0; background: transparent; color: var(--color-text-tertiary); &::after { border: 0; } }
.modal-error, .caps-tip { display: block; margin-top: 7px; color: var(--color-danger); font-size: 12px; }
.caps-tip { color: var(--color-warning); }
.password-hint { display: block; margin-top: 10px; color: var(--color-text-tertiary); font-size: 11px; line-height: 1.6; }
.modal-button { min-width: 92px; min-height: 40px; padding: 0 16px; font-size: 13px; }
.cancel-modal-button { border: 1px solid var(--color-border); background: var(--color-surface); color: var(--color-text-secondary); }
.confirm-modal-button { border: 1px solid var(--color-primary); background: var(--color-primary); color: #fff; }
.delete-confirm-button { border: 1px solid var(--color-danger); background: var(--color-danger); color: #fff; }
.delete-confirmation { display: flex; flex-direction: column; align-items: center; padding: 8px 0; text-align: center; }
.delete-icon { display: flex; width: 52px; height: 52px; align-items: center; justify-content: center; margin-bottom: 16px; border-radius: var(--radius-round); background: var(--color-danger-light); color: var(--color-danger); }
.delete-title { color: var(--color-text); font-size: 16px; font-weight: 600; }
.delete-description { margin-top: 10px; color: var(--color-text-tertiary); font-size: 12px; line-height: 1.7; }
.role-confirmation { display: flex; flex-direction: column; align-items: center; padding: 8px 0; text-align: center; }
.role-icon { display: flex; width: 52px; height: 52px; align-items: center; justify-content: center; margin-bottom: 16px; border-radius: var(--radius-round); background: var(--color-primary-light); color: var(--color-primary); }
.role-title { color: var(--color-text); font-size: 16px; font-weight: 600; }
.role-description { margin-top: 10px; color: var(--color-text-tertiary); font-size: 12px; line-height: 1.7; }
/* #ifdef H5 */
.secondary-button:hover:not([disabled]), .action-button:hover:not([disabled]), .cancel-modal-button:hover:not([disabled]) { border-color: var(--color-primary-border); color: var(--color-primary); background: var(--color-primary-light); }
.danger-button:hover:not([disabled]) { border-color: var(--color-danger); color: var(--color-danger); background: var(--color-danger-light); }
.confirm-modal-button:hover:not([disabled]) { background: var(--color-primary-hover); }
.role-picker:hover .role-select:not(.disabled) { border-color: var(--color-primary-border); background: var(--color-primary-light); }
.role-picker:focus-within .role-select:not(.disabled) { border-color: var(--color-primary); box-shadow: 0 0 0 3px var(--color-primary-light); }
.delete-confirm-button:hover:not([disabled]) { opacity: 0.88; }
/* #endif */
@media screen and (max-width: 768px) {
  .toolbar { flex-wrap: wrap; }
  .search-field { flex-basis: calc(100% - 86px); }
  .user-table { display: none; }
  .mobile-user-list { display: flex; flex-direction: column; gap: 12px; }
  .user-card { padding: 16px; border: 1px solid var(--color-border); border-radius: var(--radius-lg); background: var(--color-surface); box-shadow: var(--shadow-xs); }
  .mobile-card-header, .mobile-card-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
  .mobile-contact { margin: 14px 0; padding: 12px; border-radius: var(--radius-md); background: var(--color-surface-muted); }
  .mobile-card-footer .role-picker { width: 144px; flex: none; }
  .mobile-card-footer .action-button { min-height: 40px; }
  .self-note { display: block; margin-top: 12px; color: var(--color-text-tertiary); font-size: 10px; line-height: 1.5; }
}
@media screen and (max-width: 390px) {
  .mobile-card-header { align-items: flex-start; }
  .mobile-card-footer { align-items: flex-start; flex-direction: column; }
  .mobile-card-footer .role-picker { width: 100%; }
  .mobile-card-footer .row-actions { width: 100%; }
  .mobile-card-footer .action-button { flex: 1; }
  .modal-button { min-width: 0; flex: 1; }
}
</style>