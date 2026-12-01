export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

const configuredBaseUrl = import.meta.env.VITE_API_BASE_URL as string | undefined

export const BASE_URL: string =
  configuredBaseUrl !== undefined
    ? configuredBaseUrl.replace(/\/$/, '')
    : import.meta.env.DEV
      ? 'http://localhost:8080'
      : ''

const API_PREFIX = '/api/v1'

export function getToken(): string {
  return (uni.getStorageSync('token') as string) || ''
}

export function setToken(token: string): void {
  uni.setStorageSync('token', token)
}

function showError(message: string): void {
  uni.showToast({
    title: message || '请求失败，请稍后重试',
    icon: 'none',
    duration: 2000,
  })
}

function getResponseMessage(data: unknown): string {
  if (typeof data !== 'object' || data === null || !('message' in data)) {
    return ''
  }
  const message = (data as { message?: unknown }).message
  return typeof message === 'string' ? message : ''
}

function handleUnauthorized(message: string): void {
  uni.removeStorageSync('token')
  uni.removeStorageSync('userInfo')
  showError(message || '登录已过期，请重新登录')
  uni.reLaunch({ url: '/pages/login/index' })
}

export function request<T = any>(options: {
  url: string
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  data?: any
  header?: Record<string, string>
}): Promise<T> {
  const path = options.url.startsWith('/') ? options.url : `/${options.url}`
  const hasApiPrefix =
    path === API_PREFIX || path.startsWith(`${API_PREFIX}/`) || path.startsWith(`${API_PREFIX}?`)
  const url = `${BASE_URL}${hasApiPrefix ? '' : API_PREFIX}${path}`
  const token = getToken()

  return new Promise<T>((resolve, reject) => {
    uni.request({
      url,
      method: (options.method || 'GET') as any,
      data: options.data,
      header: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...options.header,
      },
      success: (response) => {
        const body = response.data as ApiResponse<T> | null
        const code = typeof body?.code === 'number' ? body.code : undefined
        const message = getResponseMessage(response.data)

        if (response.statusCode === 401 || code === 401) {
          const error = new Error(message || '登录已过期，请重新登录')
          handleUnauthorized(error.message)
          reject(error)
          return
        }

        if (response.statusCode === 403 || code === 403) {
          const error = new Error(message || '无权限执行此操作')
          showError(error.message)
          reject(error)
          return
        }

        if (response.statusCode < 200 || response.statusCode >= 300) {
          const error = new Error(message || `请求失败（${response.statusCode}）`)
          showError(error.message)
          reject(error)
          return
        }

        if (!body || code === undefined) {
          const error = new Error('服务响应格式异常')
          showError(error.message)
          reject(error)
          return
        }

        if (code !== 0) {
          const error = new Error(message || '请求失败，请稍后重试')
          showError(error.message)
          reject(error)
          return
        }

        resolve(body.data)
      },
      fail: () => {
        const error = new Error('网络连接失败，请检查网络后重试')
        showError(error.message)
        reject(error)
      },
    })
  })
}

/**
 * 小程序/App 头像上传。若后端暂未提供 POST /api/v1/upload，
 * H5 个人中心使用 base64 作为开发期头像占位，不依赖此接口。
 */
export function uploadFile(filePath: string): Promise<string> {
  const token = getToken()

  return new Promise<string>((resolve, reject) => {
    uni.uploadFile({
      url: `${BASE_URL}${API_PREFIX}/upload`,
      filePath,
      name: 'file',
      header: token ? { Authorization: `Bearer ${token}` } : {},
      success: (response) => {
        let body: ApiResponse<{ url: string } | string>
        try {
          body = JSON.parse(response.data) as ApiResponse<{ url: string } | string>
        } catch {
          const error = new Error('上传响应格式异常')
          showError(error.message)
          reject(error)
          return
        }

        if (response.statusCode === 401 || body.code === 401) {
          const error = new Error(body.message || '登录已过期，请重新登录')
          handleUnauthorized(error.message)
          reject(error)
          return
        }

        if (response.statusCode === 403 || body.code === 403) {
          const error = new Error(body.message || '无权限执行此操作')
          showError(error.message)
          reject(error)
          return
        }

        if (
          response.statusCode < 200 ||
          response.statusCode >= 300 ||
          body.code !== 0
        ) {
          const error = new Error(body.message || '头像上传失败，请稍后重试')
          showError(error.message)
          reject(error)
          return
        }

        const url = typeof body.data === 'string' ? body.data : body.data?.url
        if (!url) {
          const error = new Error('上传响应中缺少头像地址')
          showError(error.message)
          reject(error)
          return
        }
        resolve(url)
      },
      fail: () => {
        const error = new Error('网络连接失败，头像上传未完成')
        showError(error.message)
        reject(error)
      },
    })
  })
}
