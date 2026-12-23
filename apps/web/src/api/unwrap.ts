import { toApiError } from './problem'

// openapi-fetch devuelve { data, error, response }; las pantallas trabajan con
// excepciones (TanStack Query las muestra como error).
export async function unwrap<T>(p: Promise<{ data?: T; error?: unknown; response: Response }>): Promise<T> {
  const { data, error, response } = await p
  if (error !== undefined || !response.ok) throw toApiError(error, response.status)
  return data as T
}
