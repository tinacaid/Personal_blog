const API_BASE = ((import.meta.env.VITE_API_BASE_URL as string | undefined) || 'http://43.136.42.104:9881/api').replace(/\/$/, '')
const TOKEN_KEY = 'mei-blog-admin-token'

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export const getToken = () => localStorage.getItem(TOKEN_KEY) ?? ''

export const setToken = (token: string | null) => {
  if (token) localStorage.setItem(TOKEN_KEY, token)
  else localStorage.removeItem(TOKEN_KEY)
}

interface RequestOptions {
  method?: string
  body?: unknown
  formData?: FormData
}

interface ApiEnvelope<T> {
  code: number
  message: string
  data: T
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {}
  let body: BodyInit | undefined

  if (options.formData) {
    body = options.formData
  } else if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    body = JSON.stringify(options.body)
  }

  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`

  let response: Response
  try {
    response = await fetch(`${API_BASE}${path}`, {
      method: options.method ?? 'GET',
      headers,
      body,
    })
  } catch {
    throw new ApiError('无法连接后端服务，请确认后端已启动', 0)
  }

  let payload: ApiEnvelope<T> | null = null
  try {
    payload = await response.json()
  } catch {
    payload = null
  }

  if (!response.ok || !payload || payload.code !== 0) {
    if (response.status === 401) setToken(null)
    throw new ApiError(payload?.message || `请求失败 (${response.status})`, response.status)
  }

  return payload.data
}

export async function uploadImage(file: Blob, dir: string): Promise<string> {
  const form = new FormData()
  const filename = file instanceof File && file.name ? file.name : `${dir}-${Date.now()}.png`
  form.append('file', file, filename)
  form.append('dir', dir)
  const data = await request<{ url: string }>('/admin/upload', { method: 'POST', formData: form })
  return data.url
}
