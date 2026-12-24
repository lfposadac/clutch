// Sesión del navegador. El access token vive solo en memoria; el refresh token
// en sessionStorage (por pestaña, se borra al cerrarla) para sobrevivir a una
// recarga. La CSP estricta y la ausencia de scripts de terceros son la defensa
// frente a XSS. Ver docs/web.md.

const REFRESH_KEY = 'clutch.refresh'

let access: { token: string; expiresAt: number } | null = null
const listeners = new Set<() => void>()

export function setSession(s: { access_token: string; expires_at: string; refresh_token: string }) {
  access = { token: s.access_token, expiresAt: Date.parse(s.expires_at) }
  sessionStorage.setItem(REFRESH_KEY, s.refresh_token)
  listeners.forEach((l) => l())
}

export function clearSession() {
  access = null
  sessionStorage.removeItem(REFRESH_KEY)
  listeners.forEach((l) => l())
}

export const refreshToken = () => sessionStorage.getItem(REFRESH_KEY)

// Token vigente con 30 s de margen; null si hay que renovarlo.
export function accessToken(now = Date.now()): string | null {
  return access && access.expiresAt - 30_000 > now ? access.token : null
}

export const hasSession = () => access !== null || refreshToken() !== null

export function onSessionChange(l: () => void) {
  listeners.add(l)
  return () => {
    listeners.delete(l)
  }
}

// Renovación con una sola petición en vuelo: si diez consultas descubren a la
// vez que el token venció, solo una va a /v1/auth/refresh (el refresh token es
// de un solo uso; reutilizarlo cierra la sesión por seguridad).
let inflight: Promise<string | null> | null = null

export function renew(doRefresh: (token: string) => Promise<{ access_token: string; expires_at: string; refresh_token: string } | null>) {
  if (!inflight) {
    const token = refreshToken()
    inflight = (async () => {
      if (!token) return null
      try {
        const s = await doRefresh(token)
        if (!s) {
          clearSession()
          return null
        }
        setSession(s)
        return s.access_token
      } finally {
        inflight = null
      }
    })()
  }
  return inflight
}
