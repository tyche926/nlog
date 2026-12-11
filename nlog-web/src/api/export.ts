import { pickFilename } from '@/utils/download'
import client, { apiDelete, apiDownload, apiGet } from './client'
import type { ApiResp, ExportTask, ExportTaskInput } from '@/types/api'

/**
 * 创建导出任务：
 * - ≤50 篇：后端同步打包，返回文件流
 * - >50 篇：返回 202 + 任务对象（JSON），前端轮询进度
 */
export async function createExportTask(
  input: ExportTaskInput,
): Promise<{ type: 'file'; blob: Blob; filename: string } | { type: 'task'; task: ExportTask }> {
  const resp = await client.post('/export/tasks', input, { responseType: 'blob' })
  const blob = resp.data as Blob
  if (blob.type.includes('application/json')) {
    const text = await blob.text()
    const body = JSON.parse(text) as ApiResp<ExportTask>
    if (body.code !== 0) {
      throw Object.assign(new Error(body.msg || '创建导出任务失败'), { code: body.code })
    }
    return { type: 'task', task: body.data }
  }
  const disposition = resp.headers['content-disposition']
  return { type: 'file', blob, filename: pickFilename(disposition) }
}

export const getExportTask = (taskNo: string) => apiGet<ExportTask>(`/export/tasks/${taskNo}`)

export const downloadExportTask = (taskNo: string) => apiDownload(`/export/tasks/${taskNo}/download`)

export const deleteExportTask = (taskNo: string) => apiDelete<null>(`/export/tasks/${taskNo}`)
