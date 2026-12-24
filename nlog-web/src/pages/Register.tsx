import { useState } from 'react'
import { Button, Form, Input } from 'antd'
import { LockOutlined, MailOutlined, UserOutlined } from '@ant-design/icons'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { register } from '@/api/auth'
import { login } from '@/api/auth'
import { useAuthStore } from '@/stores/authStore'
import { message } from '@/components/AntdGlobal'
import AuthBrandPanel from '@/components/AuthBrandPanel'

interface RegisterForm {
  nickname: string
  email: string
  password: string
  confirm_password: string
}

/** 注册页：注册成功后自动登录并进入笔记列表 */
export default function Register() {
  const navigate = useNavigate()
  const accessToken = useAuthStore((s) => s.accessToken)
  const setAuth = useAuthStore((s) => s.setAuth)
  const [submitting, setSubmitting] = useState(false)

  if (accessToken) {
    return <Navigate to="/notes" replace />
  }

  const handleFinish = async (values: RegisterForm) => {
    setSubmitting(true)
    try {
      await register({ nickname: values.nickname, email: values.email, password: values.password })
      // 注册成功自动登录
      const result = await login({ email: values.email, password: values.password })
      setAuth(result.token.access_token, result.token.refresh_token, result.user)
      message.success(`注册成功，欢迎加入 NLog，${result.user.nickname}！`)
      navigate('/notes', { replace: true })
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
          <h1 className="nl-auth-title">创建账号</h1>
          <p className="nl-auth-desc">注册后即可开始记录你的笔记</p>

          <Form<RegisterForm> className="nl-auth-form" onFinish={handleFinish} layout="vertical" requiredMark={false}>
            <Form.Item
              name="nickname"
              rules={[
                { required: true, message: '请输入昵称' },
                { pattern: /^[\u4e00-\u9fa5a-zA-Z0-9_]{2,20}$/, message: '昵称为2-20位中英文、数字或下划线' },
              ]}
            >
              <Input prefix={<UserOutlined />} placeholder="昵称" maxLength={20} size="large" />
            </Form.Item>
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
              <Input.Password prefix={<LockOutlined />} placeholder="密码（6-32位）" size="large" />
            </Form.Item>
            <Form.Item
              name="confirm_password"
              dependencies={['password']}
              rules={[
                { required: true, message: '请再次输入密码' },
                ({ getFieldValue }) => ({
                  validator(_, value) {
                    if (!value || getFieldValue('password') === value) return Promise.resolve()
                    return Promise.reject(new Error('两次输入的密码不一致'))
                  },
                }),
              ]}
            >
              <Input.Password prefix={<LockOutlined />} placeholder="确认密码" size="large" />
            </Form.Item>
            <Form.Item style={{ marginBottom: 0 }}>
              <Button type="primary" htmlType="submit" block size="large" loading={submitting}>
                注册
              </Button>
            </Form.Item>
          </Form>

          <div className="nl-auth-switch">
            已有账号？<Link to="/login">直接登录</Link>
          </div>
        </div>
      </main>
    </div>
  )
}
