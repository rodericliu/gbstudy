import { describe, expect, it, vi } from 'vitest'
import { last30DaysShanghai, normalizeDailyStats } from './stats'

describe('normalizeDailyStats', () => {
  it('fills missing days with zero for last 30 Shanghai calendar days', () => {
    const expected = last30DaysShanghai()
    const partial = [
      { date: expected[expected.length - 3], clicks: 2 },
      { date: expected[expected.length - 1], clicks: 9 },
    ]
    const result = normalizeDailyStats(partial)
    expect(result).toHaveLength(30)
    expect(result[0].clicks).toBe(0)
    expect(result[result.length - 1].clicks).toBe(9)
    expect(result[result.length - 3].clicks).toBe(2)
  })

  it('uses backend data as-is when full 30-day range is present', () => {
    const full = last30DaysShanghai().map((date, i) => ({ date, clicks: i }))
    const result = normalizeDailyStats(full)
    expect(result).toEqual(full)
  })
})

describe('last30DaysShanghai', () => {
  it('returns 30 ISO dates', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-18T12:00:00+08:00'))
    const days = last30DaysShanghai()
    expect(days).toHaveLength(30)
    expect(days[29]).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    vi.useRealTimers()
  })
})