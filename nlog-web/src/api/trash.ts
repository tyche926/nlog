import { apiDelete, apiGet, apiPost } from './client'
import type { TrashListData, TrashRestoreItem, TrashType } from '@/types/api'

export interface TrashQuery {
  type?: TrashType
  keyword?: string
  page?: number
  page_size?: number
}

export const getTrashList = (query: TrashQuery) => apiGet<TrashListData>('/trash', query)

export const restoreTrashItems = (items: TrashRestoreItem[]) =>
  apiPost<{ restored_count?: number }>('/trash/restore', { items })

export const deleteTrashItems = (items: TrashRestoreItem[]) =>
  apiDelete<{ deleted_count?: number }>('/trash/items', { items })

export const emptyTrash = () => apiDelete<null>('/trash/empty')
