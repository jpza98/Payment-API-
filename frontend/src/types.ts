export interface Payment {
  id: string
  idempotency_key: string
  user_id: string
  amount: number
  currency: string
  description: string
  status: string
  method: string
  gateway_id?: string
  metadata?: Record<string, string>
  paid_at?: string
  created_at: string
  updated_at: string
}

export interface CreatePaymentRequest {
  idempotency_key: string
  user_id: string
  amount: number
  currency: string
  description: string
  method: 'pix' | 'credit_card' | 'boleto'
  metadata?: Record<string, string>
}
