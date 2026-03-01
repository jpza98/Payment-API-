import type { CreatePaymentRequest, Payment } from '../types'

const BASE = ''

function getToken(): string | null {
  return localStorage.getItem('payment_token')
}

export async function getNewToken(userId: string): Promise<string> {
  const res = await fetch(`${BASE}/auth/token?user_id=${encodeURIComponent(userId)}`)
  if (!res.ok) throw new Error('Falha ao obter token')
  const data = await res.json()
  return data.token
}

export function setToken(token: string) {
  localStorage.setItem('payment_token', token)
}

export function clearToken() {
  localStorage.removeItem('payment_token')
}

async function request<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const token = getToken()
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...(opts.headers as object),
  }
  if (token) (headers as Record<string, string>)['Authorization'] = `Bearer ${token}`

  const res = await fetch(`${BASE}${path}`, { ...opts, headers })
  const text = await res.text()
  if (!res.ok) throw new Error(text || res.statusText)
  return text ? JSON.parse(text) : ({} as T)
}

export const paymentService = {
  list: (params?: { user_id?: string; status?: string }) => {
    const q = new URLSearchParams(params as Record<string, string>).toString()
    return request<Payment[]>(`/api/v1/payments${q ? `?${q}` : ''}`)
  },
  get: (id: string) => request<Payment>(`/api/v1/payments/${id}`),
  create: (body: CreatePaymentRequest) =>
    request<Payment>('/api/v1/payments', { method: 'POST', body: JSON.stringify(body) }),
  refund: (id: string) =>
    request<Payment>(`/api/v1/payments/${id}/refund`, { method: 'POST' }),
}
