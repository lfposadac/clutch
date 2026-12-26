// Reglas de avance de un bracket para la demo. Es una traducción directa de
// services/api/internal/domain/bracket.go (allá están las pruebas de cada
// regla); bracket.test.ts recorre los mismos casos con el motor real en
// WebAssembly. Si cambia una regla en Go, cambia aquí.

export type Status = 'pending' | 'ready' | 'reported' | 'disputed' | 'completed' | 'void'
export type Format = 'single_elimination' | 'double_elimination' | 'round_robin'
export interface Score {
  score_a: number
  score_b: number
}
export interface Slot {
  userId: string
  empty: boolean
}
export interface Link {
  code: string
  slot: number
}
export interface DemoMatch {
  id: string
  code: string
  stage: 'winners' | 'losers' | 'grand_final' | 'league'
  round: number
  position: number
  bye: boolean
  void: boolean
  slots: [Slot, Slot]
  winnerTo: Link | null
  loserTo: Link | null
  status: Status | ''
  score: Score | null
  winnerId: string
  reports: [Score | null, Score | null]
  /** Quién de la organización fijó el resultado, y cuándo. */
  resolvedBy: string
  resolvedAt: string | null
}

export class RuleError extends Error {}
export class ValidationError extends Error {
  constructor(
    public field: string,
    message: string,
  ) {
    super(message)
  }
}

export const MAX_SCORE = 999

export class Bracket {
  private byCode = new Map<string, DemoMatch>()
  events: { type: 'match.completed'; matchId: string }[] = []

  constructor(
    public format: Format,
    public matches: DemoMatch[],
  ) {
    for (const m of matches) this.byCode.set(m.code, m)
    for (const m of matches) this.refresh(m)
  }

  private refresh(m: DemoMatch) {
    if (m.status === 'completed') return
    if (m.void) {
      m.status = 'void'
    } else if (m.bye) {
      const live = m.slots[0].empty ? m.slots[1] : m.slots[0]
      if (live.userId) this.finish(m, null, live.userId, '')
      else m.status = 'pending'
    } else if (m.slots[0].userId && m.slots[1].userId) {
      if (m.status === '' || m.status === 'pending') m.status = 'ready'
    } else {
      m.status = 'pending'
    }
  }

  private place(l: Link | null, userId: string) {
    if (!l || !userId) return
    const t = this.byCode.get(l.code)
    if (!t || t.slots[l.slot]!.userId === userId) return
    t.slots[l.slot]!.userId = userId
    this.refresh(t)
  }

  private finish(m: DemoMatch, s: Score | null, winner: string, loser: string) {
    m.score = s
    m.winnerId = winner
    m.status = 'completed'
    this.events.push({ type: 'match.completed', matchId: m.id })
    this.place(m.winnerTo, winner)
    this.place(m.loserTo, loser)
  }

  private validate(s: Score) {
    if (s.score_a < 0 || s.score_b < 0 || s.score_a > MAX_SCORE || s.score_b > MAX_SCORE)
      throw new ValidationError('score', 'marcador fuera de rango')
    if (s.score_a === s.score_b && this.format !== 'round_robin')
      throw new ValidationError('score', 'en eliminación no hay empates')
  }

  private decide(m: DemoMatch, s: Score) {
    if (s.score_a > s.score_b) this.finish(m, s, m.slots[0].userId, m.slots[1].userId)
    else if (s.score_b > s.score_a) this.finish(m, s, m.slots[1].userId, m.slots[0].userId)
    else this.finish(m, s, '', '')
  }

  private static playable(m: DemoMatch) {
    if (m.status === 'ready' || m.status === 'reported' || m.status === 'disputed') return
    if (m.status === 'completed') throw new RuleError('la partida ya tiene resultado')
    throw new RuleError('la partida todavía no tiene a sus dos jugadores')
  }

  report(m: DemoMatch, userId: string, s: Score) {
    Bracket.playable(m)
    if (m.status === 'disputed') throw new RuleError('la partida está en disputa: decide la organización')
    const me = m.slots.findIndex((sl) => sl.userId === userId)
    if (me < 0) throw new RuleError('solo los jugadores de la partida reportan su resultado')
    this.validate(s)
    m.reports[me] = s
    const other = m.reports[1 - me]
    if (!other) m.status = 'reported'
    else if (other.score_a === s.score_a && other.score_b === s.score_b) this.decide(m, s)
    else m.status = 'disputed'
  }

  resolve(m: DemoMatch, s: Score, by: string, at: string) {
    Bracket.playable(m)
    this.validate(s)
    m.resolvedBy = by
    m.resolvedAt = at
    this.decide(m, s)
  }

  done() {
    return this.matches.every((m) => m.status === 'completed' || m.status === 'void')
  }
}

/** Convierte la salida del motor (services/engine) en partidas de la demo. */
export function fromEngine(
  engine: {
    matches: {
      id: string
      stage: DemoMatch['stage']
      round: number
      position: number
      kind: 'normal' | 'bye' | 'void'
      slots: { participant?: string | null; empty: boolean }[]
      winner_to?: { match_id: string; slot: number } | null
      loser_to?: { match_id: string; slot: number } | null
    }[]
  },
  newId: () => string,
): DemoMatch[] {
  return engine.matches.map((m) => ({
    id: newId(),
    code: m.id,
    stage: m.stage,
    round: m.round,
    position: m.position,
    bye: m.kind === 'bye',
    void: m.kind === 'void',
    slots: [0, 1].map((i) => ({ userId: m.slots[i]?.participant ?? '', empty: m.slots[i]?.empty ?? false })) as [Slot, Slot],
    winnerTo: m.winner_to ? { code: m.winner_to.match_id, slot: m.winner_to.slot } : null,
    loserTo: m.loser_to ? { code: m.loser_to.match_id, slot: m.loser_to.slot } : null,
    status: '',
    score: null,
    winnerId: '',
    reports: [null, null],
    resolvedBy: '',
    resolvedAt: null,
  }))
}
