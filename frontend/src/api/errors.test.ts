import { describe, expect, it } from 'vitest'
import { formatApiError, isApiErrorCode } from './errors'

describe('formatApiError', () => {
  it('maps known error codes when message missing', () => {
    expect(formatApiError({ error: 'email_reserved', message: '' }, 409)).toBe(
      '该邮箱已被保留，无法注册',
    )
    expect(formatApiError({ error: 'slug_taken', message: '' }, 409)).toContain('占用')
  })

  it('prefers server message', () => {
    expect(
      formatApiError({ error: 'slug_taken', message: '自定义说明' }, 409),
    ).toBe('自定义说明')
  })
})

describe('isApiErrorCode', () => {
  it('matches error code', () => {
    expect(isApiErrorCode('email_reserved', 'email_reserved')).toBe(true)
    expect(isApiErrorCode('other', 'email_reserved')).toBe(false)
  })
})