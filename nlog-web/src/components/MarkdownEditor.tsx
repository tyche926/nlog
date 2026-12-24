import { useRef } from 'react'
import { Tooltip } from 'antd'
import {
  BoldOutlined,
  ItalicOutlined,
  StrikethroughOutlined,
  LinkOutlined,
  CodeOutlined,
  UnorderedListOutlined,
  OrderedListOutlined,
  AlignLeftOutlined,
} from '@ant-design/icons'

interface Props {
  value: string
  onChange: (value: string) => void
  placeholder?: string
}

interface ToolAction {
  icon: React.ReactNode
  title: string
  before: string
  after?: string
  block?: boolean
  /** 在该工具前插入分隔线，用于视觉分组 */
  groupStart?: boolean
}

const TOOLS: ToolAction[] = [
  { icon: <BoldOutlined />, title: '加粗', before: '**', after: '**' },
  { icon: <ItalicOutlined />, title: '斜体', before: '*', after: '*' },
  { icon: <StrikethroughOutlined />, title: '删除线', before: '~~', after: '~~' },
  { icon: <CodeOutlined />, title: '行内代码', before: '`', after: '`', groupStart: true },
  { icon: <LinkOutlined />, title: '链接', before: '[', after: '](https://)' },
  { icon: <AlignLeftOutlined />, title: '引用', before: '> ', block: true, groupStart: true },
  { icon: <UnorderedListOutlined />, title: '无序列表', before: '- ', block: true },
  { icon: <OrderedListOutlined />, title: '有序列表', before: '1. ', block: true },
]

/** 轻量 Markdown 编辑器（v0.1 用 textarea + 工具栏，后续可替换为专业编辑器） */
export default function MarkdownEditor({ value, onChange, placeholder }: Props) {
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  const applyTool = (tool: ToolAction) => {
    const el = textareaRef.current
    if (!el) return
    const { selectionStart: start, selectionEnd: end } = el
    const selected = value.slice(start, end)
    let insert = tool.before + selected + (tool.after ?? '')
    if (tool.block && selected && !selected.endsWith('\n')) insert += '\n'
    const next = value.slice(0, start) + insert + value.slice(end)
    onChange(next)
    requestAnimationFrame(() => {
      el.focus()
      el.selectionStart = start + tool.before.length
      el.selectionEnd = start + tool.before.length + selected.length
    })
  }

  const handleTab = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key !== 'Tab') return
    e.preventDefault()
    const el = e.currentTarget
    const { selectionStart: start, selectionEnd: end } = el
    onChange(value.slice(0, start) + '  ' + value.slice(end))
    requestAnimationFrame(() => {
      el.selectionStart = el.selectionEnd = start + 2
    })
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      <div className="nl-md-tools" role="toolbar" aria-label="Markdown 格式工具">
        {TOOLS.map((tool) => (
          <span key={tool.title} style={{ display: 'inline-flex', alignItems: 'center' }}>
            {tool.groupStart && <span className="nl-md-sep" aria-hidden="true" />}
            <Tooltip title={tool.title} key={tool.title}>
              <button
                type="button"
                className="nl-md-tool"
                aria-label={tool.title}
                onClick={() => applyTool(tool)}
              >
                {tool.icon}
              </button>
            </Tooltip>
          </span>
        ))}
      </div>
      <textarea
        ref={textareaRef}
        className="md-editor-textarea"
        style={{ flex: 1, minHeight: 0 }}
        value={value}
        placeholder={placeholder || '使用 Markdown 记录...'}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={handleTab}
        spellCheck={false}
      />
    </div>
  )
}
