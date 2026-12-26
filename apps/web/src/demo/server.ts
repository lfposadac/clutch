// API de demostración en el navegador. Responde las mismas rutas y formas que
// services/api (docs/openapi.yaml), con datos ficticios en memoria, para que la
// demo pública funcione sin servidor. Los brackets y las tablas salen del motor
// real en WebAssembly; el avance sigue las reglas de domain/bracket.go.
// Nada sale a internet: los webhooks quedan registrados pero no se envían.
import { Bracket, fromEngine, RuleError, ValidationError, type DemoMatch, type Format, type Score } from './bracket'
import { engineGenerate, engineStandings, loadEngine } from './engine'
import { seed } from './seed'

type Role = 'owner' | 'admin' | 'staff'
type TStatus = 'draft' | 'registration' | 'check_in' | 'in_progress' | 'completed' | 'cancelled'
const EVENTS = ['tournament.started', 'match.completed', 'tournament.completed'] as const
type EventType = (typeof EVENTS)[number]

export interface User {
  id: string
  email: string
  handle: string
  password: string
  created_at: string
}
export interface Org {
  id: string
  name: string
  slug: string
  created_at: string
  members: Record<string, Role>
}
export interface Tournament {
  id: string
  org_id: string
  name: string
  game: string
  format: Format
  status: TStatus
  region: string
  rules: string
  max_players: number
  starts_at: string
  created_at: string
}
export interface Registration {
  user_id: string
  checked_in: boolean
  registered_at: string
}
export interface Webhook {
  id: string
  org_id: string
  url: string
  events: EventType[]
  created_at: string
}
interface Delivery {
  id: string
  webhook_id: string
  event_id: string
  event_type: EventType
  created_at: string
}

export class Store {
  private n = 0
  users: User[] = []
  orgs: Org[] = []
  tournaments: Tournament[] = []
  registrations = new Map<string, Registration[]>()
  brackets = new Map<string, { bracket: Bracket; seeds: string[] }>()
  webhooks: Webhook[] = []
  deliveries: Delivery[] = []

  id(): string {
    this.n++
    return `00000000-0000-4000-8000-${this.n.toString(16).padStart(12, '0')}`
  }
}

// ---------- respuestas ----------

const ROLE_RANK: Record<Role, number> = { staff: 1, admin: 2, owner: 3 }

class HttpError extends Error {
  constructor(
    public status: number,
    message: string,
    public errors?: { field: string; message: string }[],
  ) {
    super(message)
  }
}
const notFound = () => new HttpError(404, 'no existe o no tienes acceso')
const forbidden = () => new HttpError(403, 'tu rol no permite esta acción')

function json(status: number, body?: unknown): Response {
  if (status === 204) return new Response(null, { status })
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

function problem(e: HttpError): Response {
  const body = { type: 'about:blank', title: e.message, status: e.status, detail: e.message, errors: e.errors }
  return new Response(JSON.stringify(body), { status: e.status, headers: { 'Content-Type': 'application/problem+json' } })
}

// ---------- la API ----------

export class DemoApi {
  constructor(private db: Store) {}

  private user(req: Request): User {
    const token = req.headers.get('Authorization')?.replace(/^Bearer /, '') ?? ''
    const [kind, id] = token.split('.')
    const u = kind === 'demo-access' ? this.db.users.find((x) => x.id === id) : undefined
    if (!u) throw new HttpError(401, 'inicia sesión')
    return u
  }

  private session(u: User) {
    return {
      access_token: `demo-access.${u.id}`,
      expires_at: new Date(Date.now() + 15 * 60_000).toISOString(),
      refresh_token: `demo-refresh.${u.id}`,
      token_type: 'Bearer',
    }
  }

  private org(id: string, u: User, min?: Role): Org {
    const o = this.db.orgs.find((x) => x.id === id)
    const role = o?.members[u.id]
    if (!o || !role) throw notFound()
    if (min && ROLE_RANK[role] < ROLE_RANK[min]) throw forbidden()
    return o
  }

  private tournament(id: string, u: User | null): Tournament {
    const t = this.db.tournaments.find((x) => x.id === id)
    if (!t) throw notFound()
    if (t.status === 'draft') {
      const o = this.db.orgs.find((x) => x.id === t.org_id)
      if (!u || !o?.members[u.id]) throw notFound()
    }
    return t
  }

  private manage(id: string, u: User): Tournament {
    const t = this.tournament(id, u)
    this.org(t.org_id, u, 'staff')
    return t
  }

  private regs(id: string) {
    let r = this.db.registrations.get(id)
    if (!r) this.db.registrations.set(id, (r = []))
    return r
  }

  private webhookOut(w: Webhook) {
    return { id: w.id, url: w.url, events: w.events, created_at: w.created_at }
  }

  private handleOf(userId: string) {
    return this.db.users.find((x) => x.id === userId)?.handle ?? ''
  }

  private tournamentOut(t: Tournament) {
    const o = this.db.orgs.find((x) => x.id === t.org_id)
    return { ...t, org_name: o?.name ?? '', registered: this.regs(t.id).length }
  }

  private matchOut(m: DemoMatch) {
    return {
      id: m.id,
      code: m.code,
      stage: m.stage,
      round: m.round,
      position: m.position,
      status: m.status || 'pending',
      bye: m.bye,
      players: m.slots.map((s) => (s.userId ? { user_id: s.userId, handle: this.handleOf(s.userId), empty: false } : { empty: s.empty })),
      score: m.score,
      ...(m.winnerId ? { winner_id: m.winnerId } : {}),
      reported: m.reports.map((r) => r !== null),
      resolution: m.resolvedAt ? { user_id: m.resolvedBy, handle: this.handleOf(m.resolvedBy), at: m.resolvedAt } : null,
    }
  }

  private emit(orgId: string, type: EventType) {
    const eventId = this.db.id()
    for (const w of this.db.webhooks.filter((x) => x.org_id === orgId && x.events.includes(type))) {
      this.db.deliveries.push({ id: this.db.id(), webhook_id: w.id, event_id: eventId, event_type: type, created_at: new Date().toISOString() })
    }
  }

  private afterPlay(t: Tournament, b: Bracket) {
    for (let n = b.events.splice(0).length; n > 0; n--) this.emit(t.org_id, 'match.completed')
    if (b.done()) {
      t.status = 'completed'
      this.emit(t.org_id, 'tournament.completed')
    }
  }

  private findMatch(matchId: string): { t: Tournament; b: Bracket; m: DemoMatch } {
    for (const [tid, { bracket }] of this.db.brackets) {
      const m = bracket.matches.find((x) => x.id === matchId)
      if (m) {
        const t = this.db.tournaments.find((x) => x.id === tid)!
        if (t.status !== 'in_progress') throw new HttpError(409, 'el torneo no está en juego')
        return { t, b: bracket, m }
      }
    }
    throw notFound()
  }

  /** Arranca el torneo con el motor real; lo usa la ruta y también la semilla. */
  start(t: Tournament, shuffle = true): void {
    if (t.status !== 'check_in') throw new HttpError(409, 'el torneo arranca desde el check-in')
    const ids = this.regs(t.id)
      .filter((r) => r.checked_in)
      .map((r) => r.user_id)
    const min = t.format === 'double_elimination' ? 3 : 2
    if (ids.length < min) throw new HttpError(409, `se necesitan al menos ${min} jugadores con check-in (hay ${ids.length})`)
    if (shuffle) {
      for (let i = ids.length - 1; i > 0; i--) {
        const j = crypto.getRandomValues(new Uint32Array(1))[0]! % (i + 1)
        ;[ids[i], ids[j]] = [ids[j]!, ids[i]!]
      }
    }
    const matches = fromEngine(engineGenerate(t.format, ids), () => this.db.id())
    const bracket = new Bracket(t.format, matches)
    bracket.events = []
    this.db.brackets.set(t.id, { bracket, seeds: ids })
    t.status = 'in_progress'
    this.emit(t.org_id, 'tournament.started')
  }

  /** Resultado fijado por la organización; también lo usa la semilla. */
  resolve(matchId: string, s: Score, by: string) {
    const { t, b, m } = this.findMatch(matchId)
    b.resolve(m, s, by, new Date().toISOString())
    this.afterPlay(t, b)
    return m
  }

  report(matchId: string, userId: string, s: Score) {
    const { t, b, m } = this.findMatch(matchId)
    b.report(m, userId, s)
    this.afterPlay(t, b)
    return m
  }

  async handle(req: Request): Promise<Response> {
    await loadEngine()
    try {
      return await this.route(req)
    } catch (e) {
      if (e instanceof HttpError) return problem(e)
      if (e instanceof ValidationError) return problem(new HttpError(400, e.message, [{ field: e.field, message: e.message }]))
      if (e instanceof RuleError) return problem(new HttpError(409, e.message))
      return problem(new HttpError(500, e instanceof Error ? e.message : 'error'))
    }
  }

  private async route(req: Request): Promise<Response> {
    const url = new URL(req.url)
    const path = url.pathname.replace(/^.*?(\/v1\/)/, '/v1/')
    const method = req.method
    const body = async <T>() => (await req.json().catch(() => ({}))) as T
    const seg = path.split('/').filter(Boolean) // ['v1', ...]
    const at = (i: number) => seg[i] ?? ''
    const is = (m: string, pattern: string) => {
      if (m !== method) return false
      const p = pattern.split('/').filter(Boolean)
      return p.length === seg.length && p.every((x, i) => x.startsWith(':') || x === seg[i])
    }
    const db = this.db

    // Cuentas
    if (is('POST', '/v1/auth/login')) {
      const { email, password } = await body<{ email: string; password: string }>()
      const u = db.users.find((x) => x.email === email?.trim().toLowerCase() && x.password === password)
      if (!u) throw new HttpError(401, 'correo o contraseña incorrectos')
      return json(200, this.session(u))
    }
    if (is('POST', '/v1/auth/register')) {
      const { email = '', handle = '', password = '' } = await body<{ email: string; handle: string; password: string }>()
      const errors = []
      if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(email)) errors.push({ field: 'email', message: 'correo inválido' })
      if (!/^[A-Za-z0-9_.-]{3,24}$/.test(handle)) errors.push({ field: 'handle', message: 'el alias tiene de 3 a 24 letras, números, _ . -' })
      if (password.length < 10) errors.push({ field: 'password', message: 'la contraseña tiene al menos 10 caracteres' })
      if (errors.length) throw new HttpError(400, errors[0]!.message, errors)
      if (db.users.some((x) => x.email === email.toLowerCase() || x.handle.toLowerCase() === handle.toLowerCase()))
        throw new HttpError(409, 'ese correo o alias ya está en uso')
      const u = { id: db.id(), email: email.toLowerCase(), handle, password, created_at: new Date().toISOString() }
      db.users.push(u)
      return json(201, this.session(u))
    }
    if (is('POST', '/v1/auth/refresh')) {
      const { refresh_token = '' } = await body<{ refresh_token: string }>()
      const [kind, id] = refresh_token.split('.')
      const u = kind === 'demo-refresh' ? db.users.find((x) => x.id === id) : undefined
      if (!u) throw new HttpError(401, 'la sesión venció')
      return json(200, this.session(u))
    }
    if (is('POST', '/v1/auth/logout')) return json(204)
    if (is('GET', '/v1/tournaments')) {
      return json(200, db.tournaments.filter((t) => t.status !== 'draft').map((t) => this.tournamentOut(t)))
    }
    if (is('GET', '/v1/tournaments/:id')) {
      const u = (() => {
        try {
          return this.user(req)
        } catch {
          return null
        }
      })()
      return json(200, this.tournamentOut(this.tournament(at(2), u)))
    }

    const u = this.user(req)
    if (is('GET', '/v1/me')) return json(200, { id: u.id, email: u.email, handle: u.handle, created_at: u.created_at })

    // Organizaciones
    if (is('GET', '/v1/orgs')) {
      return json(
        200,
        db.orgs.filter((o) => o.members[u.id]).map((o) => ({ id: o.id, name: o.name, slug: o.slug, role: o.members[u.id], created_at: o.created_at })),
      )
    }
    if (is('POST', '/v1/orgs')) {
      const { name = '' } = await body<{ name: string }>()
      const clean = name.trim()
      if (clean.length < 3 || clean.length > 60) throw new HttpError(400, 'el nombre tiene de 3 a 60 caracteres', [{ field: 'name', message: 'el nombre tiene de 3 a 60 caracteres' }])
      const slug = clean.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
      if (db.orgs.some((o) => o.slug === slug)) throw new HttpError(409, 'ya existe una organización con ese nombre')
      const o: Org = { id: db.id(), name: clean, slug, created_at: new Date().toISOString(), members: { [u.id]: 'owner' } }
      db.orgs.push(o)
      return json(201, { id: o.id, name: o.name, slug: o.slug, role: 'owner', created_at: o.created_at })
    }
    if (is('GET', '/v1/orgs/:org/tournaments')) {
      const o = this.org(at(2), u)
      return json(200, db.tournaments.filter((t) => t.org_id === o.id).map((t) => this.tournamentOut(t)))
    }
    if (is('POST', '/v1/orgs/:org/tournaments')) {
      const o = this.org(at(2), u, 'staff')
      const input = await body<Partial<Tournament>>()
      const errors: { field: string; message: string }[] = []
      const name = (input.name ?? '').trim()
      if (name.length < 3 || name.length > 80) errors.push({ field: 'name', message: 'el nombre tiene de 3 a 80 caracteres' })
      const fmt = input.format
      const [min, max] = fmt === 'double_elimination' ? [3, 256] : fmt === 'round_robin' ? [2, 32] : [2, 256]
      if (!input.max_players || input.max_players < min || input.max_players > max) errors.push({ field: 'max_players', message: 'cupo fuera del rango del formato' })
      if (!input.starts_at || Date.parse(input.starts_at) <= Date.now()) errors.push({ field: 'starts_at', message: 'la fecha de inicio debe ser futura' })
      if (errors.length) throw new HttpError(400, errors[0]!.message, errors)
      const t: Tournament = {
        id: db.id(),
        org_id: o.id,
        name,
        game: input.game ?? 'other',
        format: fmt ?? 'single_elimination',
        status: 'draft',
        region: input.region ?? 'latam',
        rules: (input.rules ?? '').trim(),
        max_players: input.max_players!,
        starts_at: input.starts_at!,
        created_at: new Date().toISOString(),
      }
      db.tournaments.push(t)
      return json(201, this.tournamentOut(t))
    }

    // Torneos
    if (is('PUT', '/v1/tournaments/:id') || is('PATCH', '/v1/tournaments/:id')) {
      const t = this.manage(at(2), u)
      if (t.status !== 'draft' && t.status !== 'registration') throw new HttpError(409, 'el torneo ya no se puede editar')
      Object.assign(t, await body<Partial<Tournament>>(), { id: t.id, org_id: t.org_id, status: t.status })
      return json(200, this.tournamentOut(t))
    }
    if (is('POST', '/v1/tournaments/:id/status')) {
      const t = this.manage(at(2), u)
      const { status } = await body<{ status: TStatus }>()
      const ok =
        (status === 'registration' && (t.status === 'draft' || t.status === 'check_in')) ||
        (status === 'check_in' && t.status === 'registration') ||
        (status === 'cancelled' && ['draft', 'registration', 'check_in'].includes(t.status))
      if (!ok) throw new HttpError(409, 'ese cambio de estado no está permitido')
      t.status = status
      return json(200, this.tournamentOut(t))
    }
    if (is('GET', '/v1/tournaments/:id/registrations')) {
      const t = this.tournament(at(2), u)
      return json(200, this.regs(t.id).map((r) => ({ ...r, handle: this.handleOf(r.user_id) })))
    }
    if (is('POST', '/v1/tournaments/:id/registrations')) {
      const t = this.tournament(at(2), u)
      const regs = this.regs(t.id)
      if (t.status !== 'registration') throw new HttpError(409, 'las inscripciones de este torneo no están abiertas')
      if (regs.some((r) => r.user_id === u.id)) throw new HttpError(409, 'ya estás inscrito')
      if (regs.length >= t.max_players) throw new HttpError(409, 'el torneo ya está lleno')
      regs.push({ user_id: u.id, checked_in: false, registered_at: new Date().toISOString() })
      return json(201, { user_id: u.id, handle: u.handle, checked_in: false, registered_at: regs.at(-1)!.registered_at })
    }
    if (is('DELETE', '/v1/tournaments/:id/registrations/me')) {
      const t = this.tournament(at(2), u)
      if (t.status !== 'registration' && t.status !== 'check_in') throw new HttpError(409, 'el torneo ya arrancó o terminó; no se puede salir')
      db.registrations.set(t.id, this.regs(t.id).filter((r) => r.user_id !== u.id))
      return json(204)
    }
    if (is('DELETE', '/v1/tournaments/:id/registrations/:user')) {
      const t = this.manage(at(2), u)
      if (t.status !== 'registration' && t.status !== 'check_in') throw new HttpError(409, 'el torneo ya arrancó o terminó')
      db.registrations.set(t.id, this.regs(t.id).filter((r) => r.user_id !== at(4)))
      return json(204)
    }
    if (is('POST', '/v1/tournaments/:id/check-in')) {
      const t = this.tournament(at(2), u)
      if (t.status !== 'check_in') throw new HttpError(409, 'el check-in de este torneo no está abierto')
      const r = this.regs(t.id).find((x) => x.user_id === u.id)
      if (!r) throw new HttpError(409, 'no estás inscrito en este torneo')
      r.checked_in = true
      return json(204)
    }
    if (is('POST', '/v1/tournaments/:id/start')) {
      const t = this.manage(at(2), u)
      this.start(t)
      return json(200, this.tournamentOut(t))
    }
    if (is('GET', '/v1/tournaments/:id/matches')) {
      const t = this.tournament(at(2), u)
      const b = db.brackets.get(t.id)
      return json(200, b ? b.bracket.matches.map((m) => this.matchOut(m)) : [])
    }
    if (is('GET', '/v1/tournaments/:id/standings')) {
      const t = this.tournament(at(2), u)
      if (t.format !== 'round_robin') throw new HttpError(409, 'la tabla es solo para ligas')
      const b = db.brackets.get(t.id)
      if (!b) return json(200, [])
      return json(
        200,
        engineStandings(b.seeds, b.bracket.matches).map((r) => ({
          rank: r.rank,
          user_id: r.participant,
          handle: this.handleOf(r.participant),
          played: r.played,
          wins: r.wins,
          draws: r.draws,
          losses: r.losses,
          points: r.points,
          score_for: r.score_for,
          score_against: r.score_against,
          score_diff: r.score_diff,
        })),
      )
    }
    if (is('POST', '/v1/matches/:id/report')) {
      const m = this.report(at(2), u.id, await body<Score>())
      return json(200, this.matchOut(m))
    }
    if (is('POST', '/v1/matches/:id/resolve')) {
      const { t } = this.findMatch(at(2))
      this.org(t.org_id, u, 'staff')
      const m = this.resolve(at(2), await body<Score>(), u.id)
      return json(200, this.matchOut(m))
    }

    // Webhooks
    if (is('GET', '/v1/orgs/:org/webhooks')) {
      const o = this.org(at(2), u, 'admin')
      return json(200, db.webhooks.filter((w) => w.org_id === o.id).map((w) => this.webhookOut(w)))
    }
    if (is('POST', '/v1/orgs/:org/webhooks')) {
      const o = this.org(at(2), u, 'admin')
      const { url: raw = '', events = [] } = await body<{ url: string; events: EventType[] }>()
      let target: URL
      try {
        target = new URL(raw)
      } catch {
        throw new HttpError(400, 'URL inválida', [{ field: 'url', message: 'URL inválida' }])
      }
      const host = target.hostname
      const internal = /^(localhost|.*\.local|.*\.internal)$/i.test(host) || /^\d+\.\d+\.\d+\.\d+$/.test(host) || host.includes(':')
      if (target.protocol !== 'https:' || internal)
        throw new HttpError(400, 'el webhook debe ser https a un dominio público', [{ field: 'url', message: 'el webhook debe ser https a un dominio público' }])
      if (!events.length || events.some((e) => !EVENTS.includes(e))) throw new HttpError(400, 'elige al menos un evento', [{ field: 'events', message: 'elige al menos un evento' }])
      if (db.webhooks.filter((w) => w.org_id === o.id).length >= 10) throw new HttpError(409, 'máximo 10 webhooks por organización')
      const w: Webhook = { id: db.id(), org_id: o.id, url: target.toString(), events, created_at: new Date().toISOString() }
      db.webhooks.push(w)
      return json(201, { ...this.webhookOut(w), secret: `whsec_demo_${w.id.slice(-8)}` })
    }
    if (is('DELETE', '/v1/orgs/:org/webhooks/:webhook')) {
      const o = this.org(at(2), u, 'admin')
      if (!db.webhooks.some((w) => w.id === at(4) && w.org_id === o.id)) throw notFound()
      db.webhooks = db.webhooks.filter((w) => w.id !== at(4))
      db.deliveries = db.deliveries.filter((d) => d.webhook_id !== at(4))
      return json(204)
    }
    if (is('GET', '/v1/orgs/:org/webhooks/:webhook/deliveries')) {
      const o = this.org(at(2), u, 'admin')
      if (!db.webhooks.some((w) => w.id === at(4) && w.org_id === o.id)) throw notFound()
      return json(
        200,
        db.deliveries
          .filter((d) => d.webhook_id === at(4))
          .reverse()
          .map((d) => ({
            id: d.id,
            event_id: d.event_id,
            event_type: d.event_type,
            status: 'pending',
            attempts: 0,
            last_status: null,
            last_error: 'En la demo no sale nada a internet',
            next_attempt_at: d.created_at,
            delivered_at: null,
            created_at: d.created_at,
          })),
      )
    }
    throw notFound()
  }
}

let api: DemoApi | null = null

/** fetch de la demo: lo usa el cliente de la API cuando VITE_DEMO=true. */
export async function demoFetch(input: Request | string | URL, init?: RequestInit): Promise<Response> {
  if (!api) {
    await loadEngine()
    const db = new Store()
    api = new DemoApi(db)
    seed(db, api)
  }
  return api.handle(input instanceof Request ? input : new Request(input, init))
}

export const DEMO_EMAIL = 'demo@clutch.dev'
export const DEMO_PASSWORD = 'demo-clutch-2026'
