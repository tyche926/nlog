import { Layout, Menu, Dropdown, Avatar, Space } from 'antd'
import {
  DeleteOutlined,
  FileTextOutlined,
  KeyOutlined,
  LogoutOutlined,
  RobotOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/stores/authStore'
import { logout } from '@/api/auth'

const { Header, Content } = Layout

/** 全局布局：顶部导航 + 内容区 */
export default function AppLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const userInfo = useAuthStore((s) => s.userInfo)
  const clearAuth = useAuthStore((s) => s.clearAuth)

  const selectedKey = location.pathname.startsWith('/trash') ? '/trash' : '/notes'

  const handleLogout = async () => {
    try {
      await logout()
    } catch {
      // 后端登出失败也不阻断本地清理
    } finally {
      clearAuth()
      navigate('/login', { replace: true })
    }
  }

  const userItems = [
    { key: 'nickname', label: userInfo?.nickname || '用户', disabled: true },
    { type: 'divider' as const },
    { key: 'tokens', icon: <KeyOutlined />, label: 'API 令牌' },
    { key: 'logout', icon: <LogoutOutlined />, label: '退出登录' },
  ]

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header
        style={{
          display: 'flex',
          alignItems: 'center',
          background: '#fff',
          borderBottom: '1px solid #f0f0f0',
          padding: '0 24px',
          gap: 24,
        }}
      >
        <div
          style={{ fontSize: 18, fontWeight: 700, color: '#3b82f6', cursor: 'pointer', whiteSpace: 'nowrap' }}
          onClick={() => navigate('/notes')}
        >
          NLog 笔记
          <span style={{ fontSize: 12, fontWeight: 400, color: '#bbb', marginLeft: 6 }}>v{__APP_VERSION__}</span>
        </div>
        <Menu
          mode="horizontal"
          selectedKeys={[selectedKey]}
          style={{ flex: 1, borderBottom: 'none', minWidth: 320 }}
          onClick={({ key }) => navigate(key)}
          items={[
            { key: '/notes', icon: <FileTextOutlined />, label: '我的笔记' },
            {
              key: '/knowledge',
              icon: <RobotOutlined />,
              label: '知识库',
              disabled: true,
              title: 'AI 知识库将在后续版本上线',
            },
            { key: '/trash', icon: <DeleteOutlined />, label: '回收站' },
          ]}
        />
        <Dropdown
          menu={{
            items: userItems,
            onClick: ({ key }) => {
              if (key === 'tokens') navigate('/settings')
              else if (key === 'logout') handleLogout()
            },
          }}
        >
          <Space style={{ cursor: 'pointer' }}>
            <Avatar size="small" icon={<UserOutlined />} />
            <span>{userInfo?.nickname || '用户'}</span>
          </Space>
        </Dropdown>
      </Header>
      <Content style={{ background: '#f5f6f8' }}>
        <Outlet />
      </Content>
    </Layout>
  )
}
