import { lazy, Suspense } from 'react'
import { createBrowserRouter, Navigate } from 'react-router-dom'
import AuthGuard from '@/components/AuthGuard'
import PageLoading from '@/components/PageLoading'

const Login = lazy(() => import('@/pages/Login'))
const Register = lazy(() => import('@/pages/Register'))
const NoteList = lazy(() => import('@/pages/NoteList'))
const NoteEditor = lazy(() => import('@/pages/NoteEditor'))
const NoteDetail = lazy(() => import('@/pages/NoteDetail'))
const Trash = lazy(() => import('@/pages/Trash'))
const Settings = lazy(() => import('@/pages/Settings'))
const KnowledgePlaceholder = lazy(() => import('@/pages/KnowledgePlaceholder'))
const NotFound = lazy(() => import('@/pages/NotFound'))

export const router = createBrowserRouter([
  {
    path: '/login',
    element: (
      <Suspense fallback={<PageLoading />}>
        <Login />
      </Suspense>
    ),
  },
  {
    path: '/register',
    element: (
      <Suspense fallback={<PageLoading />}>
        <Register />
      </Suspense>
    ),
  },
  {
    path: '/',
    element: <AuthGuard />,
    children: [
      { index: true, element: <Navigate to="/notes" replace /> },
      {
        path: 'notes',
        element: (
          <Suspense fallback={<PageLoading />}>
            <NoteList />
          </Suspense>
        ),
      },
      {
        path: 'notes/new',
        element: (
          <Suspense fallback={<PageLoading />}>
            <NoteEditor />
          </Suspense>
        ),
      },
      {
        path: 'notes/:id',
        element: (
          <Suspense fallback={<PageLoading />}>
            <NoteDetail />
          </Suspense>
        ),
      },
      {
        path: 'notes/:id/edit',
        element: (
          <Suspense fallback={<PageLoading />}>
            <NoteEditor />
          </Suspense>
        ),
      },
      {
        path: 'trash',
        element: (
          <Suspense fallback={<PageLoading />}>
            <Trash />
          </Suspense>
        ),
      },
      {
        path: 'settings',
        element: (
          <Suspense fallback={<PageLoading />}>
            <Settings />
          </Suspense>
        ),
      },
      {
        path: 'knowledge/search',
        element: (
          <Suspense fallback={<PageLoading />}>
            <KnowledgePlaceholder feature="语义搜索" />
          </Suspense>
        ),
      },
      {
        path: 'knowledge/stats',
        element: (
          <Suspense fallback={<PageLoading />}>
            <KnowledgePlaceholder feature="知识库概览" />
          </Suspense>
        ),
      },
    ],
  },
  {
    path: '*',
    element: (
      <Suspense fallback={<PageLoading />}>
        <NotFound />
      </Suspense>
    ),
  },
])
