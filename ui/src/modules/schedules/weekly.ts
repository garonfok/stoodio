import { formatLongWeekday, formatTime } from '../../lib/dates'
import {
  fromWallClock,
  toRealTime,
  toStudioTime,
  toWallClock,
} from '../../lib/timeZone'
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

/** The first time a schedule's day and time come around, today or later. */
function nextTime(schedule: Schedule, now: Date) {
  const clock = toWallClock(toRealTime(now), schedule.timezone)
  const [hours, minutes] = schedule.start_time.split(':').map(Number)
  const days = (DAYS[schedule.day_of_week] - clock.getUTCDay() + 7) % 7
  clock.setUTCDate(clock.getUTCDate() + days)
  clock.setUTCHours(hours, minutes, 0, 0)
  return toStudioTime(fromWallClock(clock, schedule.timezone))
}

/** Mondays at 3:30 PM */
export const describeWeekly = (time: Date) =>
  `${formatLongWeekday(time)}s at ${formatTime(time)}`

export interface WeeklyTime {
  id: number
  /** See describeWeekly. */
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
      text: describeWeekly(time),
      duration: schedule.duration_mins,
    }))
}

const weekMinutes = (date: Date) =>
  (((date.getDay() + 6) % 7) * 24 + date.getHours()) * 60 + date.getMinutes()
