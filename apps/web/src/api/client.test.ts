import { beforeEach, describe, expect, it, vi } from 'vitest'
import { clearSession, setSession } from './session'
import { api } from './client'
import { unwrap } from './unwrap'
import { ApiError } from './problem'

const json = (status: number, body: unknown, type = 'application/json') =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': type } })

const fresh = (n: number) => ({
  access_token: `a${n}`,
  refresh_token: `r${n}`,
  expires_at: new Date(Date.now() + 15 * 60_000).toISOString(),
  token_type: 'Bearer',
})

describe('api client', () => {
  beforeEach(() => clearSession())

  it('renews on 401 and retries once with the same body', async () => {
    setSession(fresh(1))
    const seen: { url: string; auth: string | null; body: string }[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: Request | string, init?: RequestInit) => {
        const req = input instanceof Request ? input : new Request(input, init)
        seen.push({ url: new URL(req.url).pathname, auth: req.headers.get('Authorization'), body: await req.text() })
        if (req.url.endsWith('/v1/auth/refresh')) return json(200, fresh(2))
        return req.headers.get('Authorization') === 'Bearer a2'
          ? json(201, { id: 'o1', name: 'Liga', slug: 'liga', role: 'owner', created_at: '2026-12-23T00:00:00Z' })
          : json(401, { type: 'about:blank', title: 'Sesión vencida', status: 401 }, 'application/problem+json')
      }),
    )
    const org = await unwrap(api.POST('/v1/orgs', { body: { name: 'Liga' } }))
    expect(org.id).toBe('o1')
    expect(seen.map((s) => s.url)).toEqual(['/v1/orgs', '/v1/auth/refresh', '/v1/orgs'])
    expect(seen[0]?.auth).toBe('Bearer a1')
    expect(seen[2]).toMatchObject({ auth: 'Bearer a2', body: '{"name":"Liga"}' })
    expect(seen[1]?.body).toBe('{"refresh_token":"r1"}')
  })

  it('turns problem details into ApiError with field errors', async () => {
    setSession(fresh(1))
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        json(400, { type: 'about:blank', title: 'Datos inválidos', status: 400, errors: [{ field: 'name', message: 'muy corto' }] },
          'application/problem+json'),
      ),
    )
    const err = await unwrap(api.POST('/v1/orgs', { body: { name: 'x' } })).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).status).toBe(400)
    expect((err as ApiError).fields).toEqual({ name: 'muy corto' })
  })

  it('sends the interface language', async () => {
    setSession(fresh(1))
    const f = vi.fn<(r: Request) => Promise<Response>>(async () => json(200, []))
    vi.stubGlobal('fetch', f)
    await api.GET('/v1/orgs')
    expect(f.mock.calls[0]?.[0].headers.get('Accept-Language')).toMatch(/^(es|en)$/)
  })
})
