// El motor de brackets de services/engine, compilado a WebAssembly
// (crates/bracket-wasm). La demo lo usa en lugar del servicio HTTP.
import init, { generate, standings } from './wasm/bracket_wasm.js'
import type { DemoMatch, Format } from './bracket'

type EngineBracket = Parameters<typeof import('./bracket').fromEngine>[0]
export interface EngineRow {
  rank: number
  participant: string
  played: number
  wins: number
  draws: number
  losses: number
  points: number
  score_for: number
  score_against: number
  score_diff: number
}

let ready: Promise<unknown> | null = null
export const loadEngine = () => (ready ??= init())

function call<T>(fn: (input: string) => string, input: unknown): T {
  const out = JSON.parse(fn(JSON.stringify(input))) as T & { error?: string }
  if (out && typeof out === 'object' && 'error' in out && out.error) throw new Error(out.error)
  return out
}

export function engineGenerate(format: Format, ids: string[]): EngineBracket {
  return call(generate, { format, participants: ids.map((id, i) => ({ id, seed: i + 1 })) })
}

export function engineStandings(ids: string[], matches: DemoMatch[]): EngineRow[] {
  const results = matches
    .filter((m) => m.status === 'completed' && m.score && m.slots[0].userId && m.slots[1].userId)
    .map((m) => ({ a: m.slots[0].userId, b: m.slots[1].userId, score_a: m.score!.score_a, score_b: m.score!.score_b }))
  return call(standings, { participants: ids.map((id, i) => ({ id, seed: i + 1 })), results })
}
