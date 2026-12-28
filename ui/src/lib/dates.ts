/** Midnight, a number of calendar days away. Safe across clock changes. */
export const addDays = (date: Date, days: number) =>
  new Date(date.getFullYear(), date.getMonth(), date.getDate() + days)

/** Monday of the week a date is in. */
export const startOfWeek = (date: Date) =>
  addDays(date, -((date.getDay() + 6) % 7))

export const startOfMonth = (date: Date, months = 0) =>
  new Date(date.getFullYear(), date.getMonth() + months, 1)

export const isSameDay = (a: Date, b: Date) =>
  a.toDateString() === b.toDateString()

const format = (options: Intl.DateTimeFormatOptions) => {
  const formatter = new Intl.DateTimeFormat(undefined, options)
  return (date: Date) => formatter.format(date)
}

/** 4:00 PM */
export const formatTime = format({ hour: 'numeric', minute: '2-digit' })
/** Tuesday, December 29 */
export const formatDay = format({ weekday: 'long', month: 'long', day: 'numeric' })
/** Tue, Dec 29 */
export const formatShortDay = format({ weekday: 'short', month: 'short', day: 'numeric' })
/** Dec 29 */
export const formatDate = format({ month: 'short', day: 'numeric' })
/** December */
export const formatMonth = format({ month: 'long' })
