import { formatDate, parseApiDate } from '../../lib/dates'
import type { Charge, ChargeKind, Method, Payment, PaymentStatus } from './api'
import { METHODS } from './billing'

const CHECK_STATUSES: Record<PaymentStatus, string> = {
  pending: 'Pending',
  cleared: 'Cleared',
  bounced: 'Bounced',
  refunded: 'Refunded',
}

/** A check clears or bounces. Anything else gets paid or declined. */
export const statusName = (status: PaymentStatus, method: Method) =>
  method === 'check'
    ? CHECK_STATUSES[status]
    : { ...CHECK_STATUSES, cleared: 'Paid', bounced: 'Declined' }[status]

/** Whether it's only a request, like on Zelle, that hasn't been paid. */
export const isRequest = ({ method, status }: Pick<Payment, 'method' | 'status'>) =>
  method !== 'check' && (status === 'pending' || status === 'bounced')

/** Check #1052, Zelle ZL-DEMO-0008, or Zelle request */
export function describePayment(payment: Payment) {
  const { method, external_reference: reference } = payment
  return [
    METHODS[method],
    isRequest(payment) && 'request',
    reference && (method === 'check' ? `#${reference}` : reference),
  ]
    .filter(Boolean)
    .join(' ')
}

/** The method in a sentence. Cash and check aren't names, so they're lowercase. */
export const paidBy = (method: Method) =>
  method === 'cash' || method === 'check' ? method : METHODS[method]

/** What a charge can be for. */
export const KINDS: Record<ChargeKind, string> = {
  lesson_occurrence: 'Lessons',
  late_fee: 'Late fees',
  manual_adjustment: 'Other',
}

export const isLesson = (charge: Charge) => charge.source_type === 'lesson_occurrence'

/** A lesson's description only repeats its date, unless it was changed. */
export const describeCharge = (charge: Charge) =>
  isLesson(charge) && charge.description.startsWith('Lesson on ')
    ? 'Lesson'
    : charge.description

/** Which charge it is, like "lesson on Dec 28". */
export const nameCharge = (charge: Charge) =>
  isLesson(charge)
    ? `lesson on ${formatDate(parseApiDate(charge.charge_date))}`
    : charge.description
