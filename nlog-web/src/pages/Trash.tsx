import { useCallback, useEffect, useState } from 'react'
import { Button, Empty, Segmented, Space, Table } from 'antd'
import { ClearOutlined, DeleteOutlined, RollbackOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import dayjs from 'dayjs'
import { message, modal } from '@/components/AntdGlobal'
import SearchInput from '@/components/SearchInput'
import { deleteTrashItems, emptyTrash, getTrashList, restoreTrashItems } from '@/api/trash'
import type { TrashItem, TrashType } from '@/types/api'

/** 回收站页：类型筛选 + 搜索 + 恢复/彻底删除/一键清空 */
export default function Trash() {
  const [type, setType] = useState<TrashType | 'all'>('all')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const pageSize = 10
  const [list, setList] = useState<TrashItem[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [selectedKeys, setSelectedKeys] = useState<React.Key[]>([])

  const fetchList = useCallback(async () => {
    setLoading(true)
    try {
      const data = await getTrashList({
        type: type === 'all' ? undefined : type,
        keyword: keyword || undefined,
        page,
        page_size: pageSize,
      })
      setList(data.list || [])
      setTotal(data.pagination?.total ?? data.list?.length ?? 0)
    } finally {
      setLoading(false)
    }
  }, [type, keyword, page])

  useEffect(() => {
    fetchList()
  }, [fetchList])

  useEffect(() => {
    setPage(1)
    setSelectedKeys([])
  }, [type, keyword])

  const handleRestore = (item: TrashItem) => {
    modal.confirm({
      title: '恢复',
      content: `确定要恢复「${item.title}」吗？`,
      okText: '恢复',
      cancelText: '取消',
      onOk: async () => {
        await restoreTrashItems([{ type: item.type, id: item.id }])
        message.success('已恢复到原位置')
        fetchList()
      },
    })
  }

  const handleDelete = (item: TrashItem) => {
    modal.confirm({
      title: '彻底删除',
      content: `确定要彻底删除「${item.title}」吗？此操作不可恢复。`,
      okText: '彻底删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: async () => {
        await deleteTrashItems([{ type: item.type, id: item.id }])
        message.success('已彻底删除')
        fetchList()
      },
    })
  }

  const handleBatchRestore = async () => {
    const items = list.filter((i) => selectedKeys.includes(keyOf(i))).map((i) => ({ type: i.type, id: i.id }))
    await restoreTrashItems(items)
    message.success(`已恢复 ${items.length} 项`)
    setSelectedKeys([])
    fetchList()
  }

  const handleBatchDelete = () => {
    const count = selectedKeys.length
    modal.confirm({
      title: '彻底删除',
      content: `确定要彻底删除选中的 ${count} 项吗？此操作不可恢复。`,
      okText: '彻底删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: async () => {
        const items = list.filter((i) => selectedKeys.includes(keyOf(i))).map((i) => ({ type: i.type, id: i.id }))
        await deleteTrashItems(items)
        message.success('已彻底删除')
        setSelectedKeys([])
        fetchList()
      },
    })
  }

  const handleEmpty = () => {
    modal.confirm({
      title: '清空回收站',
      content: '确定要清空回收站吗？所有内容将被彻底删除且不可恢复。',
      okText: '清空',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: async () => {
        await emptyTrash()
        message.success('回收站已清空')
        setSelectedKeys([])
        fetchList()
      },
    })
  }

  const columns: ColumnsType<TrashItem> = [
    {
      title: '类型',
      dataIndex: 'type',
      width: 90,
      render: (t: TrashType) => (
        <span className={`nl-type-chip ${t === 'note' ? 'is-note' : 'is-notebook'}`}>
          {t === 'note' ? '笔记' : '目录'}
        </span>
      ),
    },
    {
      title: '标题',
      dataIndex: 'title',
      ellipsis: true,
      render: (v: string) => <span style={{ fontWeight: 500, color: 'var(--nl-ink-900)' }}>{v}</span>,
    },
    {
      title: '原位置',
      dataIndex: 'notebook_name',
      width: 160,
      render: (v: string | undefined) => v || <span style={{ color: 'var(--nl-ink-400)' }}>—</span>,
    },
    {
      title: '删除时间',
      dataIndex: 'deleted_at',
      width: 170,
      render: (v: string) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>{dayjs(v).format('YYYY-MM-DD HH:mm')}</span>
      ),
    },
    {
      title: '剩余天数',
      dataIndex: 'remaining_days',
      width: 120,
      render: (days: number) =>
        days <= 3 ? (
          <span className="nl-badge is-failed">
            <span className="nl-badge-dot" />
            {days} 天后清理
          </span>
        ) : (
          <span style={{ color: 'var(--nl-ink-500)', fontVariantNumeric: 'tabular-nums' }}>{days} 天后清理</span>
        ),
    },
    {
      title: '操作',
      key: 'action',
      width: 180,
      render: (_, item) => (
        <Space>
          <Button size="small" icon={<RollbackOutlined />} onClick={() => handleRestore(item)}>
            恢复
          </Button>
          <Button size="small" danger icon={<DeleteOutlined />} onClick={() => handleDelete(item)}>
            删除
          </Button>
        </Space>
      ),
    },
  ]

  return (
    <div className="nl-page">
      <div className="nl-page-head">
        <div>
          <h1 className="nl-page-title">回收站</h1>
          <p className="nl-page-desc">回收站内容保留 30 天，到期后由系统自动清理。</p>
        </div>
      </div>

      <div className="nl-panel">
        <div className="nl-panel-head">
          <div className="nl-toolbar-group">
            <Segmented
              value={type}
              onChange={(v) => setType(v as TrashType | 'all')}
              options={[
                { label: '全部', value: 'all' },
                { label: '笔记', value: 'note' },
                { label: '目录', value: 'notebook' },
              ]}
            />
            <SearchInput value={keyword} onChange={setKeyword} placeholder="搜索回收站..." />
          </div>

          <div className="nl-toolbar-group">
            {selectedKeys.length > 0 && (
              <>
                <span className="nl-chip-count">已选 {selectedKeys.length} 项</span>
                <Button icon={<RollbackOutlined />} onClick={handleBatchRestore}>
                  恢复所选（{selectedKeys.length}）
                </Button>
                <Button danger icon={<DeleteOutlined />} onClick={handleBatchDelete}>
                  彻底删除
                </Button>
              </>
            )}
            <Button danger icon={<ClearOutlined />} disabled={list.length === 0} onClick={handleEmpty}>
              一键清空
            </Button>
          </div>
        </div>

        <Table<TrashItem>
          rowKey={keyOf}
          columns={columns}
          dataSource={list}
          loading={loading}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t) => `共 ${t} 项`,
            onChange: (p) => setPage(p),
          }}
          rowSelection={{
            selectedRowKeys: selectedKeys,
            onChange: setSelectedKeys,
          }}
          locale={{
            emptyText: <Empty description="回收站是空的" style={{ padding: 40 }} />,
          }}
        />
      </div>
    </div>
  )
}

function keyOf(item: TrashItem): string {
  return `${item.type}-${item.id}`
}
