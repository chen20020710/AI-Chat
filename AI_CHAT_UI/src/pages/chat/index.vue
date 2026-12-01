<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import ChatSidebar from '@/components/chat/ChatSidebar.vue'
import ChatMain from '@/components/chat/ChatMain.vue'
import ProfileModal from '@/components/user/ProfileModal.vue'
import type { ProfilePayload } from '@/api/user'
import { getModels, updateAgent } from '@/api/admin'
import { useAgentStore } from '@/store/agent'
import { useChatStore } from '@/store/chat'
import { useSessionStore } from '@/store/session'
import { useUserStore } from '@/store/user'
import type { Message, ModelConfig, OutputMode } from '@/types'

const agentStore = useAgentStore()
const chatStore = useChatStore()
const sessionStore = useSessionStore()
const userStore = useUserStore()

const systemInfo = uni.getSystemInfoSync()
const isMobile = ref(systemInfo.windowWidth < 768)
const sidebarVisible = ref(false)
const initialized = ref(false)
const profileVisible = ref(false)
const profileLoading = ref(false)
const profileSaving = ref(false)
const deletingSessionId = ref('')
const models = ref<ModelConfig[]>([])

const currentAgent = computed(() => agentStore.currentAgent)
const messages = computed(() =>
  sessionStore.currentId ? chatStore.messagesBySession[sessionStore.currentId] || [] : [],
)
const messageLoading = computed(() =>
  Boolean(sessionStore.currentId) && chatStore.loadingSessionId === sessionStore.currentId,
)

async function loadSessionMessages(sessionId: string) {
  if (sessionId) await chatStore.fetchMessages(sessionId)
}

async function initialize() {
  if (initialized.value) return
  initialized.value = true
  try {
    const [agents, sessions, modelList] = await Promise.all([
      agentStore.fetchAgents(),
      sessionStore.fetchSessions(),
      getModels(),
    ])
    models.value = modelList
    agentStore.syncLastSessions(sessions)
    if (agentStore.currentAgentId) {
      const sessionId = agentStore.switchAgent(agentStore.currentAgentId)
      await loadSessionMessages(sessionId)
    }
    // 用最新 modelName 反填 agent 列表
    const nameMap = new Map(modelList.map((m) => [m.id, m.name]))
    agentStore.list.forEach((a) => { a.modelName = nameMap.get(a.modelId) })
  } catch {
    // 请求层已统一展示失败原因。
  }
}

function closeSidebarOnMobile() {
  if (isMobile.value) sidebarVisible.value = false
}

function handleNewChat() {
  sessionStore.selectSession('')
  if (agentStore.currentAgentId) agentStore.rememberSession(agentStore.currentAgentId, '')
  closeSidebarOnMobile()
}

async function handleSelectSession(id: string) {
  const session = sessionStore.list.find((item) => item.id === id)
  if (!session) return
  sessionStore.selectSession(id)
  agentStore.currentAgentId = session.agentId
  agentStore.rememberSession(session.agentId, id)
  closeSidebarOnMobile()
  await loadSessionMessages(id)
}

async function handleSwitchAgent(id: string) {
  const sessionId = agentStore.switchAgent(id)
  await loadSessionMessages(sessionId)
}

async function handleRename(id: string, title: string) {
  try {
    await sessionStore.renameSession(id, title)
  } catch {
    // The store has already displayed the API error.
  }
}

async function handleRemove(id: string) {
  if (deletingSessionId.value) return
  const session = sessionStore.list.find((item) => item.id === id)
  deletingSessionId.value = id
  try {
    if (chatStore.streaming && chatStore.activeSessionId === id) chatStore.stop()
    await sessionStore.removeSession(id)
    chatStore.clearSession(id)
    if (session && agentStore.lastSessionByAgent[session.agentId] === id) {
      agentStore.rememberSession(session.agentId, '')
    }
    await sessionStore.fetchSessions()
  } catch {
    // 删除失败时保留会话、当前选择与消息缓存，请求层已展示失败原因。
  } finally {
    deletingSessionId.value = ''
  }
}

async function handleSend(content: string, outputMode: OutputMode) {
  if (!agentStore.currentAgentId) return
  await chatStore.sendMessage(content, agentStore.currentAgentId, outputMode)
}

function handleRegenerate(message: Message, outputMode: OutputMode) {
  if (sessionStore.currentId) chatStore.regenerate(sessionStore.currentId, message.id, outputMode)
}

async function handleChangeModel(modelId: string) {
  const agent = currentAgent.value
  if (!agent || agent.type !== 'builtin') return
  try {
    await updateAgent(agent.id, { modelId })
    agent.modelId = modelId
    const newModel = models.value.find((m) => m.id === modelId)
    agent.modelName = newModel?.name
    uni.showToast({ title: '模型已更新', icon: 'success' })
  } catch {
    // 请求层已统一展示失败原因。
  }
}

function handleWindowResize(result: { size: { windowWidth: number; windowHeight: number } }) {
  isMobile.value = result.size.windowWidth < 768
  if (!isMobile.value) sidebarVisible.value = false
}

async function openProfile() {
  closeSidebarOnMobile()
  profileVisible.value = true
  profileLoading.value = true
  try {
    await userStore.fetchProfile()
  } catch {
    // 请求层已提示失败，保留本地资料供查看。
  } finally {
    profileLoading.value = false
  }
}

async function handleProfileSave(payload: ProfilePayload) {
  if (profileSaving.value) return
  profileSaving.value = true
  try {
    await userStore.updateProfile(payload)
    uni.showToast({ title: '资料已保存', icon: 'success' })
    profileVisible.value = false
  } catch {
    // 保存失败时保留弹窗与已编辑内容。
  } finally {
    profileSaving.value = false
  }
}

function handleProfileLogout() {
  profileVisible.value = false
  userStore.logout()
  uni.showToast({ title: '已退出登录', icon: 'none' })
}

function openMCPLab() {
  closeSidebarOnMobile()
  uni.navigateTo({ url: '/pages/mcp-lab/index' })
}

onLoad(() => {
  void initialize()
})

onMounted(() => {
  // #ifdef H5
  uni.onWindowResize(handleWindowResize)
  // #endif
})

onUnmounted(() => {
  // #ifdef H5
  uni.offWindowResize(handleWindowResize)
  // #endif
})
</script>

<template>
  <view class="chat-page">
    <ChatSidebar
      class="sidebar"
      :groups="sessionStore.groupedList"
      :current-id="sessionStore.currentId"
      :loading="sessionStore.loading"
      :keyword="sessionStore.keyword"
      :visible="sidebarVisible"
      :deleting-id="deletingSessionId"
      @close="sidebarVisible = false"
      @new-chat="handleNewChat"
      @search="sessionStore.setKeyword"
      @select="handleSelectSession"
      @rename="handleRename"
      @remove="handleRemove"
      @open-profile="openProfile"
      @open-mcp-lab="openMCPLab"
    />
    <view
      class="sidebar-overlay"
      :class="{ visible: isMobile && sidebarVisible }"
      aria-hidden="true"
      @click="sidebarVisible = false"
    />
    <ChatMain
      :session-id="sessionStore.currentId"
      :agents="agentStore.list"
      :current-agent="currentAgent"
      :messages="messages"
      :loading="messageLoading"
      :streaming="chatStore.streaming"
      :models="models"
      @toggle-sidebar="sidebarVisible = true"
      @switch-agent="handleSwitchAgent"
      @send="handleSend"
      @stop="chatStore.stop"
      @regenerate="handleRegenerate"
      @change-model="handleChangeModel"
    />
    <ProfileModal
      v-model:visible="profileVisible"
      :user="userStore.userInfo"
      :loading="profileLoading"
      :saving="profileSaving"
      @save="handleProfileSave"
      @logout="handleProfileLogout"
    />
  </view>
</template>

<style scoped lang="scss">
.chat-page {
  display: flex;
  box-sizing: border-box;
  width: 100%;
  height: 100vh;
  padding-top: var(--status-bar-height, 0px);
  overflow: hidden;
  background: var(--color-surface);
}

.sidebar { border-right: 1px solid var(--color-border); }
.sidebar-overlay { display: none; }

@media screen and (max-width: 767px) {
  .sidebar-overlay {
    position: fixed;
    z-index: 110;
    display: block;
    inset: 0;
    opacity: 0;
    pointer-events: none;
    background: rgba(24, 32, 51, 0.38);
    transition: opacity 200ms var(--ease-standard);
    &.visible { opacity: 1; pointer-events: auto; }
  }
}
</style>
