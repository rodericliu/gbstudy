import type { DailyClickStat, ShortLink, ShortLinkRaw, StatsResponseRaw } from './types'

export function mapLink(raw: ShortLinkRaw): ShortLink {
  return {
    id: String(raw.id),
    slug: raw.slug,
    original_url: raw.original_url,
    short_path: `/${raw.slug}`,
    status: raw.status,
    expires_at: raw.expires_at,
    created_at: raw.created_at,
    updated_at: raw.updated_at,
  }
}

export function mapStats(raw: StatsResponseRaw): DailyClickStat[] {
  return (raw.days ?? []).map((d) => ({
    date: d.date,
    clicks: d.count,
  }))
}