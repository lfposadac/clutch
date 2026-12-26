import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { beforeAll, describe, expect, it } from 'vitest'
import { initSync } from './wasm/bracket_wasm.js'
import { DEMO_EMAIL, DEMO_PASSWORD, demoFetch } from './server'

beforeAll(() => {
  initSync({ module: readFileSync(join(__dirname, 'wasm/bracket_wasm_bg.wasm')) })
})

const base = 'https://demo.example'
let token = ''

async function call<T = unknown>(method: string, path: string, body?: unknown, auth = token) {
  const res = await demoFetch(
    new Request(base + path, {
      method,
      headers: { 'Content-Type': 'application/json', ...(auth ? { Authorization: `Bearer ${auth}` } : {}) },
      body: body === undefined ? undefined : JSON.stringify(body),
    }),
  )
  const data = res.status === 204 ? null : await res.json()
  return { status: res.status, data: data as T }
}

type Org = { id: string; name: string; role: string }
type T = { id: string; name: string; status: string; format: string }
type M = { id: string; status: string; players: { user_id?: string; handle?: string; empty: boolean }[]; winner_id?: string }

describe('la API de la demo', () => {
  it('entra con la cuenta demo y rechaza otra contraseña', async () => {
    expect((await call('POST', '/v1/auth/login', { email: DEMO_EMAIL, password: 'no-es-esta' }, '')).status).toBe(401)
    const s = await call<{ access_token: string }>('POST', '/v1/auth/login', { email: DEMO_EMAIL, password: DEMO_PASSWORD }, '')
    expect(s.status).toBe(200)
    token = s.data.access_token
    expect((await call('GET', '/v1/orgs', undefined, '')).status).toBe(401)
  })

  it('trae los torneos de ejemplo en sus estados', async () => {
    const orgs = (await call<Org[]>('GET', '/v1/orgs')).data
    const liga = orgs.find((o) => o.name === 'Liga Andina')!
    expect(liga.role).toBe('owner')
    const ts = (await call<T[]>('GET', `/v1/orgs/${liga.id}/tournaments`)).data
    const by = Object.fromEntries(ts.map((t) => [t.name, t.status]))
    expect(by['Copa Valorant Medellín']).toBe('in_progress')
    expect(by['Liga EA FC Bogotá']).toBe('in_progress')
    expect(by['CS2 Duelos de Navidad']).toBe('completed')
    expect(by['Rocket League LATAM Open']).toBe('check_in')

    const valorant = ts.find((t) => t.name === 'Copa Valorant Medellín')!
    const ms = (await call<M[]>('GET', `/v1/tournaments/${valorant.id}/matches`)).data
    expect(ms.map((m) => m.status).sort()).toEqual(['completed', 'completed', 'completed', 'completed', 'completed', 'disputed', 'pending'])

    const fc = ts.find((t) => t.format === 'round_robin')!
    const table = (await call<{ rank: number; points: number }[]>('GET', `/v1/tournaments/${fc.id}/standings`)).data
    expect(table).toHaveLength(6)
    expect(table[0]!.points).toBeGreaterThanOrEqual(table[5]!.points)
  })

  it('arranca un torneo con el motor real y lo juega hasta el final', async () => {
    const liga = (await call<Org[]>('GET', '/v1/orgs')).data.find((o) => o.name === 'Liga Andina')!
    const rl = (await call<T[]>('GET', `/v1/orgs/${liga.id}/tournaments`)).data.find((t) => t.format === 'double_elimination')!
    expect((await call<T>('POST', `/v1/tournaments/${rl.id}/start`)).data.status).toBe('in_progress')

    for (let guard = 0; guard < 40; guard++) {
      const ms = (await call<M[]>('GET', `/v1/tournaments/${rl.id}/matches`)).data
      const next = ms.find((m) => m.status === 'ready')
      if (!next) break
      expect((await call('POST', `/v1/matches/${next.id}/resolve`, { score_a: 3, score_b: 1 })).status).toBe(200)
    }
    const done = (await call<T>('GET', `/v1/tournaments/${rl.id}`)).data
    expect(done.status).toBe('completed')
    // 6 jugadores con check-in: el séptimo inscrito queda fuera.
    const ms = (await call<M[]>('GET', `/v1/tournaments/${rl.id}/matches`)).data
    const players = new Set(ms.flatMap((m) => m.players.map((p) => p.user_id).filter(Boolean)))
    expect(players.size).toBe(6)
  })

  it('aplica las reglas: sin empates en eliminación y roles por organización', async () => {
    const orgs = (await call<Org[]>('GET', '/v1/orgs')).data
    const liga = orgs.find((o) => o.name === 'Liga Andina')!
    const caribe = orgs.find((o) => o.name === 'Copa Caribe')!
    const valorant = (await call<T[]>('GET', `/v1/orgs/${liga.id}/tournaments`)).data.find((t) => t.name.startsWith('Copa Valorant'))!
    const disputed = (await call<M[]>('GET', `/v1/tournaments/${valorant.id}/matches`)).data.find((m) => m.status === 'disputed')!
    const tie = await call<{ errors: { field: string }[] }>('POST', `/v1/matches/${disputed.id}/resolve`, { score_a: 1, score_b: 1 })
    expect(tie.status).toBe(400)
    expect(tie.data.errors[0]!.field).toBe('score')
    const resolved = await call<{ resolution: { handle: string } | null }>('POST', `/v1/matches/${disputed.id}/resolve`, { score_a: 2, score_b: 1 })
    expect(resolved.status).toBe(200)
    expect(resolved.data.resolution?.handle).toBe('demo_org')

    // En Copa Caribe la cuenta demo es staff: no administra webhooks.
    expect((await call('GET', `/v1/orgs/${caribe.id}/webhooks`)).status).toBe(403)
    // Un webhook a una dirección interna no se acepta.
    for (const url of ['http://bot.example/x', 'https://127.0.0.1/x', 'https://localhost/x']) {
      expect((await call('POST', `/v1/orgs/${liga.id}/webhooks`, { url, events: ['match.completed'] })).status).toBe(400)
    }
  })

  it('una cuenta nueva no ve las organizaciones ni los borradores de otros', async () => {
    const s = await call<{ access_token: string }>('POST', '/v1/auth/register', { email: 'nueva@ejemplo.example', handle: 'nueva', password: 'una-clave-larga' }, '')
    expect(s.status).toBe(201)
    const other = s.data.access_token
    const liga = (await call<Org[]>('GET', '/v1/orgs')).data.find((o) => o.name === 'Liga Andina')!
    const draft = (await call<T[]>('GET', `/v1/orgs/${liga.id}/tournaments`)).data.find((t) => t.status === 'draft')!
    expect((await call('GET', '/v1/orgs', undefined, other)).data).toEqual([])
    expect((await call('GET', `/v1/orgs/${liga.id}/tournaments`, undefined, other)).status).toBe(404)
    expect((await call('GET', `/v1/tournaments/${draft.id}`, undefined, other)).status).toBe(404)
  })
})
