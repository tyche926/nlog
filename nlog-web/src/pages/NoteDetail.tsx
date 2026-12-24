import { useEffect, useState } from 'react'
import { Button, Dropdown, Spin, Tooltip, type MenuProps } from 'antd'
import {
  ArrowLeftOutlined,
  CalendarOutlined,
  ClockCircleOutlined,
  DeleteOutlined,
  DownloadOutlined,
  EditOutlined,
  ExportOutlined,
  FolderOutlined,
  HistoryOutlined,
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
      <div className="nl-center-page" style={{ minHeight: 'calc(100vh - var(--nl-header-h))' }}>
        <Spin size="large" />
      </div>
    )
  }

  if (!note) {
    return (
      <div className="nl-center-page" style={{ minHeight: 'calc(100vh - var(--nl-header-h))' }}>
        <p className="nl-page-desc">笔记不存在或已被删除</p>
        <Button type="primary" style={{ marginTop: 16 }} onClick={() => navigate('/notes')}>
          返回我的笔记
        </Button>
      </div>
    )
  }

  const exportMenu: MenuProps['items'] = [
    { key: 'md', icon: <DownloadOutlined />, label: 'Markdown (.md)' },
    { key: 'html', icon: <DownloadOutlined />, label: 'HTML (.html)' },
    { key: 'pdf', icon: <DownloadOutlined />, label: 'PDF (.pdf)' },
  ]

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: 'calc(100vh - var(--nl-header-h))' }}>
      {/* 顶部操作栏 */}
      <div className="nl-subbar">
        <Tooltip title="返回列表">
          <button type="button" className="nl-icon-btn" aria-label="返回列表" onClick={() => navigate('/notes')}>
            <ArrowLeftOutlined />
          </button>
        </Tooltip>
        <h1 className="nl-subbar-title">{note.title || '无标题'}</h1>
        <KnowledgeBadge isKnowledge={note.is_knowledge} status={note.index_status} />

        <div className="nl-subbar-right">
          <Dropdown menu={{ items: exportMenu, onClick: ({ key }) => handleExport(key as 'md' | 'html' | 'pdf') }}>
            <Button icon={<ExportOutlined />}>导出</Button>
          </Dropdown>
          <Button type="primary" icon={<EditOutlined />} onClick={() => navigate(`/notes/${noteId}/edit`)}>
            编辑
          </Button>
          <Button danger icon={<DeleteOutlined />} onClick={handleDelete}>
            删除
          </Button>
        </div>
      </div>

      {/* 元信息 */}
      <div className="nl-meta-bar">
        {note.notebook_name && (
          <span className="nl-meta-tag">
            <FolderOutlined />
            {note.notebook_name}
          </span>
        )}
        <span className="nl-meta-item">
          <CalendarOutlined />
          创建于 {dayjs(note.created_at).format('YYYY-MM-DD HH:mm')}
        </span>
        <span className="nl-meta-item">
          <ClockCircleOutlined />
          更新于 {dayjs(note.updated_at).format('YYYY-MM-DD HH:mm')}
        </span>
        <span className="nl-meta-item">
          <HistoryOutlined />
          版本 v{note.version}
        </span>
      </div>

      {/* 正文 */}
      <div className="nl-doc-wrap">
        <div className="nl-doc">
          <div className="nl-doc-card">
            <MarkdownPreview content={note.content} />
          </div>
        </div>
      </div>
    </div>
  )
}
