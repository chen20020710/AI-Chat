import type { User } from '../types'
import { request } from './request'

export type WechatPlatform = 'mp-weixin' | 'h5' | 'app'

export interface LoginResult {
  token: string
  refreshToken: string
  user: User
}

export function sendSmsCode(phone: string): Promise<{ expire: number }> {
  return request<{ expire: number }>({
    url: '/auth/sms/send',
    method: 'POST',
    data: { phone },
  })
}

export function smsLogin(phone: string, code: string): Promise<LoginResult> {
  return request<LoginResult>({
    url: '/auth/sms/login',
    method: 'POST',
    data: { phone, code },
  })
}


/** 邮箱不存在时由服务端自动创建账号，存在时校验密码。 */
export function emailLogin(email: string, password: string): Promise<LoginResult> {
  return request<LoginResult>({
    url: '/auth/email',
    method: 'POST',
    data: { email: email.trim().toLowerCase(), password },
  })
}
export function wechatLogin(
  code: string,
  platform: WechatPlatform,
): Promise<LoginResult> {
  return request<LoginResult>({
    url: '/auth/wechat',
    method: 'POST',
    data: { code, platform },
  })
}
