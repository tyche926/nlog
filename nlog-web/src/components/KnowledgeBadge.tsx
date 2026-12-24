import type { IndexStatus } from '@/types/api'

const STATUS_MAP: Record<IndexStatus, { cls: string; text: string }> = {
  idle: { cls: 'is-idle', text: '待索引' },
  indexing: { cls: 'is-indexing', text: '索引中' },
  done: { cls: 'is-done', text: '已索引' },
  failed: { cls: 'is-failed', text: '索引失败' },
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
  const { cls, text } = STATUS_MAP[status] ?? STATUS_MAP.idle
  return (
    <span className={`nl-badge ${cls}`}>
      <span className="nl-badge-dot" />
      {text}
    </span>
  )
}
