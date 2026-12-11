import { apiDelete, apiDownload, apiGet, apiPost, apiPut } from './client'
import type { NoteDetailData, NoteListData } from '@/types/api'

export interface NoteListQuery {
  page?: number
  page_size?: number
  notebook_id?: number
  is_knowledge?: boolean
  keyword?: string
  sort_by?: 'updated_at' | 'created_at'
  sort_order?: 'asc' | 'desc'
}

export const getNoteList = (query: NoteListQuery) => apiGet<NoteListData>('/notes', query)

export const getNoteDetail = (id: number) => apiGet<NoteDetailData>(`/notes/${id}`)

export interface CreateNotePayload {
  title: string
  content: string
  notebook_id?: number | null
  is_knowledge?: boolean
}

export interface UpdateNotePayload extends CreateNotePayload {
  version: number
}

export const createNote = (payload: CreateNotePayload) => apiPost<NoteDetailData>('/notes', payload)

export const updateNote = (id: number, payload: UpdateNotePayload) =>
  apiPut<NoteDetailData>(`/notes/${id}`, payload)

export const moveNote = (id: number, notebookId: number | null) =>
  apiPut<null>(`/notes/${id}/move`, { notebook_id: notebookId })

export const trashNote = (id: number) => apiDelete<null>(`/notes/${id}`)

/** 导入 Markdown：files 与 titles 顺序一一对应 */
export const importNotes = (form: FormData) =>
  apiPost<{ total: number; success_count: number; failed_count: number; failed_items: Array<{ title: string; reason: string }> }>(
    '/notes/import',
    form,
  )

/** 单篇导出（同步文件流） */
export const exportNote = (id: number, format: 'md' | 'html' | 'pdf') =>
  apiDownload(`/notes/${id}/export`, { format })
