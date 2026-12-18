import type { DailyClickStat } from '../api/types'

const TZ = 'Asia/Shanghai'
const DAYS = 30

function formatDateInShanghai(date: Date): string {
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone: TZ,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(date)
  const y = parts.find((p) => p.type === 'year')?.value
  const m = parts.find((p) => p.type === 'month')?.value
  const d = parts.find((p) => p.type === 'day')?.value
  return `${y}-${m}-${d}`
}

/** 生成最近 30 个日历日（含今天），Asia/Shanghai，升序 */
export function last30DaysShanghai(): string[] {
  const result: string[] = []
  const now = new Date()
  for (let i = DAYS - 1; i >= 0; i--) {
    const d = new Date(now.getTime() - i * 24 * 60 * 60 * 1000)
    result.push(formatDateInShanghai(d))
  }
  return result
}

/**
 * 若后端已返回完整 30 天数据则原样使用；否则按 Shanghai 日历补 0。
 */
export function normalizeDailyStats(daily: DailyClickStat[] | undefined): DailyClickStat[] {
  const expected = last30DaysShanghai()
  if (!daily?.length) {
    return expected.map((date) => ({ date, clicks: 0 }))
  }

  const byDate = new Map(daily.map((row) => [row.date, row.clicks]))
  const hasFullRange = expected.every((d) => byDate.has(d)) && daily.length >= expected.length

  if (hasFullRange && daily.length === expected.length) {
    return expected.map((date) => ({ date, clicks: byDate.get(date) ?? 0 }))
  }

  return expected.map((date) => ({
    date,
    clicks: byDate.get(date) ?? 0,
  }))
}