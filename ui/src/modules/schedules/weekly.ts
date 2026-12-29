import { formatLongWeekday, formatTime } from '../../lib/dates'
import type { DayOfWeek, Schedule } from './api'

const DAYS: Record<DayOfWeek, number> = {
  sun: 0,
  mon: 1,
  tue: 2,
  wed: 3,
  thu: 4,
  fri: 5,
  sat: 6,
}

/** What a clock in a timezone shows, as if it were UTC. */
function wallClock(date: Date, timeZone: string) {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone,
    hourCycle: 'h23',
    year: 'numeric',
    month: 'numeric',
    day: 'numeric',
    hour: 'numeric',
    minute: 'numeric',
  }).formatToParts(date)
  const part = (type: string) =>
    Number(parts.find((candidate) => candidate.type === type)?.value)
  return new Date(
    Date.UTC(part('year'), part('month') - 1, part('day'), part('hour'), part('minute')),
  )
}

/** The first time a schedule's day and time come around, today or later. Good to the minute. */
function nextTime(schedule: Schedule, now: Date) {
  const target = wallClock(now, schedule.timezone)
  const [hours, minutes] = schedule.start_time.split(':').map(Number)
  const days = (DAYS[schedule.day_of_week] - target.getUTCDay() + 7) % 7
  target.setUTCDate(target.getUTCDate() + days)
  target.setUTCHours(hours, minutes)
  // Off by the timezone's offset, which can change between now and then
  const offsetAt = (date: Date) => wallClock(date, schedule.timezone).getTime() - date.getTime()
  const guess = new Date(target.getTime() - offsetAt(now))
  return new Date(target.getTime() - offsetAt(guess))
}

export interface WeeklyTime {
  id: number
  /** Mondays at 3:30 PM, in this browser's timezone. */
  text: string
  duration: number
}

/** From Monday to Sunday. */
export function weeklyTimes(schedules: Schedule[], now: Date): WeeklyTime[] {
  return schedules
    .map((schedule) => ({ schedule, time: nextTime(schedule, now) }))
    .sort((a, b) => weekMinutes(a.time) - weekMinutes(b.time))
    .map(({ schedule, time }) => ({
      id: schedule.id,
      text: `${formatLongWeekday(time)}s at ${formatTime(time)}`,
      duration: schedule.duration_mins,
    }))
}

const weekMinutes = (date: Date) =>
  (((date.getDay() + 6) % 7) * 24 + date.getHours()) * 60 + date.getMinutes()
