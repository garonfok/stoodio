import { formatCents, plural } from '../../lib/format'
import { fullName, type Student } from '../students/api'
import type { Balance, PaymentMethod } from './api'
import { isLesson } from './entries'

/** What a student owes, and how they pay. */
export interface Account {
  studentId: string
  /** Missing if they were deleted. Their charges and payments stay. */
  student?: Student
  name: string
  firstName: string
  balance: Balance
  /** Missing if billing isn't set up, so their lessons can't be charged. */
  rateCents?: number
  /** How they usually pay. */
  usualMethod?: PaymentMethod
}

export function toAccount(
  studentId: string,
  known: Partial<Pick<Account, 'student' | 'balance' | 'rateCents' | 'usualMethod'>>,
): Account {
  const { student } = known
  return {
    ...known,
    studentId,
    name: student ? fullName(student) : 'Deleted student',
    firstName: student?.first_name ?? 'Deleted student',
    balance: known.balance ?? {
      student_id: studentId,
      balance_cents: 0,
      pending_cents: 0,
      unpaid: [],
      last_payment: null,
    },
  }
}

/** How many lessons they've already paid for. */
export function lessonsAhead({ balance, rateCents }: Account) {
  if (!rateCents || balance.balance_cents >= 0) return 0
  return Math.floor(-balance.balance_cents / rateCents)
}

/** 4 lessons, or 5 charges if some aren't for lessons */
export const countUnpaid = ({ unpaid }: Balance) =>
  plural(unpaid.length, unpaid.every(isLesson) ? 'lesson' : 'charge')

export function describeRate({ rateCents }: Account) {
  if (rateCents === undefined) return 'No rate set'
  return rateCents ? `${formatCents(rateCents)} per lesson` : 'No charge per lesson'
}

export function describePending({ balance_cents, pending_cents }: Balance) {
  if (!pending_cents) return ''
  const isPartOfTotal = pending_cents <= balance_cents
  return `${formatCents(pending_cents)}${isPartOfTotal ? ' of this' : ''} is pending.`
}

/** What a balance is called next to its amount, which is shown without a minus. */
export function labelBalance(balanceCents: number) {
  if (!balanceCents) return 'Balance'
  return balanceCents > 0 ? 'Owes you' : 'Paid ahead'
}

/** owes $80.00, is $425.00 ahead, or is paid up */
export function describeStanding(balanceCents: number) {
  if (!balanceCents) return 'is paid up'
  const amount = formatCents(Math.abs(balanceCents))
  return balanceCents > 0 ? `owes ${amount}` : `is ${amount} ahead`
}

/** Theo will owe $80.00. */
export function describeOutcome({ firstName }: Account, balanceCents: number) {
  const standing = describeStanding(balanceCents)
    .replace('owes', 'owe')
    .replace(/^is/, 'be')
  return `${firstName} will ${standing}.`
}
