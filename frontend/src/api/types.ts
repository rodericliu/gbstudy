/**
 * 与后端 `backend/API.md`（cursor/shortlink-backend-12e5）对齐的类型。
 * 见 frontend/README.md
 */

export type ApiErrorCode =
  | 'email_reserved'
  | 'slug_taken'
  | 'slug_reserved'
  | 'invalid_url'
  | 'invalid_slug'
  | 'invalid_expiry'
  | 'unauthorized'
  | 'forbidden'
  | string

export interface ApiErrorBody {
  error: ApiErrorCode
  message: string
}

/** GET /api/auth/me — 后端仅返回 email、is_admin */
export interface User {
  email: string
  is_admin: boolean
}

export type LinkLifecycleStatus = 'active' | 'expired' | 'disabled'

/** 后端 link.APIItem；short_path 由前端用 `/${slug}` 推导（契约未包含 short_path） */
export interface ShortLinkRaw {
  id: number
  slug: string
  original_url: string
  status: LinkLifecycleStatus
  expires_at: string | null
  created_at: string
  updated_at?: string
  disabled_at?: string | null
}

/** 前端展示用（id 字符串化，补全 short_path） */
export interface ShortLink {
  id: string
  original_url: string
  short_path: string
  slug: string
  status: LinkLifecycleStatus
  expires_at: string | null
  created_at: string
  updated_at?: string
}

export interface CreateLinkRequest {
  url: string
  slug?: string
  expires_at?: string | null
}

export interface DailyClickStat {
  date: string
  clicks: number
}

/** 后端 stats：`{ days: [{ date, count }] }`，已由 client 映射为 daily */
export interface LinkStatsResponse {
  daily: DailyClickStat[]
}

export interface LinksListResponse {
  links: ShortLinkRaw[]
}

export interface StatsResponseRaw {
  days: Array<{ date: string; count: number }>
}