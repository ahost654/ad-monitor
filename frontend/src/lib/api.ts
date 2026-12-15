export class ApiError extends Error {
  status: number
  code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

function getCookie(name: string): string {
  if (typeof document === 'undefined') return ''
  const match = document.cookie
    .split('; ')
    .find((row) => row.startsWith(`${name}=`))
  return match ? decodeURIComponent(match.split('=').slice(1).join('=')) : ''
}

interface Envelope<T> {
  data?: T
  total?: number
  integration_secret?: string
  error?: {
    code?: string
    message?: string
  }
}

export interface PaginatedResult<T> {
  data: T[]
  total: number
}

export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const method = (init.method ?? 'GET').toUpperCase()
  const headers = new Headers(init.headers)
  if (!headers.has('Accept')) {
    headers.set('Accept', 'application/json')
  }
  if (init.body && typeof init.body === 'string' && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    const csrf = getCookie('atm_csrf')
    if (csrf) {
      headers.set('X-CSRF-Token', csrf)
    }
  }

  const res = await fetch(path, {
    ...init,
    credentials: 'include',
    headers,
  })

  const text = await res.text()
  let parsed: Envelope<T> | null = null
  if (text) {
    try {
      parsed = JSON.parse(text) as Envelope<T>
    } catch {
      parsed = null
    }
  }

  if (!res.ok) {
    const code = parsed?.error?.code ?? 'request_failed'
    const message = parsed?.error?.message ?? (res.statusText || 'Request failed')
    throw new ApiError(res.status, code, message)
  }

  if (parsed && 'data' in parsed) {
    return parsed.data as T
  }
  return parsed as T
}

export async function apiRequestRaw<T>(path: string, init: RequestInit = {}): Promise<T> {
  const method = (init.method ?? 'GET').toUpperCase()
  const headers = new Headers(init.headers)
  if (!headers.has('Accept')) {
    headers.set('Accept', 'application/json')
  }
  if (init.body && typeof init.body === 'string' && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    const csrf = getCookie('atm_csrf')
    if (csrf) {
      headers.set('X-CSRF-Token', csrf)
    }
  }

  const res = await fetch(path, {
    ...init,
    credentials: 'include',
    headers,
  })
  const text = await res.text()
  let parsed: Record<string, unknown> | null = null
  if (text) {
    try {
      parsed = JSON.parse(text) as Record<string, unknown>
    } catch {
      parsed = null
    }
  }
  if (!res.ok) {
    const errObj = (parsed?.error as { code?: string; message?: string } | undefined) ?? {}
    throw new ApiError(res.status, errObj.code ?? 'request_failed', errObj.message ?? 'Request failed')
  }
  return parsed as T
}
