import { Dropdown, Tooltip } from 'antd'
import {
  DeleteOutlined,
  DownOutlined,
  FileTextOutlined,
  KeyOutlined,
  LogoutOutlined,
  RobotOutlined,
} from '@ant-design/icons'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuthStore } from '@/stores/authStore'
import { logout } from '@/api/auth'

/** 品牌标记：与 favicon 同一套圆角笔记图形 */
function BrandMark({ size = 16 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <rect x="4.5" y="2.5" width="15" height="19" rx="3.5" stroke="currentColor" strokeWidth="1.8" />
      <path
        d="M8.5 8h7M8.5 12h7M8.5 16h4.2"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
      />
    </svg>
  )
}

/** 全局布局：顶部导航 + 内容区 */
export default function AppLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const userInfo = useAuthStore((s) => s.userInfo)
  const clearAuth = useAuthStore((s) => s.clearAuth)

  const selectedKey = location.pathname.startsWith('/trash')
    ? '/trash'
    : location.pathname.startsWith('/knowledge')
      ? '/knowledge'
      : '/notes'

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

  const nickname = userInfo?.nickname || '用户'
  const avatarText = nickname.trim().charAt(0).toUpperCase() || 'U'

  const navItem = (
    key: string,
    label: string,
    icon: React.ReactNode,
    opts?: { disabled?: boolean; soon?: boolean },
  ) => {
    const active = selectedKey === key && !opts?.disabled
    const button = (
      <button
        key={key}
        type="button"
        className={`nl-nav-item${active ? ' is-active' : ''}${opts?.disabled ? ' is-disabled' : ''}`}
        aria-current={active ? 'page' : undefined}
        aria-disabled={opts?.disabled || undefined}
        onClick={() => {
          if (!opts?.disabled) navigate(key)
        }}
      >
        {icon}
        <span className="nl-nav-label">{label}</span>
        {opts?.soon && <span className="nl-nav-soon">即将上线</span>}
      </button>
    )
    return opts?.disabled ? (
      <Tooltip key={key} title="AI 知识库将在后续版本上线">
        {button}
      </Tooltip>
    ) : (
      button
    )
  }

  return (
    <div className="nl-app">
      <header className="nl-header">
        <button type="button" className="nl-brand" onClick={() => navigate('/notes')} aria-label="NLog 笔记首页">
          <span className="nl-brand-mark">
            <BrandMark />
          </span>
          <span className="nl-brand-name">NLog 笔记</span>
          <span className="nl-brand-version">v{__APP_VERSION__}</span>
        </button>

        <nav className="nl-nav" aria-label="主导航">
          {navItem('/notes', '我的笔记', <FileTextOutlined />)}
          {navItem('/knowledge', '知识库', <RobotOutlined />, { disabled: true, soon: true })}
          {navItem('/trash', '回收站', <DeleteOutlined />)}
        </nav>

        <div className="nl-header-right">
          <Dropdown
            menu={{
              items: userItems,
              onClick: ({ key }) => {
                if (key === 'tokens') navigate('/settings')
                else if (key === 'logout') handleLogout()
              },
            }}
            trigger={['click']}
          >
            <button type="button" className="nl-user" aria-label="账户菜单">
              <span className="nl-avatar">{avatarText}</span>
              <span className="nl-user-name">{nickname}</span>
              <DownOutlined />
            </button>
          </Dropdown>
        </div>
      </header>

      <div className="nl-content">
        <Outlet />
      </div>
    </div>
  )
}
