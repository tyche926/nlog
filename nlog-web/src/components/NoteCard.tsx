import { Checkbox, Dropdown, type MenuProps } from 'antd'
import {
  ClockCircleOutlined,
  DeleteOutlined,
  EditOutlined,
  EyeOutlined,
  ExportOutlined,
  FolderOutlined,
  MoreOutlined,
  DragOutlined,
} from '@ant-design/icons'
import dayjs from 'dayjs'
import KnowledgeBadge from './KnowledgeBadge'
import type { NoteListItem } from '@/types/api'

interface Props {
  note: NoteListItem
  checked: boolean
  onCheckChange: (checked: boolean) => void
  onClick: () => void
  onEdit: () => void
  onMove: () => void
  onExport: (format: 'md' | 'html' | 'pdf') => void
  onDelete: () => void
}

/** 笔记列表卡片 */
export default function NoteCard({ note, checked, onCheckChange, onClick, onEdit, onMove, onExport, onDelete }: Props) {
  const menuItems: MenuProps['items'] = [
    { key: 'detail', icon: <EyeOutlined />, label: '查看详情' },
    { key: 'edit', icon: <EditOutlined />, label: '编辑' },
    { key: 'move', icon: <DragOutlined />, label: '移动到...' },
    {
      key: 'export',
      icon: <ExportOutlined />,
      label: '导出',
      children: [
        { key: 'export_md', label: 'Markdown (.md)' },
        { key: 'export_html', label: 'HTML (.html)' },
        { key: 'export_pdf', label: 'PDF (.pdf)' },
      ],
    },
    { type: 'divider' },
    { key: 'delete', icon: <DeleteOutlined />, label: '移入回收站', danger: true },
  ]

  const handleMenu: MenuProps['onClick'] = ({ key, domEvent }) => {
    domEvent.stopPropagation()
    if (key === 'detail') onClick()
    if (key === 'edit') onEdit()
    if (key === 'move') onMove()
    if (key === 'export_md') onExport('md')
    if (key === 'export_html') onExport('html')
    if (key === 'export_pdf') onExport('pdf')
    if (key === 'delete') onDelete()
  }

  return (
    <article
      className={`nl-note${checked ? ' is-checked' : ''}`}
      role="button"
      tabIndex={0}
      aria-label={`打开笔记：${note.title || '无标题'}`}
      onClick={onClick}
      onKeyDown={(e) => {
        if (e.target !== e.currentTarget) return
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          onClick()
        }
      }}
    >
      <div className="nl-note-check" onClick={(e) => e.stopPropagation()}>
        <Checkbox
          checked={checked}
          aria-label={`选择笔记：${note.title || '无标题'}`}
          onChange={(e) => onCheckChange(e.target.checked)}
        />
      </div>

      <div className="nl-note-body">
        <div className="nl-note-head">
          <span className="nl-note-title">{note.title || '无标题'}</span>
          <KnowledgeBadge isKnowledge={note.is_knowledge} status={note.index_status} />
        </div>
        <div className="nl-note-summary">{note.summary || '（暂无内容摘要）'}</div>
        <div className="nl-note-meta">
          {note.notebook_name && (
            <span className="nl-meta-item">
              <FolderOutlined />
              {note.notebook_name}
            </span>
          )}
          <span className="nl-meta-item">
            <ClockCircleOutlined />
            更新于 {dayjs(note.updated_at).format('YYYY-MM-DD HH:mm')}
          </span>
        </div>
      </div>

      <div className="nl-note-actions" onClick={(e) => e.stopPropagation()}>
        <Dropdown menu={{ items: menuItems, onClick: handleMenu }} trigger={['click']}>
          <button type="button" className="nl-icon-btn" aria-label="更多操作">
            <MoreOutlined />
          </button>
        </Dropdown>
      </div>
    </article>
  )
}
