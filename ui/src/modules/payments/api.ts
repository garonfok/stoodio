import { getJson, sendJson } from '../../lib/http'

export interface Balance {
  student_id: string
  /** What the student owes. Negative if they've paid ahead. */
  balance_cents: number
  /** Doesn't count toward the balance until it clears. */
  pending_cents: number
}

export interface Payment {
  id: string
  student_id: string
  amount_cents: number
  method: 'cash' | 'check' | 'zelle' | 'paypal' | 'venmo'
  external_reference: string | null
  received_at: string
}

/** Whoever owes the most comes first. */
export const listBalances = () => getJson<Balance[]>('/balances')

/** Whichever has waited longest comes first. */
export const listPendingPayments = () => getJson<Payment[]>('/payments/pending')

export const clearPayment = (id: string) =>
  sendJson<Payment>('POST', `/payments/${id}/clear`)

export const bouncePayment = (id: string) =>
  sendJson<Payment>('POST', `/payments/${id}/bounce`)

/** Cleared payments only. Includes startsAt but not endsAt. */
export const getReceivedCents = async (startsAt: Date, endsAt: Date) => {
  const { received_cents } = await getJson<{ received_cents: number }>(
    '/payments/received',
    { starts_at: startsAt.toISOString(), ends_at: endsAt.toISOString() },
  )
  return received_cents
}

/** Active students whose lessons can't be charged yet. */
export const listStudentsWithoutBillingProfile = async () => {
  const { student_ids } = await getJson<{ student_ids: string[] }>(
    '/billing-profiles/missing',
  )
  return student_ids
}

export const createBillingProfile = (studentId: string, rateCents: number) =>
  sendJson('POST', '/billing-profiles', {
    student_id: studentId,
    default_rate_cents: rateCents,
  })
