import type { ApiErrorBody, ApiErrorCode } from './types'

const FALLBACK_MESSAGES: Record<string, string> = {
  email_reserved: '该邮箱已被保留，无法注册',
  slug_taken: '短链别名已被占用，请换一个',
  slug_reserved: '该路径为系统保留，请换一个别名',
  invalid_url: '原始 URL 无效，请检查格式',
  invalid_slug: '别名格式无效（4–32 位，字母、数字、连字符、下划线）',
  invalid_expiry: '过期时间无效',
  unauthorized: '请先登录',
  forbidden: '没有权限执行此操作',
}

export function formatApiError(body: ApiErrorBody | undefined, status: number): string {
  if (body?.message) {
    return body.message
  }
  const code = body?.error
  if (code && FALLBACK_MESSAGES[code]) {
    return FALLBACK_MESSAGES[code]
  }
  if (status === 401) return FALLBACK_MESSAGES.unauthorized
  if (status === 403) return FALLBACK_MESSAGES.forbidden
  return '请求失败，请稍后重试'
}

export function isApiErrorCode(code: string | undefined, expected: ApiErrorCode): boolean {
  return code === expected
}