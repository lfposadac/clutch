// @vitest-environment node
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

// Lee la paleta de styles.css y verifica contraste WCAG AA: texto 4,5:1 y
// bordes de controles 3:1. Si alguien cambia un color, la prueba lo dice.
const css = readFileSync(new URL('./styles.css', import.meta.url), 'utf8')
const color = (name: string) => {
  const m = css.match(new RegExp(`--${name}:\\s*(#[0-9a-f]{6})`, 'i'))
  if (!m?.[1]) throw new Error(`falta --${name}`)
  return m[1]
}
const lum = (hex: string) => {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
}
const ratio = (a: string, b: string) => {
  const [hi, lo] = [lum(color(a)), lum(color(b))].sort((x, y) => y - x)
  return (hi! + 0.05) / (lo! + 0.05)
}

describe('contrast', () => {
  it.each([
    ['text', 'bg'], ['text', 'surface'], ['muted', 'bg'], ['muted', 'surface'], ['accent', 'bg'],
    ['accent-ink', 'accent'], ['danger', 'bg'], ['danger', 'surface'], ['info', 'surface'],
  ])('%s on %s ≥ 4.5', (fg, bg) => expect(ratio(fg, bg)).toBeGreaterThanOrEqual(4.5))

  it.each([['control', 'bg'], ['control', 'surface']])('%s border on %s ≥ 3', (fg, bg) =>
    expect(ratio(fg, bg)).toBeGreaterThanOrEqual(3))
})
