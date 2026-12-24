import { useState } from 'react'
import { Button, Checkbox, Form, Input } from 'antd'
import { LockOutlined, MailOutlined } from '@ant-design/icons'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router-dom'
import { login } from '@/api/auth'
import { useAuthStore } from '@/stores/authStore'
import { message } from '@/components/AntdGlobal'
import AuthBrandPanel from '@/components/AuthBrandPanel'

interface LoginForm {
  email: string
  password: string
  remember_me?: boolean
}

/** 登录页 */
export default function Login() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const accessToken = useAuthStore((s) => s.accessToken)
  const setAuth = useAuthStore((s) => s.setAuth)
  const [submitting, setSubmitting] = useState(false)

  // 已登录用户访问登录页 → 直接进入笔记列表
  if (accessToken) {
    return <Navigate to="/notes" replace />
  }

  const handleFinish = async (values: LoginForm) => {
    setSubmitting(true)
    try {
      const result = await login({ email: values.email, password: values.password, remember_me: values.remember_me })
      setAuth(result.token.access_token, result.token.refresh_token, result.user)
      message.success(`欢迎回来，${result.user.nickname}`)
      navigate(searchParams.get('redirect') || '/notes', { replace: true })
    } catch {
      // 错误提示由 axios 拦截器统一处理
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="nl-auth">
      <AuthBrandPanel />

      <main className="nl-auth-panel">
        <div className="nl-auth-box">
          <h1 className="nl-auth-title">登录 NLog</h1>
          <p className="nl-auth-desc">登录你的云端笔记</p>

          <Form<LoginForm> className="nl-auth-form" onFinish={handleFinish} layout="vertical" requiredMark={false}>
            <Form.Item
              name="email"
              rules={[
                { required: true, message: '请输入邮箱地址' },
                { type: 'email', message: '请输入正确的邮箱地址' },
              ]}
            >
              <Input prefix={<MailOutlined />} placeholder="邮箱" maxLength={255} size="large" />
            </Form.Item>
            <Form.Item
              name="password"
              rules={[
                { required: true, message: '请输入密码' },
                { min: 6, message: '密码长度不能少于6位' },
                { max: 32, message: '密码长度不能超过32位' },
              ]}
            >
              <Input.Password prefix={<LockOutlined />} placeholder="密码" size="large" />
            </Form.Item>
            <Form.Item name="remember_me" valuePropName="checked" style={{ marginBottom: 12 }}>
              <Checkbox>记住我（7 天免登录）</Checkbox>
            </Form.Item>
            <Form.Item style={{ marginBottom: 0 }}>
              <Button type="primary" htmlType="submit" block size="large" loading={submitting}>
                登录
              </Button>
            </Form.Item>
          </Form>

          <div className="nl-auth-switch">
            还没有账号？<Link to="/register">立即注册</Link>
          </div>
          <div className="nl-auth-version">NLog v{__APP_VERSION__}</div>
        </div>
      </main>
    </div>
  )
}
