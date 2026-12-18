import type { LinkLifecycleStatus, ShortLink } from '../api/types'

const STATUS_LABEL: Record<LinkLifecycleStatus, string> = {
  active: '有效',
  expired: '已过期',
  disabled: '已禁用',
}

export function linkStatusLabel(link: ShortLink): string {
  if (link.status === 'active' && link.expires_at) {
    const exp = new Date(link.expires_at).getTime()
    if (!Number.isNaN(exp) && exp < Date.now()) {
      return STATUS_LABEL.expired
    }
  }
  return STATUS_LABEL[link.status] ?? link.status
}

export function shortLinkUrl(shortPath: string): string {
  const base = window.location.origin
  const path = shortPath.startsWith('/') ? shortPath : `/${shortPath}`
  return `${base}${path}`
}