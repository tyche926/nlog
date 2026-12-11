/** 后端统一响应结构 */
export interface ApiResp<T = unknown> {
  code: number
  msg: string
  data: T
  request_id: string
}

export interface User {
  id: number
  nickname: string
  email: string
}

export interface TokenPair {
  access_token: string
  refresh_token: string
  expires_in: number
}

export interface LoginResult {
  user: User
  token: TokenPair
}

/* ---------- 目录 ---------- */
export interface NotebookNode {
  id: number
  name: string
  parent_id: number | null
  sort_order: number
  note_count: number
  children: NotebookNode[]
}

/* ---------- 笔记 ---------- */
export type IndexStatus = 'idle' | 'indexing' | 'done' | 'failed'

export interface NoteListItem {
  id: number
  title: string
  summary: string
  notebook_id: number | null
  notebook_name: string
  is_knowledge: boolean
  index_status: IndexStatus
  chunk_count: number
  created_at: string
  updated_at: string
}

export interface Pagination {
  page: number
  page_size: number
  total: number
  total_pages: number
}

export interface NoteListData {
  list: NoteListItem[]
  pagination: Pagination
}

export interface NoteDetailData extends NoteListItem {
  content: string
  content_html: string
  version: number
}

/* ---------- 回收站 ---------- */
export type TrashType = 'note' | 'notebook'

export interface TrashItem {
  type: TrashType
  id: number
  title: string
  notebook_name?: string
  deleted_at: string
  remaining_days: number
}

export interface TrashListData {
  list: TrashItem[]
  pagination: Pagination
}

export interface TrashRestoreItem {
  type: TrashType
  id: number
}

/* ---------- 导出任务 ---------- */
export interface ExportTask {
  task_no: string
  status: 'pending' | 'processing' | 'completed' | 'failed'
  total_count: number
  completed_count: number
  file_name?: string
}

export interface ExportTaskInput {
  scope: 'selected' | 'notebook' | 'all'
  format: 'md' | 'html' | 'json'
  note_ids?: number[]
  notebook_id?: number
  include_children?: boolean
}

export interface ImportResult {
  total: number
  success_count: number
  failed_count: number
  failed_items: Array<{ title: string; reason: string }>
}
