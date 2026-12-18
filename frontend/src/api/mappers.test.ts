import { describe, expect, it } from 'vitest'
import { mapLink, mapStats } from './mappers'

describe('mapLink', () => {
  it('stringifies id and builds short_path from slug', () => {
    const link = mapLink({
      id: 42,
      slug: 'Ab12-cD',
      original_url: 'https://x.com',
      status: 'active',
      expires_at: null,
      created_at: '2026-01-01T00:00:00Z',
    })
    expect(link.id).toBe('42')
    expect(link.short_path).toBe('/Ab12-cD')
  })
})

describe('mapStats', () => {
  it('maps count to clicks', () => {
    expect(
      mapStats({
        days: [
          { date: '2026-01-01', count: 3 },
          { date: '2026-01-02', count: 0 },
        ],
      }),
    ).toEqual([
      { date: '2026-01-01', clicks: 3 },
      { date: '2026-01-02', clicks: 0 },
    ])
  })
})