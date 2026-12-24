import { describe, expect, it } from 'vitest'
import { fromLocalInput, toLocalInput, GAMES, REGIONS } from './labels'
import { es } from '../../i18n/es'

describe('tournament labels', () => {
  it('round-trips datetime-local values', () => {
    const d = new Date('2027-02-01T20:30:00Z')
    expect(fromLocalInput(toLocalInput(d))).toBe(d.toISOString())
  })

  it('has a label for every region and the generic game', () => {
    for (const r of REGIONS) expect(es).toHaveProperty(`region.${r}`)
    expect(GAMES).toContain('other')
  })
})

describe('game art', () => {
  it('gives every game a short tag and a color', async () => {
    const { GAME_ART } = await import('./labels')
    for (const g of GAMES) {
      expect(GAME_ART[g].abbr.length).toBeLessThanOrEqual(4)
      expect(GAME_ART[g].color).toMatch(/^#[0-9a-f]{6}$/)
    }
  })
})
