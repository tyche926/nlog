import { useMemo } from 'react'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
// 仅引入常用语言子集，避免全量 highlight.js 撑大包体（全量约 1MB）
import hljs from 'highlight.js/lib/common'

const renderer = new marked.Renderer()
renderer.code = (code: string, infostring: string | undefined) => {
  const lang = (infostring || '').match(/\S*/)?.[0] || ''
  if (lang && hljs.getLanguage(lang)) {
    const highlighted = hljs.highlight(code, { language: lang, ignoreIllegals: true }).value
    return `<pre><code class="hljs language-${lang}">${highlighted}</code></pre>`
  }
  return `<pre><code class="hljs">${hljs.highlightAuto(code).value}</code></pre>`
}
marked.use({ renderer, gfm: true, breaks: true })

/** Markdown → 消毒后 HTML（DOMPurify 白名单过滤防 XSS） */
export function renderMarkdown(md: string): string {
  const html = marked.parse(md || '', { async: false }) as string
  return DOMPurify.sanitize(html)
}

/** Markdown 只读渲染预览 */
export default function MarkdownPreview({ content }: { content: string }) {
  const html = useMemo(() => renderMarkdown(content), [content])
  return <div className="md-preview" dangerouslySetInnerHTML={{ __html: html }} />
}
