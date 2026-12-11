import { Tag } from 'antd'
import type { IndexStatus } from '@/types/api'

const STATUS_MAP: Record<IndexStatus, { color: string; text: string }> = {
  idle: { color: 'default', text: '待索引' },
  indexing: { color: 'processing', text: '索引中' },
  done: { color: 'success', text: '已索引' },
  failed: { color: 'error', text: '索引失败' },
}

/** 知识库索引状态徽标；未启用知识库的笔记不显示 */
export default function KnowledgeBadge({
  isKnowledge,
  status,
}: {
  isKnowledge: boolean
  status: IndexStatus
}) {
  if (!isKnowledge) return null
  const { color, text } = STATUS_MAP[status] ?? STATUS_MAP.idle
  return <Tag color={color}>{text}</Tag>
}
