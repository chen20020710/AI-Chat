const PAGE_TITLES: Record<string, string> = {
  'pages/chat/index': 'AI Chat',
  'pages/login/index': '登录 - AI Chat',
  'pages/admin/index': '运行概览 - AI Chat',
  'pages/admin/models/index': '模型管理 - AI Chat',
  'pages/admin/agents/index': '智能体管理 - AI Chat',
  'pages/admin/tools/index': '工具管理 - AI Chat',
  'pages/admin/users/index': '用户管理 - AI Chat',
}

/** 仅在 H5 同步标签页标题，不改变各端原生导航栏。 */
export function syncDocumentTitle(): void {
  // #ifdef H5
  if (typeof document === 'undefined') return
  const pages = getCurrentPages()
  const current = pages[pages.length - 1] as { route?: string } | undefined
  document.title = (current?.route && PAGE_TITLES[current.route]) || 'AI Chat'
  // #endif
}