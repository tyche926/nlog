import { create } from 'zustand'
import type { User } from '@/types/api'

interface AuthState {
  accessToken: string | null
  refreshToken: string | null
  userInfo: User | null
  setAuth: (access: string, refresh: string, user: User) => void
  clearAuth: () => void
  isAuthenticated: () => boolean
}

export const useAuthStore = create<AuthState>((set, get) => ({
  accessToken: localStorage.getItem('access_token'),
  refreshToken: localStorage.getItem('refresh_token'),
  userInfo: JSON.parse(localStorage.getItem('user_info') || 'null'),
  setAuth: (access, refresh, user) => {
    localStorage.setItem('access_token', access)
    localStorage.setItem('refresh_token', refresh)
    localStorage.setItem('user_info', JSON.stringify(user))
    set({ accessToken: access, refreshToken: refresh, userInfo: user })
  },
  clearAuth: () => {
    localStorage.removeItem('access_token')
    localStorage.removeItem('refresh_token')
    localStorage.removeItem('user_info')
    set({ accessToken: null, refreshToken: null, userInfo: null })
  },
  isAuthenticated: () => !!get().accessToken,
}))
