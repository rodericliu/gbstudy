import { formatApiError } from './errors'
import { mapLink, mapStats } from './mappers'
import type {
  ApiErrorBody,
  CreateLinkRequest,
  DailyClickStat,
  LinkStatsResponse,
  LinksListResponse,
  ShortLink,
  ShortLinkRaw,
  StatsResponseRaw,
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

  async createLink(body: CreateLinkRequest): Promise<ShortLink> {
    const raw = await request<ShortLinkRaw>('/api/links', {
      method: 'POST',
      body: JSON.stringify(body),
    })
    return mapLink(raw)
  },

  async listMyLinks(): Promise<ShortLink[]> {
    const raw = await request<LinksListResponse | ShortLinkRaw[]>('/api/links')
    const items = Array.isArray(raw) ? raw : (raw?.links ?? [])
    return items.map(mapLink)
  },

  deleteLink(id: string): Promise<void> {
    return request<void>(`/api/links/${id}`, { method: 'DELETE' })
  },

  async linkStats(id: string): Promise<LinkStatsResponse> {
    const raw = await request<StatsResponseRaw | { daily: DailyClickStat[] }>(
      `/api/links/${id}/stats`,
    )
    if (raw && 'daily' in raw && Array.isArray(raw.daily)) {
      return { daily: raw.daily }
    }
    const daily = mapStats(raw as StatsResponseRaw)
    return { daily }
  },

  async adminListLinks(): Promise<ShortLink[]> {
    const raw = await request<LinksListResponse | ShortLinkRaw[]>('/api/admin/links')
    const items = Array.isArray(raw) ? raw : (raw?.links ?? [])
    return items.map(mapLink)
  },

  async adminDisableLink(id: string): Promise<ShortLink> {
    const raw = await request<ShortLinkRaw>(`/api/admin/links/${id}/disable`, { method: 'POST' })
    return mapLink(raw)
  },

  async adminEnableLink(id: string): Promise<ShortLink> {
    const raw = await request<ShortLinkRaw>(`/api/admin/links/${id}/enable`, { method: 'POST' })
    return mapLink(raw)
  },
}