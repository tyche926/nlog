import { Button, Result } from 'antd'
import { RobotOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'

/** 知识库占位页：后端 v0.1 未实现（501），前端预留入口 */
export default function KnowledgePlaceholder({ feature }: { feature: string }) {
  const navigate = useNavigate()
  return (
    <div className="nl-page">
      <div className="nl-panel" style={{ padding: '24px 16px' }}>
        <Result
          icon={<RobotOutlined style={{ color: 'var(--nl-teal-600)', fontSize: 56 }} />}
          title={`${feature} · 即将上线`}
          subTitle="AI 知识库（语义检索 / RAG 问答）将在后续版本开放，敬请期待"
          extra={
            <Button type="primary" onClick={() => navigate('/notes')}>
              返回我的笔记
            </Button>
          }
        />
      </div>
    </div>
  )
}
