import type { Match } from '../../api/types'

export type Stage = 'winners' | 'losers' | 'grand_final' | 'league'
export type Column = { round: number; matches: Match[] }
export type Section = { stage: Stage; columns: Column[] }

const ORDER: Stage[] = ['winners', 'losers', 'grand_final', 'league']

// Agrupa las partidas por fase y ronda, en orden de juego. Los byes no se
// dibujan: no son partidas que alguien juegue.
export function group(matches: Match[]): Section[] {
  const sections = new Map<Stage, Map<number, Match[]>>()
  for (const m of matches) {
    if (m.bye) continue
    const stage = m.stage as Stage
    const rounds = sections.get(stage) ?? new Map<number, Match[]>()
    rounds.set(m.round, [...(rounds.get(m.round) ?? []), m])
    sections.set(stage, rounds)
  }
  return ORDER.filter((s) => sections.has(s)).map((stage) => ({
    stage,
    columns: [...sections.get(stage)!.entries()]
      .sort(([a], [b]) => a - b)
      .map(([round, ms]) => ({ round, matches: ms.sort((a, b) => a.position - b.position) })),
  }))
}

// Campeón de una eliminación: el ganador de la última partida jugada (la gran
// final o la final de ganadores) cuando todo terminó.
export function champion(matches: Match[]): { user_id?: string; handle?: string } | null {
  const real = matches.filter((m) => !m.bye && m.status !== 'void')
  if (real.length === 0 || real.some((m) => m.status !== 'completed') || real[0]?.stage === 'league') return null
  const last = real[real.length - 1]!
  return last.players.find((p) => p.user_id === last.winner_id) ?? null
}
