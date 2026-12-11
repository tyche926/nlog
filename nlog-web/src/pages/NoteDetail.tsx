import { useEffect, useState } from 'react'
import { Button, Dropdown, Space, Spin, Tag, Typography, type MenuProps } from 'antd'
import {
  ArrowLeftOutlined,
  DeleteOutlined,
  DownloadOutlined,
  EditOutlined,
  ExportOutlined,
} from '@ant-design/icons'
import { useNavigate, useParams } from 'react-router-dom'
import dayjs from 'dayjs'
import { message, modal } from '@/components/AntdGlobal'
import MarkdownPreview from '@/components/MarkdownPreview'
import KnowledgeBadge from '@/components/KnowledgeBadge'
import { exportNote, getNoteDetail, trashNote } from '@/api/note'
import { saveBlob } from '@/utils/download'
import type { NoteDetailData } from '@/types/api'

/** 笔记详情页：只读渲染 + 导出/编辑/删除 */
export default function NoteDetail() {
  const { id } = useParams()
  const noteId = Number(id)
  const navigate = useNavigate()
  const [note, setNote] = useState<NoteDetailData | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    setLoading(true)
    getNoteDetail(noteId)
      .then(setNote)
      .finally(() => setLoading(false))
  }, [noteId])

  const handleExport = async (format: 'md' | 'html' | 'pdf') => {
    const { blob, filename } = await exportNote(noteId, format)
    saveBlob(blob, filename || `${note?.title || 'note'}.${format}`)
    message.success('导出成功')
  }

  const handleDelete = () => {
    if (!note) return
    modal.confirm({
      title: '移入回收站',
      content: `确定要将笔记「${note.title || '无标题'}」移入回收站吗？30 天后将自动清理。`,
      okText: '移入回收站',
      cancelText: '取消',
      onOk: async () => {
        await trashNote(noteId)
        message.success('已移入回收站')
        navigate('/notes')
      },
    })
  }

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', paddingTop: 120 }}>
        <Spin size="large" />
      </div>
    )
  }

  if (!note) {
    return (
      <div className="page-container">
        <Typography.Text type="secondary">笔记不存在或已被删除</Typography.Text>
      </div>
    )
  }

  const exportMenu: MenuProps['items'] = [
    { key: 'md', icon: <DownloadOutlined />, label: 'Markdown (.md)' },
    { key: 'html', icon: <DownloadOutlined />, label: 'HTML (.html)' },
    { key: 'pdf', icon: <DownloadOutlined />, label: 'PDF (.pdf)' },
  ]

  return (
    <div style={{ height: 'calc(100vh - 64px)', display: 'flex', flexDirection: 'column' }}>
      {/* 顶部操作栏 */}
      <div
        className="flex-between"
        style={{ padding: '10px 20px', background: '#fff', borderBottom: '1px solid #f0f0f0' }}
      >
        <Space>
          <Button type="text" icon={<ArrowLeftOutlined />} onClick={() => navigate('/notes')} />
          <Typography.Title level={4} style={{ margin: 0 }}>
            {note.title || '无标题'}
          </Typography.Title>
          <KnowledgeBadge isKnowledge={note.is_knowledge} status={note.index_status} />
        </Space>
        <Space>
          <Dropdown menu={{ items: exportMenu, onClick: ({ key }) => handleExport(key as 'md' | 'html' | 'pdf') }}>
            <Button icon={<ExportOutlined />}>
              导出
            </Button>
          </Dropdown>
          <Button type="primary" icon={<EditOutlined />} onClick={() => navigate(`/notes/${noteId}/edit`)}>
            编辑
          </Button>
          <Button danger icon={<DeleteOutlined />} onClick={handleDelete}>
            删除
          </Button>
        </Space>
      </div>

      {/* 元信息 */}
      <div style={{ padding: '10px 24px', background: '#fff', borderBottom: '1px solid #f0f0f0' }}>
        <Space size={16} style={{ fontSize: 12, color: '#999' }}>
          {note.notebook_name && <Tag>{note.notebook_name}</Tag>}
          <span>创建于 {dayjs(note.created_at).format('YYYY-MM-DD HH:mm')}</span>
          <span>更新于 {dayjs(note.updated_at).format('YYYY-MM-DD HH:mm')}</span>
          <span>v{note.version}</span>
        </Space>
      </div>

      {/* 正文 */}
      <div style={{ flex: 1, overflow: 'auto', background: '#fff' }}>
        <div style={{ maxWidth: 860, margin: '0 auto', minHeight: '100%' }}>
          <MarkdownPreview content={note.content} />
        </div>
      </div>
    </div>
  )
}
