import { apiPost } from './client'
import type { LoginResult, User } from '@/types/api'

export interface LoginPayload {
  email: string
  password: string
  remember_me?: boolean
}

export interface RegisterPayload {
  nickname: string
  email: string
  password: string
}

export const login = (payload: LoginPayload) => apiPost<LoginResult>('/auth/login', payload)

export const register = (payload: RegisterPayload) => apiPost<User>('/auth/register', payload)

export const logout = () => apiPost<null>('/auth/logout')
