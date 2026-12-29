import { getJson, getJsonIfFound, send, sendJson } from '../../lib/http'

export interface Balance {
  student_id: string
  /** What the student owes. Negative if they've paid ahead. */
  balance_cents: number
  /** Doesn't count toward the balance until it clears. */
  pending_cents: number
}

export type Method = 'cash' | 'check' | 'zelle' | 'paypal' | 'venmo'

export interface Payment {
  id: string
  student_id: string
  amount_cents: number
  method: Method
  status: 'pending' | 'cleared' | 'bounced' | 'refunded'
  external_reference: string | null
  received_at: string
  /** Set if it was recorded by mistake. */
  voided_at: string | null
}

export interface Charge {
  id: string
  amount_cents: number
  description: string
  source_type:
    | 'lesson_occurrence'
    | 'monthly_retainer'
    | 'late_fee'
    | 'manual_adjustment'
  /** Like 2027-01-06. */
  charge_date: string
  voided_at: string | null
}

export interface BillingProfile {
  id: string
  default_rate_cents: number
  preferred_payment_method_id: string | null
}

export interface Zelle {
  recipient_name: string
  /** Only one of these is set. */
  phone_number: string | null
  email: string | null
  tag: string | null
}

/** Where to find someone on a payment app. Cash and checks don't have any. */
export interface MethodDetails {
  zelle?: Zelle | null
  paypal_handle?: string | null
  venmo_username?: string | null
}

export interface PaymentMethod extends MethodDetails {
  id: string
  method: Method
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

/** Newest first. Includes voided ones, like listStudentCharges. */
export const listStudentPayments = (studentId: string) =>
  getJson<Payment[]>(`/students/${studentId}/payments`)

export const listStudentCharges = (studentId: string) =>
  getJson<Charge[]>(`/students/${studentId}/charges`)

export const getStudentBalance = (studentId: string) =>
  getJson<Balance>(`/students/${studentId}/balance`)

export interface NewPayment {
  student_id: string
  amount_cents: number
  method: Method
  external_reference: string | null
  received_at: string
}

/** Sending the same key twice only records the payment once. See newPaymentKey. */
export const recordPayment = (payment: NewPayment, key: string) =>
  sendJson<Payment>('POST', '/payments', payment, { 'Idempotency-Key': key })

/** crypto.randomUUID isn't available over plain HTTP, except on localhost. */
export const newPaymentKey = () =>
  Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('')

/** Undefined if the student doesn't have one yet. */
export const getBillingProfile = (studentId: string) =>
  getJsonIfFound<BillingProfile>(`/students/${studentId}/billing-profile`)

export const createBillingProfile = (studentId: string, rateCents: number) =>
  sendJson<BillingProfile>('POST', '/billing-profiles', {
    student_id: studentId,
    default_rate_cents: rateCents,
  })

export const updateBillingProfile = (
  id: string,
  changes: Omit<BillingProfile, 'id'>,
) => sendJson<BillingProfile>('PATCH', `/billing-profiles/${id}`, changes)

export const listPaymentMethods = (profileId: string) =>
  getJson<PaymentMethod[]>(`/billing-profiles/${profileId}/payment-methods`)

export const addPaymentMethod = (
  profileId: string,
  method: Method,
  details: MethodDetails,
) =>
  sendJson<PaymentMethod>('POST', `/billing-profiles/${profileId}/payment-methods`, {
    method,
    ...details,
  })

export const updatePaymentMethod = (id: string, details: MethodDetails) =>
  send('PUT', `/payment-methods/${id}`, details)
