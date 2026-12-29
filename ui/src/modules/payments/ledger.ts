import { parseDateInput } from '../../lib/dates'
import type { Charge, Payment } from './api'
import { METHODS } from './billing'

/** A charge or a payment. */
export interface LedgerEntry {
  id: string
  date: Date
  text: string
  /** Negative for a payment. */
  cents: number
  /** Why a payment doesn't count toward the balance. */
  status?: string
}

const STATUSES: Record<Payment['status'], string | undefined> = {
  pending: 'Waiting to clear',
  cleared: undefined,
  bounced: 'Bounced',
  refunded: 'Refunded',
}

function describePayment({ method, external_reference }: Payment) {
  if (method === 'check' && external_reference) return `Paid by check #${external_reference}`
  const isName = method !== 'cash' && method !== 'check'
  return `Paid by ${isName ? METHODS[method] : method}`
}

/** Newest first. Leaves out anything that was voided. */
export function toLedger(charges: Charge[], payments: Payment[]): LedgerEntry[] {
  return [
    ...payments
      .filter((payment) => !payment.voided_at)
      .map((payment) => ({
        id: payment.id,
        date: new Date(payment.received_at),
        text: describePayment(payment),
        cents: -payment.amount_cents,
        status: STATUSES[payment.status],
      })),
    ...charges
      .filter((charge) => !charge.voided_at)
      .map((charge) => ({
        id: charge.id,
        date: parseDateInput(charge.charge_date.replaceAll('-', '/'))!,
        // Its description repeats the date
        text:
          charge.source_type === 'lesson_occurrence' ? 'Lesson' : charge.description,
        cents: charge.amount_cents,
      })),
  ].sort((a, b) => b.date.getTime() - a.date.getTime())
}
