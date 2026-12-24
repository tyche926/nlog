import { useCallback, useEffect, useState } from 'react'
import {
  Button,
  Drawer,
  Empty,
  Pagination,
  Select,
  Skeleton,
  Checkbox,
} from 'antd'
import {
  FileAddOutlined,
  ImportOutlined,
  ExportOutlined,
  FolderOpenOutlined,
  PlusOutlined,
} from '@ant-design/icons'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { message, modal } from '@/components/AntdGlobal'
import NotebookTree from '@/components/NotebookTree'
import CreateNotebookModal from '@/components/CreateNotebookModal'
import MoveNoteModal from '@/components/MoveNoteModal'
import NoteCard from '@/components/NoteCard'
import SearchInput from '@/components/SearchInput'
import BatchExportModal from '@/components/BatchExportModal'
import ExportProgressModal from '@/components/ExportProgressModal'
import ImportNotesModal from '@/components/ImportNotesModal'
import { useNotebookStore } from '@/stores/notebookStore'
import { createNotebook, renameNotebook, trashNotebook } from '@/api/notebook'
import { exportNote, getNoteList, moveNote, trashNote } from '@/api/note'
import { createExportTask } from '@/api/export'
import { saveBlob } from '@/utils/download'
import type {
  ExportTask,
  ExportTaskInput,
  NoteListItem,
  NotebookNode,
  Pagination as PaginationInfo,
} from '@/types/api'

const PAGE_SIZE = 10

type NotebookModalState = {
  open: boolean
  mode: 'create' | 'rename'
  parent: NotebookNode | null
  node: NotebookNode | null
}

/** 笔记列表页：左侧目录树 + 右侧笔记卡片列表 */
export default function NoteList() {
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()

  const tree = useNotebookStore((s) => s.tree)
  const loadTree = useNotebookStore((s) => s.loadTree)

  const notebookId = searchParams.get('notebook_id') ? Number(searchParams.get('notebook_id')) : null
  const currentNotebook = notebookId ? findNode(tree, notebookId) : null

  const [notes, setNotes] = useState<NoteListItem[]>([])
  const [pagination, setPagination] = useState<PaginationInfo>({ page: 1, page_size: PAGE_SIZE, total: 0, total_pages: 0 })
  const [loading, setLoading] = useState(false)
  const [page, setPage] = useState(1)
  const [keyword, setKeyword] = useState('')
  const [sortBy, setSortBy] = useState<'updated_at' | 'created_at'>('updated_at')
  const [checkedIds, setCheckedIds] = useState<number[]>([])

  const [notebookModal, setNotebookModal] = useState<NotebookModalState>({ open: false, mode: 'create', parent: null, node: null })
  const [notebookSaving, setNotebookSaving] = useState(false)
  const [moveTarget, setMoveTarget] = useState<NoteListItem | null>(null)
  const [moving, setMoving] = useState(false)
  const [importTarget, setImportTarget] = useState<{ notebookId: number | null } | null>(null)
  const [exportOpen, setExportOpen] = useState(false)
  const [exportTask, setExportTask] = useState<ExportTask | null>(null)
  const [treeDrawerOpen, setTreeDrawerOpen] = useState(false)

  useEffect(() => {
    loadTree()
  }, [loadTree])

  const fetchNotes = useCallback(async () => {
    setLoading(true)
    try {
      const data = await getNoteList({
        page,
        page_size: PAGE_SIZE,
        notebook_id: notebookId ?? undefined,
        keyword: keyword || undefined,
        sort_by: sortBy,
        sort_order: 'desc',
      })
      setNotes(data.list || [])
      setPagination(data.pagination)
    } finally {
      setLoading(false)
    }
  }, [page, notebookId, keyword, sortBy])

  useEffect(() => {
    fetchNotes()
  }, [fetchNotes])

  // 切换目录时回到第一页并清空勾选
  useEffect(() => {
    setPage(1)
    setCheckedIds([])
  }, [notebookId])

  const selectNotebook = (id: number | null) => {
    setSearchParams(id ? { notebook_id: String(id) } : {}, { replace: true })
  }

  const refresh = useCallback(() => {
    fetchNotes()
    loadTree()
  }, [fetchNotes, loadTree])

  /* ---------- 目录操作 ---------- */

  const handleNotebookOk = async (name: string) => {
    setNotebookSaving(true)
    try {
      if (notebookModal.mode === 'create') {
        await createNotebook({ name, parent_id: notebookModal.parent?.id ?? null })
        message.success('目录创建成功')
      } else if (notebookModal.node) {
        await renameNotebook(notebookModal.node.id, name)
        message.success('重命名成功')
      }
      setNotebookModal((s) => ({ ...s, open: false }))
      loadTree()
    } finally {
      setNotebookSaving(false)
    }
  }

  const handleDeleteNotebook = (node: NotebookNode) => {
    modal.confirm({
      title: '移入回收站',
      content: `确定要将目录「${node.name}」移入回收站吗？目录下的笔记将移动到"未分类"，30 天后自动清理。`,
      okText: '移入回收站',
      cancelText: '取消',
      onOk: async () => {
        const res = await trashNotebook(node.id)
        message.success(
          res?.moved_notes_count
            ? `目录已移入回收站，${res.moved_notes_count} 篇笔记移动到"未分类"`
            : '目录已移入回收站',
        )
        if (notebookId && isNodeInTree(node, notebookId)) selectNotebook(null)
        loadTree()
        fetchNotes()
      },
    })
  }

  /* ---------- 笔记操作 ---------- */

  const handleDeleteNote = (note: NoteListItem) => {
    modal.confirm({
      title: '移入回收站',
      content: `确定要将笔记「${note.title || '无标题'}」移入回收站吗？30 天后将自动清理。`,
      okText: '移入回收站',
      cancelText: '取消',
      onOk: async () => {
        await trashNote(note.id)
        message.success('已移入回收站')
        refresh()
      },
    })
  }

  const handleMoveOk = async (targetNotebookId: number | null) => {
    if (!moveTarget) return
    setMoving(true)
    try {
      await moveNote(moveTarget.id, targetNotebookId)
      message.success('移动成功')
      setMoveTarget(null)
      refresh()
    } finally {
      setMoving(false)
    }
  }

  const handleExportSingle = async (note: NoteListItem, format: 'md' | 'html' | 'pdf') => {
    const { blob, filename } = await exportNote(note.id, format)
    saveBlob(blob, filename || `${note.title || 'note'}.${format}`)
    message.success('导出成功')
  }

  const handleBatchExport = async (payload: ExportTaskInput) => {
    setExportOpen(false)
    const result = await createExportTask(payload)
    if (result.type === 'file') {
      saveBlob(result.blob, result.filename)
      message.success('导出成功，文件已开始下载')
    } else {
      message.info(`笔记较多（${result.task.total_count} 篇），已创建后台导出任务`)
      setExportTask(result.task)
    }
  }

  const allPageChecked = notes.length > 0 && notes.every((n) => checkedIds.includes(n.id))

  const sidebarContent = (
    <>
      <div className="nl-side-body">
        <NotebookTree
          tree={tree}
          loading={false}
          selectedId={notebookId}
          onSelect={(id) => {
            selectNotebook(id)
            setTreeDrawerOpen(false)
          }}
          onCreateChild={(parent) => setNotebookModal({ open: true, mode: 'create', parent, node: null })}
          onRename={(node) => setNotebookModal({ open: true, mode: 'rename', parent: null, node })}
          onImport={(node) => setImportTarget({ notebookId: node?.id ?? null })}
          onDelete={handleDeleteNotebook}
        />
      </div>
      <div className="nl-side-foot">
        <Button
          block
          icon={<PlusOutlined />}
          onClick={() => setNotebookModal({ open: true, mode: 'create', parent: currentNotebook, node: null })}
        >
          新建目录
        </Button>
      </div>
    </>
  )

  return (
    <div className="nl-notes">
      {/* 左侧目录树 */}
      <aside className="nl-side">
        <div className="nl-side-head">
          <span className="nl-side-title">目录</span>
        </div>
        {sidebarContent}
      </aside>

      {/* 右侧笔记列表 */}
      <main className="nl-main">
        <div className="nl-main-inner">
          <div className="nl-page-head">
            <div>
              <h1 className="nl-page-title">{currentNotebook ? currentNotebook.name : '全部笔记'}</h1>
              <p className="nl-page-desc">
                {keyword
                  ? `搜索「${keyword}」· 共 ${pagination.total} 篇`
                  : `共 ${pagination.total} 篇笔记`}
              </p>
            </div>
            <Button
              className="nl-side-trigger"
              icon={<FolderOpenOutlined />}
              onClick={() => setTreeDrawerOpen(true)}
            >
              目录
            </Button>
          </div>

          {/* 工具栏 */}
          <div className="nl-list-toolbar">
            <div className="nl-toolbar-group">
              <SearchInput value={keyword} onChange={(v) => { setPage(1); setKeyword(v) }} />
              <Select
                value={sortBy}
                onChange={(v) => { setPage(1); setSortBy(v) }}
                style={{ width: 140 }}
                options={[
                  { value: 'updated_at', label: '按更新时间' },
                  { value: 'created_at', label: '按创建时间' },
                ]}
              />
            </div>
            <div className="nl-toolbar-group">
              <Checkbox
                checked={allPageChecked}
                indeterminate={!allPageChecked && checkedIds.length > 0}
                onChange={(e) =>
                  setCheckedIds(e.target.checked ? Array.from(new Set([...checkedIds, ...notes.map((n) => n.id)])) : [])
                }
              >
                全选本页
              </Checkbox>
              {checkedIds.length > 0 && <span className="nl-chip-count">已选 {checkedIds.length} 篇</span>}
              <Button icon={<ImportOutlined />} onClick={() => setImportTarget({ notebookId })}>
                导入
              </Button>
              <Button
                icon={<ExportOutlined />}
                disabled={notes.length === 0}
                onClick={() => setExportOpen(true)}
              >
                批量导出{checkedIds.length > 0 ? `（${checkedIds.length}）` : ''}
              </Button>
              <Button
                type="primary"
                icon={<FileAddOutlined />}
                onClick={() => navigate(notebookId ? `/notes/new?notebook_id=${notebookId}` : '/notes/new')}
              >
                新建笔记
              </Button>
            </div>
          </div>

          {/* 列表 */}
          {loading ? (
            <div className="nl-panel">
              <div className="nl-panel-body">
                <Skeleton active paragraph={{ rows: 6 }} />
              </div>
            </div>
          ) : notes.length === 0 ? (
            <div className="nl-empty-card">
              <Empty
                description={
                  keyword
                    ? '未找到相关笔记'
                    : currentNotebook
                      ? '该目录下还没有笔记'
                      : '还没有笔记，点击创建第一篇'
                }
              >
                {!keyword && (
                  <Button
                    type="primary"
                    icon={<FileAddOutlined />}
                    onClick={() => navigate(notebookId ? `/notes/new?notebook_id=${notebookId}` : '/notes/new')}
                  >
                    新建笔记
                  </Button>
                )}
              </Empty>
            </div>
          ) : (
            <>
              <div className="nl-list">
                {notes.map((note) => (
                  <NoteCard
                    key={note.id}
                    note={note}
                    checked={checkedIds.includes(note.id)}
                    onCheckChange={(checked) =>
                      setCheckedIds((prev) => (checked ? [...prev, note.id] : prev.filter((id) => id !== note.id)))
                    }
                    onClick={() => navigate(`/notes/${note.id}`)}
                    onEdit={() => navigate(`/notes/${note.id}/edit`)}
                    onMove={() => setMoveTarget(note)}
                    onExport={(format) => handleExportSingle(note, format)}
                    onDelete={() => handleDeleteNote(note)}
                  />
                ))}
              </div>
              <div className="nl-list-foot">
                <Pagination
                  current={pagination.page}
                  pageSize={pagination.page_size}
                  total={pagination.total}
                  showSizeChanger={false}
                  showTotal={(total) => `共 ${total} 篇`}
                  onChange={(p) => setPage(p)}
                />
              </div>
            </>
          )}
        </div>
      </main>

      {/* 窄屏：目录抽屉（与侧栏同一份内容，不改变操作路径） */}
      <Drawer
        title="目录"
        placement="left"
        width={288}
        open={treeDrawerOpen}
        onClose={() => setTreeDrawerOpen(false)}
        styles={{ body: { padding: 0, display: 'flex', flexDirection: 'column' } }}
      >
        {sidebarContent}
      </Drawer>

      {/* 目录新建/重命名弹窗 */}
      <CreateNotebookModal
        open={notebookModal.open}
        title={notebookModal.mode === 'create' ? (notebookModal.parent ? `在「${notebookModal.parent.name}」下新建目录` : '新建目录') : '重命名目录'}
        initialValue={notebookModal.mode === 'rename' ? notebookModal.node?.name : ''}
        confirmLoading={notebookSaving}
        onOk={handleNotebookOk}
        onCancel={() => setNotebookModal((s) => ({ ...s, open: false }))}
      />

      {/* 移动笔记弹窗 */}
      <MoveNoteModal
        open={!!moveTarget}
        tree={tree}
        confirmLoading={moving}
        currentNotebookId={moveTarget?.notebook_id ?? null}
        onOk={handleMoveOk}
        onCancel={() => setMoveTarget(null)}
      />

      {/* 导入弹窗 */}
      <ImportNotesModal
        open={!!importTarget}
        tree={tree}
        defaultNotebookId={importTarget?.notebookId ?? null}
        onDone={refresh}
        onCancel={() => setImportTarget(null)}
      />

      {/* 批量导出弹窗 */}
      <BatchExportModal
        open={exportOpen}
        selectedIds={checkedIds}
        notebookId={notebookId}
        notebookName={currentNotebook?.name}
        onOk={handleBatchExport}
        onCancel={() => setExportOpen(false)}
      />

      {/* 导出任务进度弹窗 */}
      <ExportProgressModal task={exportTask} onClose={() => setExportTask(null)} />
    </div>
  )
}

function findNode(nodes: NotebookNode[], id: number): NotebookNode | null {
  for (const n of nodes) {
    if (n.id === id) return n
    const found = n.children?.length ? findNode(n.children, id) : null
    if (found) return found
  }
  return null
}

function isNodeInTree(node: NotebookNode, targetId: number): boolean {
  if (node.id === targetId) return true
  return !!node.children?.some((c) => isNodeInTree(c, targetId))
}
