import { Button, Result } from 'antd'
import { Link } from 'react-router-dom'

/** 404 页面 */
export default function NotFound() {
  return (
    <div style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
      <Result
        status="404"
        title="404"
        subTitle="抱歉，你访问的页面不存在"
        extra={
          <Link to="/notes">
            <Button type="primary">返回我的笔记</Button>
          </Link>
        }
      />
    </div>
  )
}
