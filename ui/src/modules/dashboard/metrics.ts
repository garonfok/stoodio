import type { Lesson } from '../schedules/api'
import { addDays, startOfWeek, type DateRange } from './periods'

export interface LessonSummary {
  total: number
  completed: number
  scheduled: number
  cancelled: number
  noShow: number
  hoursTaught: number
}

export interface WeekSummary extends LessonSummary {
  weekStart: Date
}

export function lessonsIn(lessons: Lesson[], { start, end }: DateRange) {
  return lessons.filter((lesson) => {
    const date = new Date(lesson.scheduled_date)
    return date >= start && date < end
  })
}

export function summarize(lessons: Lesson[]): LessonSummary {
  const summary: LessonSummary = {
    total: lessons.length,
    completed: 0,
    scheduled: 0,
    cancelled: 0,
    noShow: 0,
    hoursTaught: 0,
  }

  for (const lesson of lessons) {
    switch (lesson.status) {
      case 'completed':
        summary.completed++
        summary.hoursTaught += lesson.duration_mins / 60
        break
      case 'scheduled':
        summary.scheduled++
        break
      case 'cancelled_by_student':
      case 'cancelled_by_teacher':
        summary.cancelled++
        break
      case 'no_show':
        summary.noShow++
        break
    }
  }
  return summary
}

/** Null if it went up from zero, which has no percentage. */
export function percentChange(current: number, previous: number) {
  if (previous === 0) return current === 0 ? 0 : null
  return Math.round(((current - previous) / previous) * 100)
}

/** One summary per week, oldest first. The last one is this week so far. */
export function summarizeByWeek(
  lessons: Lesson[],
  now: Date,
  weeks: number,
): WeekSummary[] {
  const thisWeek = startOfWeek(now)
  const tomorrow = addDays(now, 1)

  return Array.from({ length: weeks }, (_, i) => {
    const start = addDays(thisWeek, (i - weeks + 1) * 7)
    const nextWeek = addDays(start, 7)
    const end = nextWeek < tomorrow ? nextWeek : tomorrow
    return { weekStart: start, ...summarize(lessonsIn(lessons, { start, end })) }
  })
}
