import { useEffect, useState } from 'react'
import { Modal, TreeSelect } from 'antd'
import type { TreeSelectProps } from 'antd'
import { FolderOutlined, InboxOutlined } from '@ant-design/icons'
import type { NotebookNode } from '@/types/api'

type TreeDataItem = NonNullable<TreeSelectProps['treeData']>[number]

interface Props {
  open: boolean
  tree: NotebookNode[]
  confirmLoading?: boolean
  currentNotebookId?: number | null
  onOk: (notebookId: number | null) => void
  onCancel: () => void
}

function toTreeData(nodes: NotebookNode[]): TreeDataItem[] {
  return nodes.map((n) => ({
    value: n.id,
    title: n.name,
    icon: <FolderOutlined />,
    children: n.children?.length ? toTreeData(n.children) : undefined,
  }))
}

/** 移动笔记到目录弹窗（value=0 表示"未分类"） */
export default function MoveNoteModal({ open, tree, confirmLoading, currentNotebookId, onOk, onCancel }: Props) {
  const [value, setValue] = useState<number>(0)

  useEffect(() => {
    if (open) setValue(currentNotebookId || 0)
  }, [open, currentNotebookId])

  const treeData: TreeDataItem[] = [
    { value: 0, title: '未分类', icon: <InboxOutlined /> },
    ...toTreeData(tree),
  ]

  return (
    <Modal
      title="移动笔记"
      open={open}
      onOk={() => onOk(value === 0 ? null : value)}
      onCancel={onCancel}
      confirmLoading={confirmLoading}
      destroyOnHidden
    >
      <TreeSelect
        showSearch
        style={{ width: '100%' }}
        placeholder="选择目标目录"
        value={value}
        onChange={(v) => setValue(Number(v))}
        treeData={treeData}
        treeDefaultExpandAll
        treeIcon
      />
    </Modal>
  )
}
