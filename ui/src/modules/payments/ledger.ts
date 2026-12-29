import { parseApiDate } from '../../lib/dates'
import { parseApiTime } from '../../lib/timeZone'
import type { Charge, Payment } from './api'
import { describeCharge, describePayment, isRequest, paidBy, statusName } from './entries'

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

function toText(payment: Payment) {
  if (isRequest(payment)) return describePayment(payment)
  const { method, external_reference: reference } = payment
  return `Paid by ${paidBy(method)}${method === 'check' && reference ? ` #${reference}` : ''}`
}

/** Newest first. Leaves out anything that was voided. */
export function toLedger(charges: Charge[], payments: Payment[]): LedgerEntry[] {
  return [
    ...payments
      .filter((payment) => !payment.voided_at)
      .map((payment) => ({
        id: payment.id,
        date: parseApiTime(payment.received_at),
        text: toText(payment),
        cents: -payment.amount_cents,
        status:
          payment.status === 'cleared'
            ? undefined
            : statusName(payment.status, payment.method),
      })),
    ...charges
      .filter((charge) => !charge.voided_at)
      .map((charge) => ({
        id: charge.id,
        date: parseApiDate(charge.charge_date),
        text: describeCharge(charge),
        cents: charge.amount_cents,
      })),
  ].sort((a, b) => b.date.getTime() - a.date.getTime())
}
