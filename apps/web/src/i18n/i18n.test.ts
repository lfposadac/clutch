import { describe, expect, it } from 'vitest'
import { es } from './es'
import { en } from './en'

describe('i18n', () => {
  it('has the same keys and no empty texts', () => {
    expect(Object.keys(en).sort()).toEqual(Object.keys(es).sort())
    for (const [k, v] of [...Object.entries(es), ...Object.entries(en)]) expect(v.trim(), k).not.toBe('')
  })
})
