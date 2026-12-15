import { apiDelete, apiGet, apiPost } from './client'
import type { ApiTokenCreated, ApiTokenListData, CreateTokenPayload } from '@/types/api'

export const getTokens = () => apiGet<ApiTokenListData>('/tokens')

export const createToken = (payload: CreateTokenPayload) => apiPost<ApiTokenCreated>('/tokens', payload)

export const deleteToken = (id: number) => apiDelete<null>(`/tokens/${id}`)
