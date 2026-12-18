/**
 * API 响应字段假设（仓库当前无 feature/backend 契约，以下供前后端对齐）。
 * 详见 frontend/README.md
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

/** GET /api/auth/me */
export interface User {
  id: string
  email: string
  /** 管理员标识；后端亦可能使用 role: 'admin' | 'user' */
  is_admin: boolean
}

export type LinkLifecycleStatus = 'active' | 'expired' | 'disabled'

/** 短链条目（用户列表与管理端列表共用） */
export interface ShortLink {
  id: string
  original_url: string
  /** 后端返回的路径，如 /abc1234，前端拼当前站点 origin */
  short_path: string
  slug: string
  status: LinkLifecycleStatus
  expires_at: string | null
  created_at: string
  owner_email?: string
  click_count?: number
}

export interface CreateLinkRequest {
  original_url: string
  slug?: string
  expires_at?: string | null
}

/** GET /api/links/{id}/stats — 最近 30 天按天点击 */
export interface DailyClickStat {
  /** YYYY-MM-DD，按 Asia/Shanghai 日历日 */
  date: string
  clicks: number
}

export interface LinkStatsResponse {
  daily: DailyClickStat[]
}