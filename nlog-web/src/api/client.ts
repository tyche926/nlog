import axios, { AxiosError, type AxiosRequestConfig, type AxiosResponse } from 'axios'
import { message } from '@/components/AntdGlobal'
import { useAuthStore } from '@/stores/authStore'
import type { ApiResp } from '@/types/api'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1'

/** 业务/HTTP 错误，携带后端错误码与 request_id */
export class ApiError extends Error {
  code: number
  status?: number
  requestId?: string

  constructor(code: number, msg: string, status?: number, requestId?: string) {
    super(msg)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.requestId = requestId
  }
}

type RetryConfig = AxiosRequestConfig & { _retry?: boolean }

const client = axios.create({
  baseURL: BASE_URL,
  timeout: 30000,
})

client.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

/* ---------------- Token 刷新 ---------------- */

let refreshingPromise: Promise<string | null> | null = null

async function doRefresh(): Promise<string | null> {
  const { refreshToken, setAuth } = useAuthStore.getState()
  if (!refreshToken) return null
  try {
    const resp = await axios.post<ApiResp<{
      user: { id: number; nickname: string; email: string }
      token: { access_token: string; refresh_token: string; expires_in: number }
    }>>(`${BASE_URL}/auth/refresh`, { refresh_token: refreshToken })
    const data = resp.data?.data
    if (!data?.token?.access_token) return null
    setAuth(data.token.access_token, data.token.refresh_token, data.user)
    return data.token.access_token
  } catch {
    return null
  }
}

function redirectToLogin() {
  useAuthStore.getState().clearAuth()
  if (!window.location.pathname.startsWith('/login')) {
    const redirect = encodeURIComponent(window.location.pathname + window.location.search)
    window.location.href = `/login?redirect=${redirect}`
  }
}

/* ---------------- 响应拦截 ---------------- */

client.interceptors.response.use(
  (response: AxiosResponse) => {
    // 文件流（blob）不做 code 解包，交由调用方处理
    if (response.config.responseType === 'blob') return response
    const body = response.data as ApiResp | undefined
    if (body && typeof body === 'object' && 'code' in body) {
      if (body.code !== 0) {
        return Promise.reject(new ApiError(body.code, body.msg || '请求失败', response.status, body.request_id))
      }
    }
    return response
  },
  async (error: AxiosError<ApiResp>) => {
    const config = error.config as RetryConfig | undefined
    const status = error.response?.status

    // 401：尝试刷新 Token 后重放一次（登录/刷新接口本身除外）
    if (status === 401 && config && !config._retry && !config.url?.includes('/auth/')) {
      config._retry = true
      refreshingPromise = refreshingPromise || doRefresh()
      const newToken = await refreshingPromise.finally(() => {
        refreshingPromise = null
      })
      if (newToken) {
        config.headers = { ...config.headers, Authorization: `Bearer ${newToken}` }
        return client.request(config)
      }
      redirectToLogin()
      return Promise.reject(new ApiError(401, '登录已失效，请重新登录', 401))
    }

    const body = error.response?.data
    const apiError =
      body && typeof body === 'object' && 'msg' in body
        ? new ApiError((body as ApiResp).code ?? status ?? -1, (body as ApiResp).msg || error.message, status, (body as ApiResp).request_id)
        : new ApiError(status ?? -1, status ? `请求失败（${status}）` : '网络连接失败，请检查网络', status)

    // 409（乐观锁冲突）由页面自行处理；其余统一 toast
    if (status !== 409) {
      message.error(apiError.message)
    }
    return Promise.reject(apiError)
  },
)

/* ---------------- 便捷请求方法 ---------------- */

export async function apiGet<T>(url: string, params?: object, config?: AxiosRequestConfig): Promise<T> {
  const resp = await client.get<ApiResp<T>>(url, { params, ...config })
  return resp.data.data
}

export async function apiPost<T>(url: string, data?: object, config?: AxiosRequestConfig): Promise<T> {
  const resp = await client.post<ApiResp<T>>(url, data, config)
  return resp.data.data
}

export async function apiPut<T>(url: string, data?: object, config?: AxiosRequestConfig): Promise<T> {
  const resp = await client.put<ApiResp<T>>(url, data, config)
  return resp.data.data
}

export async function apiDelete<T>(url: string, data?: object, config?: AxiosRequestConfig): Promise<T> {
  const resp = await client.delete<ApiResp<T>>(url, { data, ...config })
  return resp.data.data
}

export async function apiPostForm<T>(url: string, form: FormData): Promise<T> {
  const resp = await client.post<ApiResp<T>>(url, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return resp.data.data
}

function filenameFromDisposition(disposition: unknown): string {
  if (typeof disposition !== 'string') return 'download'
  // RFC 5987: filename*=UTF-8''xxx.xlsx 优先
  const star = /filename\*=(?:UTF-8'')?([^;]+)/i.exec(disposition)
  if (star) {
    try {
      return decodeURIComponent(star[1].replace(/["']/g, '').trim())
    } catch {
      /* fallthrough */
    }
  }
  const plain = /filename="?([^";]+)"?/i.exec(disposition)
  return plain ? plain[1] : 'download'
}

/** GET 文件流下载（自动携带 Authorization，解析 Content-Disposition 文件名） */
export async function apiDownload(url: string, params?: object): Promise<{ blob: Blob; filename: string }> {
  const resp = await client.get(url, { params, responseType: 'blob' })
  return {
    blob: resp.data as Blob,
    filename: filenameFromDisposition(resp.headers['content-disposition']),
  }
}

export default client
