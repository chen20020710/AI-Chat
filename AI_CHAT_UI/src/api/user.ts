import type { User } from '../types'
import { request } from './request'

export interface ProfilePayload {
  nickname: string
  avatar: string
}

export function getUserProfile(): Promise<User> {
  return request<User>({ url: '/user/profile' })
}

export function updateUserProfile(payload: ProfilePayload): Promise<User> {
  return request<User>({
    url: '/user/profile',
    method: 'PUT',
    data: payload,
  })
}
