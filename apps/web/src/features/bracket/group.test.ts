import { describe, expect, it } from 'vitest'
import type { Match } from '../../api/types'
import { champion, group } from './group'

const m = (code: string, stage: string, round: number, position: number, extra: Partial<Match> = {}): Match => ({
  id: code, code, stage: stage as Match['stage'], round, position, status: 'pending', bye: false,
  players: [{ empty: false }, { empty: false }], score: null, reported: [false, false], resolution: null, ...extra,
})

describe('group', () => {
  it('orders stages and rounds and skips byes', () => {
    const out = group([
      m('GF', 'grand_final', 1, 1), m('W1-2', 'winners', 1, 2), m('W1-1', 'winners', 1, 1),
      m('W1-3', 'winners', 1, 3, { bye: true }), m('L1-1', 'losers', 1, 1), m('W2-1', 'winners', 2, 1),
    ])
    expect(out.map((s) => s.stage)).toEqual(['winners', 'losers', 'grand_final'])
    expect(out[0]?.columns.map((c) => c.matches.map((x) => x.code))).toEqual([['W1-1', 'W1-2'], ['W2-1']])
  })
})

describe('champion', () => {
  const a = { user_id: 'a', handle: 'nova', empty: false }
  const b = { user_id: 'b', handle: 'kairo', empty: false }
  it('is the winner of the last match once everything is completed', () => {
    const final = m('W2-1', 'winners', 2, 1, { status: 'completed', players: [a, b], winner_id: 'b' })
    expect(champion([m('W1-1', 'winners', 1, 1, { status: 'completed' }), final])).toEqual(b)
    expect(champion([m('W1-1', 'winners', 1, 1), final])).toBeNull()
  })
  it('does not exist in a league', () => {
    expect(champion([m('R1-1', 'league', 1, 1, { status: 'completed', players: [a, b], winner_id: 'a' })])).toBeNull()
  })
})
