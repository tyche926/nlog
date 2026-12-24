import { useEffect, useState } from 'react'
import { Button, Input, Modal, Table, TreeSelect, Upload, Typography, type TreeSelectProps, type UploadFile } from 'antd'
import { InboxOutlined, DeleteOutlined } from '@ant-design/icons'
import { message } from '@/components/AntdGlobal'
import { importNotes } from '@/api/note'
import type { NotebookNode } from '@/types/api'

type TreeDataItem = NonNullable<TreeSelectProps['treeData']>[number]

interface Props {
  open: boolean
  tree: NotebookNode[]
  defaultNotebookId: number | null
  onDone: () => void
  onCancel: () => void
}

interface FileRow {
  uid: string
  file: File
  title: string
}

const MAX_FILES = 50
const MAX_SIZE = 2 * 1024 * 1024 // 2MB

function toTreeData(nodes: NotebookNode[]): TreeDataItem[] {
  return nodes.map((n) => ({
    value: n.id,
    title: n.name,
    children: n.children?.length ? toTreeData(n.children) : undefined,
  }))
}

/** Markdown 批量导入弹窗：选目录 → 选文件 → 预览改标题 → 提交 */
export default function ImportNotesModal({ open, tree, defaultNotebookId, onDone, onCancel }: Props) {
  const [notebookId, setNotebookId] = useState<number | null>(defaultNotebookId)
  const [rows, setRows] = useState<FileRow[]>([])
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (open) {
      setNotebookId(defaultNotebookId)
      setRows([])
    }
  }, [open, defaultNotebookId])

  const addFiles = (files: File[]) => {
    const mdFiles = files.filter((f) => /\.(md|markdown)$/i.test(f.name))
    const rejected = files.length - mdFiles.length
    if (rejected > 0) message.warning(`${rejected} 个非 Markdown 文件已被忽略`)

    setRows((prev) => {
      const merged = [...prev]
      for (const f of mdFiles) {
        if (f.size > MAX_SIZE) {
          message.warning(`「${f.name}」超过 2MB，已跳过`)
          continue
        }
        if (merged.length >= MAX_FILES) {
          message.warning(`单次最多导入 ${MAX_FILES} 个文件`)
          break
        }
        if (merged.some((r) => r.file.name === f.name && r.file.size === f.size)) continue
        merged.push({
          uid: `${f.name}-${f.size}-${merged.length}`,
          file: f,
          title: f.name.replace(/\.(md|markdown)$/i, ''),
        })
      }
      return merged
    })
  }

  const handleSubmit = async () => {
    if (rows.length === 0) {
      message.warning('请先选择要导入的 Markdown 文件')
      return
    }
    setSubmitting(true)
    try {
      const form = new FormData()
      if (notebookId) form.append('notebook_id', String(notebookId))
      rows.forEach((r) => form.append('files', r.file))
      form.append('titles', JSON.stringify(rows.map((r) => r.title)))
      const result = await importNotes(form)
      if (result.failed_count > 0) {
        message.warning(`导入完成：成功 ${result.success_count} 篇，失败 ${result.failed_count} 篇`)
      } else {
        message.success(`成功导入 ${result.success_count} 篇笔记`)
      }
      onDone()
      onCancel()
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      title="导入 Markdown 笔记"
      open={open}
      width={640}
      onOk={handleSubmit}
      onCancel={onCancel}
      confirmLoading={submitting}
      okText={`导入（${rows.length}）`}
      okButtonProps={{ disabled: rows.length === 0 }}
      destroyOnHidden
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div>
          <Typography.Text strong>目标目录</Typography.Text>
          <TreeSelect
            showSearch
            allowClear
            style={{ width: '100%', marginTop: 4 }}
            placeholder="未分类"
            value={notebookId ?? undefined}
            onChange={(v) => setNotebookId(v == null ? null : Number(v))}
            treeData={toTreeData(tree)}
            treeDefaultExpandAll
          />
        </div>

        <Upload.Dragger
          multiple
          accept=".md,.markdown"
          showUploadList={false}
          fileList={[] as UploadFile[]}
          beforeUpload={(_, fileList) => {
            addFiles(fileList)
            return false
          }}
        >
          <p className="ant-upload-drag-icon">
            <InboxOutlined />
          </p>
          <p className="ant-upload-text">点击或拖拽 .md 文件到此处</p>
          <p className="ant-upload-hint">支持多选，单次最多 {MAX_FILES} 个，单文件不超过 2MB</p>
        </Upload.Dragger>

        {rows.length > 0 && (
          <Table<FileRow>
            size="small"
            dataSource={rows}
            rowKey="uid"
            pagination={false}
            scroll={{ y: 240 }}
            columns={[
              {
                title: '文件名',
                dataIndex: 'file',
                width: 180,
                ellipsis: true,
                render: (_, r) => r.file.name,
              },
              {
                title: '笔记标题（可修改）',
                dataIndex: 'title',
                render: (_, r) => (
                  <Input
                    size="small"
                    value={r.title}
                    maxLength={100}
                    onChange={(e) =>
                      setRows((prev) => prev.map((row) => (row.uid === r.uid ? { ...row, title: e.target.value } : row)))
                    }
                  />
                ),
              },
              {
                title: '',
                width: 48,
                render: (_, r) => (
                  <Button
                    type="text"
                    size="small"
                    danger
                    icon={<DeleteOutlined />}
                    onClick={() => setRows((prev) => prev.filter((row) => row.uid !== r.uid))}
                  />
                ),
              },
            ]}
          />
        )}
      </div>
    </Modal>
  )
}
