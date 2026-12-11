import { apiDelete, apiGet, apiPost, apiPut } from './client'
import type { NotebookNode } from '@/types/api'

export const getNotebookTree = () => apiGet<NotebookNode[]>('/notebooks')

export const createNotebook = (payload: { name: string; parent_id?: number | null }) =>
  apiPost<NotebookNode>('/notebooks', payload)

export const renameNotebook = (id: number, name: string) => apiPut<null>(`/notebooks/${id}`, { name })

export const sortNotebook = (id: number, payload: { sort_order: number; parent_id: number | null }) =>
  apiPut<null>(`/notebooks/${id}/sort`, payload)

/** 删除目录，目录下笔记自动移入"未分类"，返回移动的笔记数 */
export const trashNotebook = (id: number) => apiDelete<{ moved_notes_count: number }>(`/notebooks/${id}`)
