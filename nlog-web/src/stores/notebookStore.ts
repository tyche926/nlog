import { create } from 'zustand'
import { apiGet } from '@/api/client'
import type { NotebookNode } from '@/types/api'

interface NotebookState {
  tree: NotebookNode[]
  selectedId: number | null // null = 全部笔记
  expandedIds: number[]
  loading: boolean
  loadTree: () => Promise<void>
  setTree: (tree: NotebookNode[]) => void
  setSelectedId: (id: number | null) => void
  setExpandedIds: (ids: number[]) => void
  toggleExpand: (id: number) => void
  setLoading: (loading: boolean) => void
  reset: () => void
}

export const useNotebookStore = create<NotebookState>((set) => ({
  tree: [],
  selectedId: null,
  expandedIds: [],
  loading: false,
  loadTree: async () => {
    set({ loading: true })
    try {
      const data = await apiGet<NotebookNode[]>('/notebooks')
      set({ tree: data || [] })
    } finally {
      set({ loading: false })
    }
  },
  setTree: (tree) => set({ tree }),
  setSelectedId: (id) => set({ selectedId: id }),
  setExpandedIds: (ids) => set({ expandedIds: ids }),
  toggleExpand: (id) =>
    set((s) => ({
      expandedIds: s.expandedIds.includes(id)
        ? s.expandedIds.filter((v) => v !== id)
        : [...s.expandedIds, id],
    })),
  setLoading: (loading) => set({ loading }),
  reset: () => set({ tree: [], selectedId: null, expandedIds: [] }),
}))
