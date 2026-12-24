import { useEffect, useRef, useState } from 'react'
import { Input } from 'antd'
import { SearchOutlined } from '@ant-design/icons'

interface Props {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  style?: React.CSSProperties
}

/** 带防抖（400ms）的搜索输入框 */
export default function SearchInput({ value, onChange, placeholder, style }: Props) {
  const [inner, setInner] = useState(value)
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)

  useEffect(() => () => {
    if (timer.current) clearTimeout(timer.current)
  }, [])

  const handleChange = (v: string) => {
    setInner(v)
    if (timer.current) clearTimeout(timer.current)
    timer.current = setTimeout(() => onChange(v), 400)
  }

  return (
    <Input
      allowClear
      prefix={<SearchOutlined style={{ color: 'var(--nl-ink-400)' }} />}
      placeholder={placeholder || '搜索笔记标题...'}
      style={{ width: 240, ...style }}
      value={inner}
      onChange={(e) => handleChange(e.target.value)}
    />
  )
}
