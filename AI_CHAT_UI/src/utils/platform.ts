export type Platform = 'h5' | 'mp-weixin' | 'app' | 'other'

let currentPlatform: Platform = 'other'
// #ifdef H5
currentPlatform = 'h5'
// #endif
// #ifdef MP-WEIXIN
currentPlatform = 'mp-weixin'
// #endif
// #ifdef APP-PLUS
currentPlatform = 'app'
// #endif

export const PLATFORM = currentPlatform
export const isH5 = PLATFORM === ('h5' as Platform)
export const isMpWeixin = PLATFORM === ('mp-weixin' as Platform)

export function showToast(title: string, icon: 'none' | 'success' | 'error' = 'none') {
  uni.showToast({ title, icon, duration: 2200 })
}

export async function copyText(text: string, successText = '已复制') {
  try {
    await uni.setClipboardData({ data: text })
    showToast(successText, 'success')
    return true
  } catch {
    showToast('复制失败，请重试')
    return false
  }
}
