import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Empty, Form, Input, Modal, Popconfirm, Select, Space, Table } from 'antd'
import { CopyOutlined, DeleteOutlined, KeyOutlined, PlusOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import dayjs from 'dayjs'
import { message } from '@/components/AntdGlobal'
import { createToken, deleteToken, getTokens } from '@/api/token'
import type { ApiToken, ApiTokenCreated } from '@/types/api'

/** 设置页：API 令牌管理（供 AI agent 通过 MCP 访问笔记） */
export default function Settings() {
  const [list, setList] = useState<ApiToken[]>([])
  const [loading, setLoading] = useState(false)
  const [createOpen, setCreateOpen] = useState(false)
  const [creating, setCreating] = useState(false)
  const [createdToken, setCreatedToken] = useState<ApiTokenCreated | null>(null)
  const [form] = Form.useForm<{ name: string; expires_in_days: number }>()

  const fetchList = useCallback(async () => {
    setLoading(true)
    try {
      const data = await getTokens()
      setList(data?.list ?? [])
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchList()
  }, [fetchList])

  const openCreate = () => {
    form.resetFields()
    setCreateOpen(true)
  }

  const handleCreate = async () => {
    const { name, expires_in_days } = await form.validateFields()
    setCreating(true)
    try {
      const data = await createToken({ name: name.trim(), expires_in_days })
      setCreateOpen(false)
      setCreatedToken(data)
      fetchList()
    } catch {
      // 错误提示由 axios 拦截器统一处理
    } finally {
      setCreating(false)
    }
  }

  const handleDelete = async (item: ApiToken) => {
    try {
      await deleteToken(item.id)
      message.success('令牌已删除')
      fetchList()
    } catch {
      // 错误提示由 axios 拦截器统一处理
    }
  }

  const handleCopy = async () => {
    if (!createdToken) return
    try {
      await copyText(createdToken.token)
      message.success('已复制到剪贴板')
    } catch {
      message.error('复制失败，请手动选择并复制')
    }
  }

  const isExpired = (expiresAt: string) => dayjs(expiresAt).isBefore(dayjs())

  const columns: ColumnsType<ApiToken> = [
    {
      title: '名称',
      dataIndex: 'name',
      ellipsis: true,
      render: (v: string) => (
        <Space>
          <KeyOutlined style={{ color: 'var(--nl-brand-600)' }} />
          <span style={{ fontWeight: 600, color: 'var(--nl-ink-900)' }}>{v}</span>
        </Space>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 170,
      render: (v: string) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>{dayjs(v).format('YYYY-MM-DD HH:mm')}</span>
      ),
    },
    {
      title: '过期时间',
      dataIndex: 'expires_at',
      width: 240,
      render: (v: string) => (
        <Space>
          <span style={{ fontVariantNumeric: 'tabular-nums', whiteSpace: 'nowrap' }}>
            {dayjs(v).format('YYYY-MM-DD HH:mm')}
          </span>
          {isExpired(v) ? (
            <span className="nl-badge is-failed">
              <span className="nl-badge-dot" />
              已过期
            </span>
          ) : (
            <span className="nl-badge is-done">
              <span className="nl-badge-dot" />
              有效
            </span>
          )}
        </Space>
      ),
    },
    {
      title: '最后使用',
      dataIndex: 'last_used_at',
      width: 170,
      render: (v: string | null) =>
        v ? (
          <span style={{ fontVariantNumeric: 'tabular-nums' }}>{dayjs(v).format('YYYY-MM-DD HH:mm')}</span>
        ) : (
          <span style={{ color: 'var(--nl-ink-400)' }}>从未使用</span>
        ),
    },
    {
      title: '操作',
      key: 'action',
      width: 110,
      render: (_, item) => (
        <Popconfirm
          title="删除令牌"
          description={`确定删除「${item.name}」吗？使用该令牌的 AI agent 将立即失去访问权限。`}
          okText="删除"
          okButtonProps={{ danger: true }}
          cancelText="取消"
          onConfirm={() => handleDelete(item)}
        >
          <Button size="small" danger icon={<DeleteOutlined />}>
            删除
          </Button>
        </Popconfirm>
      ),
    },
  ]

  return (
    <div className="nl-page">
      <div className="nl-page-head">
        <div>
          <h1 className="nl-page-title">设置</h1>
          <p className="nl-page-desc">管理 API 令牌，让 AI agent 通过 MCP 安全地访问你的笔记</p>
        </div>
      </div>

      <div className="nl-panel">
        <div className="nl-panel-head">
          <h2 className="nl-panel-title">
            <KeyOutlined />
            API 令牌
          </h2>
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建令牌
          </Button>
        </div>

        <div className="nl-panel-body">
          <p className="nl-page-desc" style={{ marginTop: 0, marginBottom: 16 }}>
            API 令牌用于让 AI agent 通过 MCP 访问你的笔记。令牌明文仅在创建时显示一次，请妥善保管；泄露或不再使用时请及时删除。
          </p>

          <Table<ApiToken>
            rowKey="id"
            columns={columns}
            dataSource={list}
            loading={loading}
            pagination={false}
            locale={{
              emptyText: (
                <Empty
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                  description="还没有 API 令牌。创建一个令牌，即可让 AI agent 通过 MCP 检索和管理你的笔记。"
                  style={{ padding: 40 }}
                />
              ),
            }}
          />
        </div>
      </div>

      {/* 创建令牌弹窗 */}
      <Modal
        title="新建 API 令牌"
        open={createOpen}
        onOk={handleCreate}
        onCancel={() => setCreateOpen(false)}
        confirmLoading={creating}
        okText="创建"
        cancelText="取消"
        destroyOnHidden
      >
        <Form form={form} layout="vertical" initialValues={{ expires_in_days: 30 }}>
          <Form.Item
            name="name"
            label="令牌名称"
            rules={[
              { required: true, message: '请输入令牌名称' },
              { max: 64, message: '令牌名称不能超过 64 个字符' },
            ]}
          >
            <Input placeholder="例如：mcp-cli" maxLength={64} autoFocus />
          </Form.Item>
          <Form.Item name="expires_in_days" label="有效期" rules={[{ required: true, message: '请选择有效期' }]}>
            <Select
              options={[
                { value: 7, label: '7 天' },
                { value: 15, label: '15 天' },
                { value: 30, label: '30 天' },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>

      {/* 令牌明文展示弹窗（仅此一次） */}
      <Modal
        title="令牌创建成功"
        open={!!createdToken}
        onCancel={() => setCreatedToken(null)}
        maskClosable={false}
        footer={
          <Button type="primary" onClick={() => setCreatedToken(null)}>
            我已保存，关闭
          </Button>
        }
      >
        <Alert
          type="warning"
          showIcon
          message="令牌明文仅显示这一次，关闭后将无法再次查看，请立即复制保存。"
          style={{ marginBottom: 16 }}
        />
        <Space.Compact style={{ width: '100%' }}>
          <Input readOnly value={createdToken?.token} style={{ fontFamily: 'var(--nl-font-mono)' }} />
          <Button type="primary" icon={<CopyOutlined />} onClick={handleCopy}>
            复制
          </Button>
        </Space.Compact>
        {createdToken && (
          <p className="nl-page-desc" style={{ marginTop: 12, marginBottom: 0, fontSize: 12 }}>
            名称：{createdToken.name}，有效期至 {dayjs(createdToken.expires_at).format('YYYY-MM-DD HH:mm')}
          </p>
        )}
      </Modal>
    </div>
  )
}

/** 复制文本到剪贴板，非安全源（http）下降级为 execCommand */
async function copyText(text: string) {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text)
    return
  }
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.style.position = 'fixed'
  textarea.style.opacity = '0'
  document.body.appendChild(textarea)
  textarea.select()
  try {
    if (!document.execCommand('copy')) throw new Error('copy failed')
  } finally {
    document.body.removeChild(textarea)
  }
}
