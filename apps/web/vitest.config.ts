import { defineConfig } from 'vitest/config'

// Lógica sin pantalla: sesión, renovación de tokens, errores, idiomas.
export default defineConfig({
  test: { environment: 'jsdom', include: ['src/**/*.test.ts'], restoreMocks: true, unstubGlobals: true },
})
