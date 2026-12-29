/*
 * The UI shows the studio's time, even when this device is in another time zone.
 * So every Date reads like a clock in the studio: getHours() is 16 for a lesson at
 * 4 PM there. parseApiTime makes those dates, and toApiTime turns them back into
 * the real time. For the current time, use studioNow instead of new Date().
 *
 * It can be an hour off between 1 and 3 AM on a night when the clocks change.
 */

const readDeviceZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone
let deviceZone = readDeviceZone()
let studioZone = deviceZone

/** Only for the studio's settings. See applySettings. */
export function setStudioZone(timeZone: string) {
  studioZone = timeZone
  // It changes when a phone travels
  deviceZone = readDeviceZone()
}

export const getStudioZone = () => studioZone

const formatters = new Map<string, Intl.DateTimeFormat>()

function formatterFor(timeZone: string) {
  let formatter = formatters.get(timeZone)
  if (!formatter) {
    formatter = new Intl.DateTimeFormat('en-US', {
      timeZone,
      hourCycle: 'h23',
      year: 'numeric',
      month: 'numeric',
      day: 'numeric',
      hour: 'numeric',
      minute: 'numeric',
      second: 'numeric',
    })
    formatters.set(timeZone, formatter)
  }
  return formatter
}

/** What a clock in a time zone shows at a real time, as if it were UTC. */
export function toWallClock(time: Date, timeZone: string) {
  const parts = formatterFor(timeZone).formatToParts(time)
  const part = (type: string) =>
    Number(parts.find((candidate) => candidate.type === type)?.value)
  return new Date(
    Date.UTC(
      part('year'),
      part('month') - 1,
      part('day'),
      part('hour'),
      part('minute'),
      part('second'),
      time.getUTCMilliseconds(),
    ),
  )
}

/** The opposite of toWallClock. */
export function fromWallClock(clock: Date, timeZone: string) {
  const offsetAt = (time: Date) => toWallClock(time, timeZone).getTime() - time.getTime()
  // The offset can change between the guess and the real time
  const guess = new Date(clock.getTime() - offsetAt(clock))
  return new Date(clock.getTime() - offsetAt(guess))
}

/** Makes a real time read like a clock in the studio. */
export function toStudioTime(time: Date) {
  if (studioZone === deviceZone) return time
  const clock = toWallClock(time, studioZone)
  return new Date(
    clock.getUTCFullYear(),
    clock.getUTCMonth(),
    clock.getUTCDate(),
    clock.getUTCHours(),
    clock.getUTCMinutes(),
    clock.getUTCSeconds(),
    clock.getUTCMilliseconds(),
  )
}

/** The opposite of toStudioTime. */
export function toRealTime(date: Date) {
  if (studioZone === deviceZone) return date
  const clock = Date.UTC(
    date.getFullYear(),
    date.getMonth(),
    date.getDate(),
    date.getHours(),
    date.getMinutes(),
    date.getSeconds(),
    date.getMilliseconds(),
  )
  return fromWallClock(new Date(clock), studioZone)
}

/** What time it is somewhere, like 4:00 PM. Takes a real time. */
export const formatTimeIn = (time: Date, timeZone: string) =>
  new Intl.DateTimeFormat(undefined, {
    timeZone,
    hour: 'numeric',
    minute: '2-digit',
  }).format(time)

export const studioNow = () => toStudioTime(new Date())

/** Reads a time from the API, like 2027-01-06T00:00:00Z. */
export const parseApiTime = (text: string) => toStudioTime(new Date(text))

export const toApiTime = (date: Date) => toRealTime(date).toISOString()
