import type { components } from './schema'

export type Problem = components['schemas']['Problem']

// Error de la API (RFC 9457) con sus errores por campo.
export class ApiError extends Error {
  readonly status: number
  readonly fields: Record<string, string>

  constructor(p: Problem) {
    super(p.detail ?? p.title)
    this.status = p.status
    this.fields = Object.fromEntries((p.errors ?? []).map((e) => [e.field, e.message]))
  }
}

export function toApiError(body: unknown, status: number): ApiError {
  if (body && typeof body === 'object' && 'title' in body && 'status' in body) {
    return new ApiError(body as Problem)
  }
  return new ApiError({ type: 'about:blank', title: 'Error de red o del servidor', status })
}
