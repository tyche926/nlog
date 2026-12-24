import { Spin } from 'antd'

/** 路由懒加载全屏 Loading */
export default function PageLoading() {
  return (
    <div className="nl-center-page" style={{ minHeight: '100vh' }} role="status" aria-live="polite">
      <Spin size="large" />
      <div style={{ marginTop: 14, fontSize: 13, color: 'var(--nl-ink-500)' }}>加载中…</div>
    </div>
  )
}
