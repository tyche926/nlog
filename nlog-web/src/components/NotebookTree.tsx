import { useState } from 'react'
import { Dropdown, Empty, Skeleton, Tree, type MenuProps } from 'antd'
import type { DataNode } from 'antd/es/tree'
import { FolderOutlined, FileTextOutlined } from '@ant-design/icons'
import type { NotebookNode } from '@/types/api'

interface Props {
  tree: NotebookNode[]
  loading: boolean
  selectedId: number | null
  onSelect: (id: number | null) => void
  onCreateChild: (parent: NotebookNode | null) => void
  onRename: (node: NotebookNode) => void
  onImport: (node: NotebookNode | null) => void
  onDelete: (node: NotebookNode) => void
}

function flatten(nodes: NotebookNode[], map: Map<number, NotebookNode> = new Map()) {
  for (const n of nodes) {
    map.set(n.id, n)
    if (n.children?.length) flatten(n.children, map)
  }
  return map
}

function toTreeData(nodes: NotebookNode[]): DataNode[] {
  return nodes.map((n) => ({
    key: n.id,
    icon: <FolderOutlined style={{ color: '#fadb14' }} />,
    title: (
      <span>
        {n.name}
        <span style={{ color: '#999', fontSize: 12, marginLeft: 4 }}>{n.note_count}</span>
      </span>
    ),
    children: n.children?.length ? toTreeData(n.children) : undefined,
  }))
}

/** 目录树：展开/折叠 + 右键菜单（新建子目录/重命名/导入/删除） */
export default function NotebookTree(props: Props) {
  const { tree, loading, selectedId, onSelect, onCreateChild, onRename, onImport, onDelete } = props
  const [menu, setMenu] = useState<{ node: NotebookNode; x: number; y: number } | null>(null)
  const [expandedKeys, setExpandedKeys] = useState<React.Key[]>([])

  const nodeMap = flatten(tree)

  const menuItems: MenuProps['items'] = [
    { key: 'create', label: '新建子目录' },
    { key: 'rename', label: '重命名' },
    { key: 'import', label: '导入 Markdown' },
    { type: 'divider' },
    { key: 'delete', label: '移入回收站', danger: true },
  ]

  const handleMenuClick: MenuProps['onClick'] = ({ key, domEvent }) => {
    domEvent.stopPropagation()
    if (!menu) return
    const node = menu.node
    setMenu(null)
    if (key === 'create') onCreateChild(node)
    if (key === 'rename') onRename(node)
    if (key === 'import') onImport(node)
    if (key === 'delete') onDelete(node)
  }

  return (
    <div style={{ padding: '12px 8px', height: '100%', overflow: 'auto' }}>
      {/* 全部笔记（根节点） */}
      <div
        onClick={() => onSelect(null)}
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 6,
          padding: '6px 8px',
          borderRadius: 6,
          cursor: 'pointer',
          background: selectedId === null ? '#e6f4ff' : 'transparent',
          color: selectedId === null ? '#1677ff' : 'inherit',
          fontWeight: selectedId === null ? 600 : 400,
        }}
      >
        <FileTextOutlined />
        全部笔记
      </div>

      {loading ? (
        <Skeleton active paragraph={{ rows: 4 }} style={{ padding: '12px 8px' }} />
      ) : tree.length === 0 ? (
        <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无目录" style={{ marginTop: 24 }} />
      ) : (
        <Tree
          showIcon
          blockNode
          treeData={toTreeData(tree)}
          expandedKeys={expandedKeys}
          onExpand={(keys) => setExpandedKeys(keys)}
          selectedKeys={selectedId === null ? [] : [selectedId]}
          onSelect={(keys) => {
            if (keys.length > 0) onSelect(Number(keys[0]))
          }}
          onRightClick={({ event, node }) => {
            event.preventDefault()
            const id = Number(node.key)
            const target = nodeMap.get(id)
            if (target) setMenu({ node: target, x: event.clientX, y: event.clientY })
          }}
        />
      )}

      {menu && (
        <Dropdown
          open
          menu={{ items: menuItems, onClick: handleMenuClick }}
          onOpenChange={(open) => !open && setMenu(null)}
        >
          <div style={{ position: 'fixed', top: menu.y, left: menu.x, width: 1, height: 1 }} />
        </Dropdown>
      )}
    </div>
  )
}
