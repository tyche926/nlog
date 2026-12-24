import { useCallback, useEffect, useRef, useState } from 'react'
import { Button, Input, Switch, Tooltip } from 'antd'
import {
  ArrowLeftOutlined,
  EyeOutlined,
  EditOutlined,
  SaveOutlined,
  RobotOutlined,
} from '@ant-design/icons'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'
import dayjs from 'dayjs'
import { message, modal } from '@/components/AntdGlobal'
import MarkdownEditor from '@/components/MarkdownEditor'
import MarkdownPreview from '@/components/MarkdownPreview'
import { useNoteStore } from '@/stores/noteStore'
import { useNotebookStore } from '@/stores/notebookStore'
import { createNote, getNoteDetail, updateNote } from '@/api/note'
import { ApiError } from '@/api/client'
import { Skeleton, TreeSelect } from 'antd'
import type { TreeSelectProps } from 'antd'
import type { NotebookNode } from '@/types/api'

const AUTO_SAVE_INTERVAL = 30_000

type TreeDataItem = NonNullable<TreeSelectProps['treeData']>[number]

function toTreeData(nodes: NotebookNode[]): TreeDataItem[] {
  return nodes.map((n) => ({
    value: n.id,
    title: n.name,
    children: n.children?.length ? toTreeData(n.children) : undefined,
  }))
}

/** 笔记编辑页：Markdown 编辑 + 实时预览 + 30s 自动保存 + 乐观锁冲突处理 */
export default function NoteEditor() {
  const { id } = useParams()
  const noteId = id ? Number(id) : undefined
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()

  const currentNote = useNoteStore((s) => s.currentNote)
  const isDirty = useNoteStore((s) => s.isDirty)
  const setCurrentNote = useNoteStore((s) => s.setCurrentNote)
  const updateTitle = useNoteStore((s) => s.updateTitle)
  const updateContent = useNoteStore((s) => s.updateContent)
  const updateNotebook = useNoteStore((s) => s.updateNotebook)
  const updateKnowledge = useNoteStore((s) => s.updateKnowledge)
  const markClean = useNoteStore((s) => s.markClean)

  const tree = useNotebookStore((s) => s.tree)
  const loadTree = useNotebookStore((s) => s.loadTree)

  const [loading, setLoading] = useState(!!noteId)
  const [saving, setSaving] = useState(false)
  const [lastSavedAt, setLastSavedAt] = useState(dayjs())
  const [showPreview, setShowPreview] = useState(true)
  const savingRef = useRef(false)

  useEffect(() => {
    loadTree()
  }, [loadTree])

  /* ---------- 加载笔记 ---------- */

  useEffect(() => {
    if (noteId) {
      setLoading(true)
      getNoteDetail(noteId)
        .then((detail) => {
          setCurrentNote({
            id: detail.id,
            title: detail.title,
            content: detail.content,
            notebook_id: detail.notebook_id,
            is_knowledge: detail.is_knowledge,
            version: detail.version,
          })
        })
        .finally(() => setLoading(false))
    } else {
      const preset = searchParams.get('notebook_id')
      setCurrentNote({
        title: '',
        content: '',
        notebook_id: preset ? Number(preset) : null,
        is_knowledge: false,
        version: 0,
      })
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [noteId])

  /* ---------- 保存 ---------- */

  const save = useCallback(
    async (manual = false) => {
      const note = useNoteStore.getState().currentNote
      if (!note || savingRef.current) return
      if (!manual && !useNoteStore.getState().isDirty) return
      if (!note.title.trim() && !note.content.trim()) {
        if (manual) message.warning('标题和内容不能同时为空')
        return
      }
      savingRef.current = true
      setSaving(true)
      try {
        if (note.id) {
          const updated = await updateNote(note.id, {
            title: note.title,
            content: note.content,
            notebook_id: note.notebook_id,
            is_knowledge: note.is_knowledge,
            version: note.version,
          })
          setCurrentNote({ ...note, version: updated.version })
        } else {
          const created = await createNote({
            title: note.title,
            content: note.content,
            notebook_id: note.notebook_id,
            is_knowledge: note.is_knowledge,
          })
          setCurrentNote({ ...note, id: created.id, version: created.version })
          navigate(`/notes/${created.id}/edit`, { replace: true })
        }
        markClean()
        setLastSavedAt(dayjs())
        if (manual) message.success('保存成功')
      } catch (e) {
        if (e instanceof ApiError && e.status === 409) {
          modal.confirm({
            title: '笔记冲突',
            content: '该笔记已被其他设备修改。刷新将获取服务器最新内容，当前未保存的修改会丢失。',
            okText: '刷新为服务器版本',
            cancelText: '留在当前页面',
            onOk: () => {
              if (note.id) {
                getNoteDetail(note.id).then((detail) => {
                  setCurrentNote({
                    id: detail.id,
                    title: detail.title,
                    content: detail.content,
                    notebook_id: detail.notebook_id,
                    is_knowledge: detail.is_knowledge,
                    version: detail.version,
                  })
                  message.info('已刷新为服务器最新版本')
                })
              }
            },
          })
        }
        // 其他错误由拦截器统一提示，保留编辑内容供用户重试
      } finally {
        savingRef.current = false
        setSaving(false)
      }
    },
    [navigate, setCurrentNote, markClean],
  )

  const saveRef = useRef(save)
  saveRef.current = save

  // 自动保存（每 30s，仅在有改动时）
  useEffect(() => {
    const timer = setInterval(() => saveRef.current(), AUTO_SAVE_INTERVAL)
    return () => clearInterval(timer)
  }, [])

  // 关闭/刷新页面时提醒未保存内容
  useEffect(() => {
    const handler = (e: BeforeUnloadEvent) => {
      if (useNoteStore.getState().isDirty) {
        e.preventDefault()
        e.returnValue = ''
      }
    }
    window.addEventListener('beforeunload', handler)
    return () => window.removeEventListener('beforeunload', handler)
  }, [])

  // Ctrl/Cmd + S 手动保存
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        saveRef.current(true)
      }
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [])

  const handleBack = () => {
    if (useNoteStore.getState().isDirty) {
      modal.confirm({
        title: '有未保存的修改',
        content: '是否保存后再返回笔记列表？',
        okText: '保存并返回',
        cancelText: '不保存返回',
        onOk: async () => {
          await saveRef.current(true)
          navigate('/notes')
        },
        onCancel: () => navigate('/notes'),
      })
    } else {
      navigate('/notes')
    }
  }

  if (loading || !currentNote) {
    return (
      <div className="nl-page">
        <div className="nl-panel">
          <div className="nl-panel-body">
            <Skeleton active paragraph={{ rows: 10 }} />
          </div>
        </div>
      </div>
    )
  }

  const statusText = saving ? '保存中…' : isDirty ? '未保存' : `已保存 ${lastSavedAt.format('HH:mm')}`
  const statusCls = saving ? ' is-saving' : isDirty ? ' is-dirty' : ''

  return (
    <div className="nl-editor">
      {/* 顶部操作栏 */}
      <div className="nl-subbar">
        <Tooltip title="返回列表">
          <button type="button" className="nl-icon-btn" aria-label="返回列表" onClick={handleBack}>
            <ArrowLeftOutlined />
          </button>
        </Tooltip>
        <Input
          variant="borderless"
          className="nl-title-input"
          placeholder="请输入标题"
          value={currentNote.title}
          maxLength={100}
          style={{ flex: 1, minWidth: 120 }}
          onChange={(e) => updateTitle(e.target.value)}
        />

        <div className="nl-subbar-right">
          <TreeSelect
            showSearch
            allowClear
            placeholder="所属目录"
            style={{ minWidth: 150 }}
            value={currentNote.notebook_id ?? undefined}
            onChange={(v) => updateNotebook(v == null ? null : Number(v))}
            treeData={toTreeData(tree)}
            treeDefaultExpandAll
          />
          <span className="nl-subbar-divider" aria-hidden="true" />
          <Tooltip title="开启后笔记进入 AI 知识库索引（后续版本生效）">
            <span className={`nl-knowledge-toggle${currentNote.is_knowledge ? ' is-on' : ''}`}>
              <RobotOutlined />
              知识库
              <Switch size="small" checked={currentNote.is_knowledge} onChange={updateKnowledge} />
            </span>
          </Tooltip>
          <span className="nl-subbar-divider" aria-hidden="true" />
          <Button
            type="text"
            icon={showPreview ? <EditOutlined /> : <EyeOutlined />}
            onClick={() => setShowPreview((v) => !v)}
          >
            {showPreview ? '仅编辑' : '分屏预览'}
          </Button>
          <span className={`nl-status${statusCls}`} role="status" aria-live="polite">
            <span className="nl-status-dot" />
            {statusText}
          </span>
          <Button type="primary" icon={<SaveOutlined />} loading={saving} onClick={() => save(true)}>
            保存
          </Button>
        </div>
      </div>

      {/* 编辑区 + 预览区 */}
      <div className="nl-editor-body">
        <section className="nl-pane" aria-label="编辑区">
          <div className="nl-pane-head">
            <span>编辑</span>
            <span style={{ textTransform: 'none', letterSpacing: 0, fontWeight: 500 }}>Markdown</span>
          </div>
          <div className="nl-pane-body" style={{ overflow: 'hidden' }}>
            <MarkdownEditor
              value={currentNote.content}
              onChange={updateContent}
              placeholder="使用 Markdown 记录你的想法..."
            />
          </div>
        </section>
        {showPreview && (
          <section className="nl-pane is-preview" aria-label="预览区">
            <div className="nl-pane-head">
              <span>预览</span>
              <span style={{ textTransform: 'none', letterSpacing: 0, fontWeight: 500 }}>实时渲染</span>
            </div>
            <div className="nl-pane-body">
              <MarkdownPreview content={currentNote.content} />
            </div>
          </section>
        )}
      </div>
    </div>
  )
}
