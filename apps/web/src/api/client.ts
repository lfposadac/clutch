import createClient, { type Middleware } from 'openapi-fetch'
import type { paths } from './schema'
import { accessToken, renew } from './session'
import { currentLang } from '../i18n/lang'

// Sin VITE_API_URL la API vive en el mismo origen (proxy de Vite o mismo dominio).
const baseUrl = import.meta.env.VITE_API_URL || window.location.origin

// Demo pública (VITE_DEMO=true): las peticiones las responde una API en el
// navegador con datos ficticios (src/demo). En un build normal esta rama no
// existe: Vite reemplaza la variable y descarta el import.
const send: (r: Request) => Promise<Response> =
  import.meta.env.VITE_DEMO === 'true'
    ? (r) => import('../demo/server').then((m) => m.demoFetch(r))
    : (r) => globalThis.fetch(r)

async function refresh(token: string) {
  const res = await send(new Request(`${baseUrl}/v1/auth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: token }),
  }))
  return res.ok ? res.json() : null
}

const PUBLIC = ['/v1/auth/login', '/v1/auth/register', '/v1/auth/refresh']

// Pone el token (renovándolo si venció) y, ante un 401, renueva y reintenta
// una sola vez con una copia guardada antes de enviar (el cuerpo de una
// petición enviada ya no se puede leer). El reintento usa fetch directo: no
// vuelve a pasar por aquí, así que no hay bucles.
const copies = new WeakMap<Request, Request>()

const auth: Middleware = {
  async onRequest({ request, schemaPath }) {
    request.headers.set('Accept-Language', currentLang())
    if (PUBLIC.includes(schemaPath)) return request
    const token = accessToken() ?? (await renew(refresh))
    if (token) request.headers.set('Authorization', `Bearer ${token}`)
    copies.set(request, request.clone())
    return request
  },
  async onResponse({ request, response }) {
    const copy = copies.get(request)
    if (response.status !== 401 || !copy) return response
    const token = await renew(refresh)
    if (!token) return response
    copy.headers.set('Authorization', `Bearer ${token}`)
    return send(copy)
  },
}

// fetch se resuelve en cada llamada (no al crear el cliente) para que las
// pruebas puedan reemplazarlo.
export const api = createClient<paths>({ baseUrl, fetch: (r) => send(r) })
api.use(auth)

export { refresh as refreshWith }
