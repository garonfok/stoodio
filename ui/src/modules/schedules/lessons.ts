import { parseApiTime } from '../../lib/timeZone'
import type { CancelReason, Lesson } from './api'

export const CANCEL_REASONS: Record<CancelReason, string> = {
  no_show: 'No-show',
  cancelled_by_student: 'Cancelled by student',
  cancelled_by_teacher: 'Cancelled by teacher',
}

type CancelledLesson = Lesson & { status: CancelReason }

export const isCancelled = (lesson: Lesson): lesson is CancelledLesson =>
  lesson.status in CANCEL_REASONS

export const startOf = (lesson: Lesson) => parseApiTime(lesson.scheduled_date)

export const endOf = (lesson: Lesson) =>
  new Date(startOf(lesson).getTime() + lesson.duration_mins * 60_000)

export const hasStarted = (lesson: Lesson, now: Date) =>
  startOf(lesson) <= now

/**
 * A lesson counts as done once it's over, unless it was cancelled. The API marks
 * it completed within a minute, so this doesn't wait for that.
 */
export function isDone(lesson: Lesson, now: Date) {
  if (isCancelled(lesson)) return false
  return lesson.status === 'completed' || endOf(lesson) <= now
}

/** Whether the lesson is going on right now. */
export const isOn = (lesson: Lesson, now: Date) =>
  !isCancelled(lesson) && hasStarted(lesson, now) && !isDone(lesson, now)

/** Where a lesson is held, or null if that's missing. */
export const locationOf = (lesson: Lesson) =>
  lesson.lesson_format === 'online' ? lesson.online_link : lesson.address

/**
 * The student's latest lesson that matches, or their next one if none has
 * happened yet. Takes lessons that are newest first.
 */
export function findPrevious(
  lessons: Lesson[],
  now: Date,
  matches: (lesson: Lesson) => boolean,
) {
  const found = lessons.filter(matches)
  return found.find((lesson) => hasStarted(lesson, now)) ?? found.at(-1)
}

/** Every lesson that cancelling a student's future lessons would cancel. */
export const upcomingFrom = (lessons: Lesson[], first: Lesson, now: Date) =>
  lessons.filter(
    (lesson) =>
      lesson.status === 'scheduled' &&
      startOf(lesson) > now &&
      startOf(lesson) >= startOf(first),
  )

export interface LessonCounts {
  /** Leaves out cancelled lessons. */
  total: number
  done: number
  cancelled: number
}

export function countLessons(lessons: Lesson[], now: Date): LessonCounts {
  const cancelled = lessons.filter(isCancelled).length
  return {
    total: lessons.length - cancelled,
    done: lessons.filter((lesson) => isDone(lesson, now)).length,
    cancelled,
  }
}
