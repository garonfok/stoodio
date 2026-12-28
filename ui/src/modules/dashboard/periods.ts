/** Includes start but not end. */
export interface DateRange {
  start: Date
  end: Date
}

export const PERIODS = [
  { value: 'month', label: 'Month to date' },
  { value: '7', label: 'Last 7 days' },
  { value: '30', label: 'Last 30 days' },
  { value: '90', label: 'Last 90 days' },
] as const

export type Period = (typeof PERIODS)[number]['value']

/** Midnight, a number of calendar days away. Safe across clock changes. */
export const addDays = (date: Date, days: number) =>
  new Date(date.getFullYear(), date.getMonth(), date.getDate() + days)

/** The period up to the end of today. */
export function currentRange(period: Period, now: Date): DateRange {
  const end = addDays(now, 1)
  const start =
    period === 'month'
      ? new Date(now.getFullYear(), now.getMonth(), 1)
      : addDays(end, -Number(period))
  return { start, end }
}

/**
 * What a period is compared with: the same days of last month for month to
 * date, or else the same number of days right before it.
 */
export function previousRange(period: Period, now: Date): DateRange {
  const { start } = currentRange(period, now)
  if (period !== 'month') {
    return { start: addDays(start, -Number(period)), end: start }
  }

  const previousStart = new Date(now.getFullYear(), now.getMonth() - 1, 1)
  const sameDay = addDays(previousStart, now.getDate())
  // March 31 has no match in February, so stop at the end of the month
  return { start: previousStart, end: sameDay < start ? sameDay : start }
}

/** Monday of the week a date is in. */
export const startOfWeek = (date: Date) =>
  addDays(date, -((date.getDay() + 6) % 7))
