import { Button, Card, Checkbox, Dropdown, Space, type MenuProps } from 'antd'
import { DeleteOutlined, EditOutlined, ExportOutlined, MoreOutlined, DragOutlined } from '@ant-design/icons'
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
    { key: 'detail', icon: <ExportOutlined />, label: '查看详情' },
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
    <Card
      size="small"
      hoverable
      style={{ marginBottom: 12, borderColor: checked ? '#1677ff' : undefined }}
      styles={{ body: { padding: '12px 16px' } }}
      onClick={onClick}
    >
      <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10 }}>
        <Checkbox checked={checked} onClick={(e) => e.stopPropagation()} onChange={(e) => onCheckChange(e.target.checked)} />
        <div style={{ flex: 1, minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <span
              style={{ fontSize: 15, fontWeight: 600, cursor: 'pointer', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
            >
              {note.title || '无标题'}
            </span>
            <KnowledgeBadge isKnowledge={note.is_knowledge} status={note.index_status} />
          </div>
          <div
            style={{
              color: '#666',
              fontSize: 13,
              margin: '4px 0 8px',
              display: '-webkit-box',
              WebkitLineClamp: 2,
              WebkitBoxOrient: 'vertical',
              overflow: 'hidden',
              minHeight: 20,
            }}
          >
            {note.summary || '（暂无内容摘要）'}
          </div>
          <Space size={12} style={{ fontSize: 12, color: '#999' }}>
            {note.notebook_name && <span>{note.notebook_name}</span>}
            <span>更新于 {dayjs(note.updated_at).format('YYYY-MM-DD HH:mm')}</span>
          </Space>
        </div>
        <div onClick={(e) => e.stopPropagation()}>
          <Dropdown menu={{ items: menuItems, onClick: handleMenu }} trigger={['click']}>
            <Button type="text" icon={<MoreOutlined />} />
          </Dropdown>
        </div>
      </div>
    </Card>
  )
}
