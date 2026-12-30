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

/** 2027/01/06, for a text input. See parseDateInput. */
export const toDateInput = (date: Date) =>
  [
    date.getFullYear(),
    String(date.getMonth() + 1).padStart(2, '0'),
    String(date.getDate()).padStart(2, '0'),
  ].join('/')

/** What to say if parseDateInput returns null. */
export const INVALID_DATE = 'Enter a date as YYYY/MM/DD, like 2027/01/06.'

/** Midnight on a date like 2027/01/06, or null if it isn't a real date. */
export function parseDateInput(text: string) {
  const match = /^(\d{4})\/(\d{2})\/(\d{2})$/.exec(text.trim())
  if (!match) return null
  const [year, month, day] = match.slice(1).map(Number)
  const date = new Date(year, month - 1, day)
  // February 30 would turn into March 2
  return date.getMonth() === month - 1 ? date : null
}

/** 2027-01-06, which is how the API sends a day without a time. */
export const toApiDate = (date: Date) => toDateInput(date).replaceAll('/', '-')

/** Midnight on a day from the API. */
export const parseApiDate = (text: string) => parseDateInput(text.replaceAll('-', '/'))!

/** 16:30, for a time input. */
export const toTimeInput = (date: Date) =>
  [date.getHours(), date.getMinutes()]
    .map((part) => String(part).padStart(2, '0'))
    .join(':')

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
/** Adds the year to a date so far away that it could be mistaken for another year's. */
export function withYear(text: string, date: Date, now: Date) {
  const isObvious = Math.abs(date.getTime() - now.getTime()) < 330 * 24 * 60 * 60_000
  return isObvious ? text : `${text}, ${date.getFullYear()}`
}
/** December */
export const formatMonth = format({ month: 'long' })
/** Dec */
export const formatShortMonth = format({ month: 'short' })
/** December 2026 */
export const formatMonthYear = format({ month: 'long', year: 'numeric' })
/** Tuesday, December 29, 2026 */
export const formatFullDay = format({
  weekday: 'long',
  month: 'long',
  day: 'numeric',
  year: 'numeric',
})
/** Tue */
export const formatWeekday = format({ weekday: 'short' })
/** Tuesday */
export const formatLongWeekday = format({ weekday: 'long' })
/** 4 PM */
export const formatHour = format({ hour: 'numeric' })
