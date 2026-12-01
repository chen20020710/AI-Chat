import { defineStore } from 'pinia'
import { getToken, setToken } from '../api/request'
import {
  getUserProfile,
  updateUserProfile,
  type ProfilePayload,
} from '../api/user'
import type { User } from '../types'

function readStoredUser(): User | null {
  const user = uni.getStorageSync('userInfo') as User | ''
  return user || null
}

export const useUserStore = defineStore('user', {
  state: () => ({
    token: getToken() as string,
    userInfo: readStoredUser() as User | null,
  }),
  getters: {
    isLogin: (state): boolean => Boolean(state.token),
    isAdmin: (state): boolean => state.userInfo?.role === 'admin',
  },
  actions: {
    loginSuccess(token: string, user: User): void {
      this.token = token
      this.userInfo = user
      setToken(token)
      uni.setStorageSync('userInfo', user)
    },
    async fetchProfile(): Promise<User> {
      const user = await getUserProfile()
      this.userInfo = user
      uni.setStorageSync('userInfo', user)
      return user
    },
    async updateProfile(payload: ProfilePayload): Promise<User> {
      const user = await updateUserProfile(payload)
      this.userInfo = user
      uni.setStorageSync('userInfo', user)
      return user
    },
    logout(): void {
      this.token = ''
      this.userInfo = null
      uni.removeStorageSync('token')
      uni.removeStorageSync('userInfo')
      uni.reLaunch({ url: '/pages/login/index' })
    },
  },
})
