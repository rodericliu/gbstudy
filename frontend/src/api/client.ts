import { formatApiError } from './errors'
import type {
  ApiErrorBody,
  CreateLinkRequest,
  LinkStatsResponse,
  ShortLink,
  User,
} from './types'

export class ApiClientError extends Error {
  readonly status: number
  readonly code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.name = 'ApiClientError'
    this.status = status
    this.code = code
  }
}

async function parseJson<T>(res: Response): Promise<T | undefined> {
  const text = await res.text()
  if (!text) return undefined
  try {
    return JSON.parse(text) as T
  } catch {
    return undefined
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
    ...init,
  })

  if (!res.ok) {
    const body = await parseJson<ApiErrorBody>(res)
    throw new ApiClientError(formatApiError(body, res.status), res.status, body?.error)
  }

  if (res.status === 204) {
    return undefined as T
  }

  const data = await parseJson<T>(res)
  return data as T
}

export const api = {
  register(email: string, password: string): Promise<User> {
    return request<User>('/api/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    })
  },

  login(email: string, password: string): Promise<User> {
    return request<User>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    })
  },

  logout(): Promise<void> {
    return request<void>('/api/auth/logout', { method: 'POST' })
  },

  me(): Promise<User> {
    return request<User>('/api/auth/me')
  },

  createLink(body: CreateLinkRequest): Promise<ShortLink> {
    return request<ShortLink>('/api/links', {
      method: 'POST',
      body: JSON.stringify(body),
    })
  },

  listMyLinks(): Promise<ShortLink[]> {
    return request<ShortLink[]>('/api/links')
  },

  deleteLink(id: string): Promise<void> {
    return request<void>(`/api/links/${id}`, { method: 'DELETE' })
  },

  linkStats(id: string): Promise<LinkStatsResponse> {
    return request<LinkStatsResponse>(`/api/links/${id}/stats`)
  },

  adminListLinks(): Promise<ShortLink[]> {
    return request<ShortLink[]>('/api/admin/links')
  },

  adminDisableLink(id: string): Promise<ShortLink> {
    return request<ShortLink>(`/api/admin/links/${id}/disable`, { method: 'POST' })
  },

  adminEnableLink(id: string): Promise<ShortLink> {
    return request<ShortLink>(`/api/admin/links/${id}/enable`, { method: 'POST' })
  },
}