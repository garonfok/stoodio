import { toApiDate } from '../../lib/dates'
import { getJson, getJsonIfFound, send, sendJson } from '../../lib/http'
import { toApiTime } from '../../lib/timeZone'

export type Method = 'cash' | 'check' | 'zelle' | 'paypal' | 'venmo'

/** Bounced also means a request was declined. See statusName. */
export type PaymentStatus = 'pending' | 'cleared' | 'bounced' | 'refunded'

/** Money from a student, or a request for it. See isRequest. */
export interface Payment {
  id: string
  student_id: string
  amount_cents: number
  method: Method
  status: PaymentStatus
  external_reference: string | null
  /** When it was sent, for a request that hasn't been paid. */
  received_at: string
  /** When a check cleared. */
  settled_at: string | null
  /** Set if it was recorded by mistake. */
  voided_at: string | null
}

export type ChargeKind = 'lesson_occurrence' | 'manual_adjustment'

export interface Charge {
  id: string
  student_id: string
  amount_cents: number
  description: string
  source_type: ChargeKind
  /** The lesson's id, if it's for a lesson. */
  source_id: string
  /** Like 2027-01-06. */
  charge_date: string
  voided_at: string | null
}

/** A charge that payments haven't covered, or not all of it. */
export interface UnpaidCharge extends Charge {
  unpaid_cents: number
}

export interface Balance {
  student_id: string
  /** What the student owes. Negative if they've paid ahead. */
  balance_cents: number
  /** Doesn't count toward the balance until it clears or gets paid. */
  pending_cents: number
  /** Oldest first, because payments cover the oldest charges first. */
  unpaid: UnpaidCharge[]
  /** Leaves out requests that haven't been paid. */
  last_payment: Payment | null
}

export interface BillingProfile {
  id: string
  student_id: string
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

export interface BillingProfileSummary extends BillingProfile {
  preferred_payment_method: PaymentMethod | null
}

/** Includes from but not to. */
export interface DateRange {
  from: Date
  to: Date
}

/** Whoever owes the most comes first. */
export const listBalances = () => getJson<Balance[]>('/balances')

/** Whichever has waited longest comes first. */
export const listPendingPayments = () => getJson<Payment[]>('/payments/pending')

/** Newest first, without voided ones. Leave out the range for all of them. */
export const listPayments = (range?: DateRange) =>
  getJson<Payment[]>(
    '/payments',
    range && {
      starts_at: toApiTime(range.from),
      ends_at: toApiTime(range.to),
    },
  )

/** Newest first, without voided ones. Leave out the range for all of them. */
export const listCharges = (range?: DateRange) =>
  getJson<Charge[]>(
    '/charges',
    range && { starts_on: toApiDate(range.from), ends_on: toApiDate(range.to) },
  )

export const listBillingProfiles = () =>
  getJson<BillingProfileSummary[]>('/billing-profiles')

/** Cleared payments only. Includes startsAt but not endsAt. */
export const getReceivedCents = async (startsAt: Date, endsAt: Date) => {
  const { received_cents } = await getJson<{ received_cents: number }>(
    '/payments/received',
    { starts_at: toApiTime(startsAt), ends_at: toApiTime(endsAt) },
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

export type NewPayment = Pick<
  Payment,
  'student_id' | 'amount_cents' | 'method' | 'external_reference' | 'received_at'
> & { status: 'pending' | 'cleared' }

/** Sending the same key twice only records the payment once. See newKey. */
export const recordPayment = (payment: NewPayment, key: string) =>
  sendJson<Payment>('POST', '/payments', payment, { 'Idempotency-Key': key })

/** Only send what changed. */
export type PaymentChanges = Partial<Omit<NewPayment, 'student_id' | 'status'>> & {
  status?: PaymentStatus
}

export const updatePayment = (id: string, changes: PaymentChanges) =>
  sendJson<Payment>('PATCH', `/payments/${id}`, changes)

/** For a payment that was recorded by mistake. Otherwise refund it. */
export const voidPayment = (id: string) =>
  sendJson<Payment>('POST', `/payments/${id}/void`)

export type NewCharge = Pick<
  Charge,
  'student_id' | 'amount_cents' | 'description' | 'charge_date'
>

/** Lessons are charged by the API. Sending the same key twice only charges once. */
export const addCharge = (charge: NewCharge, key: string) =>
  sendJson<Charge>('POST', '/charges', charge, { 'Idempotency-Key': key })

/** Returns a new charge, because the old one stays on record as voided. */
export const replaceCharge = (id: string, amountCents: number, description: string) =>
  sendJson<Charge>('POST', `/charges/${id}/replace`, {
    amount_cents: amountCents,
    description,
  })

/** For a charge that was added by mistake. */
export const voidCharge = (id: string) =>
  sendJson<Charge>('POST', `/charges/${id}/void`)

/** crypto.randomUUID isn't available over plain HTTP, except on localhost. */
export const newKey = () =>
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
  changes: Omit<BillingProfile, 'id' | 'student_id'>,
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
