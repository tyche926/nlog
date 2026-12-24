import { useEffect, useState } from 'react'
import { Checkbox, Modal, Radio, Space, Typography } from 'antd'
import type { ExportTaskInput } from '@/types/api'

interface Props {
  open: boolean
  /** 当前勾选的笔记 ID（非空时展示"导出选中"选项） */
  selectedIds: number[]
  /** 当前选中目录（null=全部笔记） */
  notebookId: number | null
  notebookName?: string
  onOk: (payload: ExportTaskInput) => void
  onCancel: () => void
}

type Scope = 'selected' | 'notebook' | 'all'

/** 批量导出弹窗：范围选择（选中/目录/全部）+ 格式选择（md/html/json） */
export default function BatchExportModal({ open, selectedIds, notebookId, notebookName, onOk, onCancel }: Props) {
  const [scope, setScope] = useState<Scope>(selectedIds.length > 0 ? 'selected' : notebookId ? 'notebook' : 'all')
  const [format, setFormat] = useState<ExportTaskInput['format']>('md')
  const [includeChildren, setIncludeChildren] = useState(true)

  useEffect(() => {
    if (open) {
      setScope(selectedIds.length > 0 ? 'selected' : notebookId ? 'notebook' : 'all')
      setIncludeChildren(true)
    }
  }, [open, selectedIds.length, notebookId])

  const handleOk = () => {
    const payload: ExportTaskInput = { scope, format }
    if (scope === 'selected') payload.note_ids = selectedIds
    if (scope === 'notebook' && notebookId) {
      payload.notebook_id = notebookId
      payload.include_children = includeChildren
    }
    onOk(payload)
  }

  const scopeOptions = [
    ...(selectedIds.length > 0
      ? [{ label: `已选中的 ${selectedIds.length} 篇笔记`, value: 'selected' as Scope }]
      : []),
    ...(notebookId
      ? [{ label: `当前目录（${notebookName || '所选目录'}）`, value: 'notebook' as Scope }]
      : []),
    { label: '全部笔记', value: 'all' as Scope },
  ]

  return (
    <Modal title="批量导出" open={open} onOk={handleOk} onCancel={onCancel} okText="导出" destroyOnHidden>
      <Space direction="vertical" size={16} style={{ width: '100%' }}>
        <div>
          <Typography.Paragraph strong style={{ marginBottom: 8 }}>
            导出范围
          </Typography.Paragraph>
          <Radio.Group value={scope} onChange={(e) => setScope(e.target.value)} options={scopeOptions} />
          {scope === 'notebook' && (
            <Checkbox
              checked={includeChildren}
              onChange={(e) => setIncludeChildren(e.target.checked)}
              style={{ marginTop: 8, display: 'block' }}
            >
              包含子目录
            </Checkbox>
          )}
        </div>
        <div>
          <Typography.Paragraph strong style={{ marginBottom: 8 }}>
            导出格式
          </Typography.Paragraph>
          <Radio.Group
            value={format}
            onChange={(e) => setFormat(e.target.value)}
            options={[
              { label: 'Markdown (.md)', value: 'md' },
              { label: 'HTML (.html)', value: 'html' },
              { label: 'JSON (.json)', value: 'json' },
            ]}
          />
        </div>
        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
          笔记数 ≤ 50 篇将直接打包下载；超过 50 篇将创建后台任务，完成后可下载。
        </Typography.Text>
      </Space>
    </Modal>
  )
}
