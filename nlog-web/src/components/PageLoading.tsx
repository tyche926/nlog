import { Spin } from 'antd'

/** 路由懒加载全屏 Loading */
export default function PageLoading() {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100vh' }}>
      <Spin size="large" tip="加载中...">
        <div style={{ width: 120, height: 60 }} />
      </Spin>
    </div>
  )
}
