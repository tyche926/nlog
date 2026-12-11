import { create } from 'zustand'

export interface EditorNote {
  id?: number
  title: string
  content: string
  notebook_id: number | null
  is_knowledge: boolean
  version: number
}

interface NoteState {
  currentNote: EditorNote | null
  isDirty: boolean
  setCurrentNote: (note: EditorNote) => void
  updateTitle: (title: string) => void
  updateContent: (content: string) => void
  updateNotebook: (notebookId: number | null) => void
  updateKnowledge: (enabled: boolean) => void
  markClean: () => void
  resetNote: () => void
}

export const useNoteStore = create<NoteState>((set) => ({
  currentNote: null,
  isDirty: false,
  setCurrentNote: (note) => set({ currentNote: note, isDirty: false }),
  updateTitle: (title) =>
    set((s) => (s.currentNote ? { currentNote: { ...s.currentNote, title }, isDirty: true } : {})),
  updateContent: (content) =>
    set((s) => (s.currentNote ? { currentNote: { ...s.currentNote, content }, isDirty: true } : {})),
  updateNotebook: (notebookId) =>
    set((s) => (s.currentNote ? { currentNote: { ...s.currentNote, notebook_id: notebookId }, isDirty: true } : {})),
  updateKnowledge: (enabled) =>
    set((s) => (s.currentNote ? { currentNote: { ...s.currentNote, is_knowledge: enabled }, isDirty: true } : {})),
  markClean: () => set({ isDirty: false }),
  resetNote: () => set({ currentNote: null, isDirty: false }),
}))
