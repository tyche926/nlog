import { useEffect, useRef, useState } from 'react'
import { Button, Modal, Progress, Result, Typography } from 'antd'
import { downloadExportTask, getExportTask } from '@/api/export'
import { saveBlob } from '@/utils/download'
import type { ExportTask } from '@/types/api'

interface Props {
  /** 非 null 时打开弹窗并轮询任务进度 */
  task: ExportTask | null
  onClose: () => void
}

/** 导出任务进度弹窗：轮询进度，完成后自动下载 */
export default function ExportProgressModal({ task, onClose }: Props) {
  const [current, setCurrent] = useState<ExportTask | null>(null)
  const [downloading, setDownloading] = useState(false)
  const timer = useRef<ReturnType<typeof setInterval> | null>(null)

  const stopPolling = () => {
    if (timer.current) {
      clearInterval(timer.current)
      timer.current = null
    }
  }

  useEffect(() => {
    stopPolling()
    setCurrent(task)
    if (!task) return
    if (task.status === 'completed' || task.status === 'failed') return

    timer.current = setInterval(async () => {
      try {
        const latest = await getExportTask(task.task_no)
        setCurrent(latest)
        if (latest.status !== 'pending' && latest.status !== 'processing') stopPolling()
      } catch {
        stopPolling()
      }
    }, 2000)

    return stopPolling
  }, [task])

  const handleDownload = async () => {
    if (!current) return
    setDownloading(true)
    try {
      const { blob, filename } = await downloadExportTask(current.task_no)
      saveBlob(blob, filename || current.file_name || `export-${current.task_no}.zip`)
    } finally {
      setDownloading(false)
    }
  }

  const percent = current && current.total_count > 0
    ? Math.round((current.completed_count / current.total_count) * 100)
    : 0

  return (
    <Modal
      title="导出任务进度"
      open={!!task}
      onCancel={onClose}
      footer={
        current?.status === 'completed'
          ? [
              <Button key="download" type="primary" loading={downloading} onClick={handleDownload}>
                下载文件
              </Button>,
              <Button key="close" onClick={onClose}>
                关闭
              </Button>,
            ]
          : [<Button key="close" type="primary" onClick={onClose}>后台运行，关闭窗口</Button>]
      }
    >
      {!current ? null : current.status === 'failed' ? (
        <Result status="error" title="导出失败" subTitle="请稍后重试" />
      ) : current.status === 'completed' ? (
        <Result
          status="success"
          title="导出完成"
          subTitle={`共 ${current.total_count} 篇笔记，文件下载链接 24 小时内有效`}
        />
      ) : (
        <div style={{ padding: '24px 0' }}>
          <Typography.Paragraph>
            正在导出 {current.completed_count}/{current.total_count} 篇...
          </Typography.Paragraph>
          <Progress percent={percent} status="active" />
        </div>
      )}
    </Modal>
  )
}
