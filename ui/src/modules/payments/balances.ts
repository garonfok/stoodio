import type { Balance } from './api'

export interface OwedSummary {
  /** Students who owe something, most first. */
  owing: Balance[]
  totalCents: number
  /** How much of the total would be paid if every pending payment cleared. */
  pendingCents: number
}

export function summarizeOwed(balances: Balance[]): OwedSummary {
  const owing = balances.filter((balance) => balance.balance_cents > 0)
  const sum = (value: (balance: Balance) => number) =>
    owing.reduce((total, balance) => total + value(balance), 0)

  return {
    owing,
    totalCents: sum((b) => b.balance_cents),
    pendingCents: sum((b) => Math.min(b.pending_cents, b.balance_cents)),
  }
}
