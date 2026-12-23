import { beforeEach, describe, expect, it, vi } from 'vitest'
import { accessToken, clearSession, hasSession, refreshToken, renew, setSession } from './session'

const session = (n: number, minutes = 15) => ({
  access_token: `a${n}`,
  refresh_token: `r${n}`,
  expires_at: new Date(Date.now() + minutes * 60_000).toISOString(),
})

describe('session', () => {
  beforeEach(() => clearSession())

  it('keeps the access token in memory only', () => {
    setSession(session(1))
    expect(accessToken()).toBe('a1')
    expect(refreshToken()).toBe('r1')
    expect(JSON.stringify(sessionStorage)).not.toContain('a1')
  })

  it('treats a token about to expire as expired', () => {
    setSession(session(1, 0.25))
    expect(accessToken()).toBeNull()
    expect(hasSession()).toBe(true)
  })

  it('sends a single refresh for concurrent renewals', async () => {
    setSession(session(1, 0))
    const doRefresh = vi.fn(async () => {
      await new Promise((r) => setTimeout(r, 10))
      return session(2)
    })
    const tokens = await Promise.all(Array.from({ length: 10 }, () => renew(doRefresh)))
    expect(doRefresh).toHaveBeenCalledTimes(1)
    expect(doRefresh).toHaveBeenCalledWith('r1')
    expect(new Set(tokens)).toEqual(new Set(['a2']))
    expect(refreshToken()).toBe('r2')
  })

  it('signs out when the refresh is rejected', async () => {
    setSession(session(1, 0))
    expect(await renew(async () => null)).toBeNull()
    expect(hasSession()).toBe(false)
  })

  it('does not call the API without a refresh token', async () => {
    const doRefresh = vi.fn()
    expect(await renew(doRefresh)).toBeNull()
    expect(doRefresh).not.toHaveBeenCalled()
  })
})
