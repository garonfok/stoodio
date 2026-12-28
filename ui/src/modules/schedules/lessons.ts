import type { CancelReason, Lesson } from './api'

export const CANCEL_REASONS: Record<CancelReason, string> = {
  no_show: 'No-show',
  cancelled_by_student: 'Cancelled by student',
  cancelled_by_teacher: 'Cancelled by teacher',
}

type CancelledLesson = Lesson & { status: CancelReason }

export const isCancelled = (lesson: Lesson): lesson is CancelledLesson =>
  lesson.status in CANCEL_REASONS

export const hasStarted = (lesson: Lesson, now: Date) =>
  new Date(lesson.scheduled_date) <= now

/**
 * A lesson counts as done once it's over, unless it was cancelled. The API marks
 * it completed within a minute, so this doesn't wait for that.
 */
export function isDone(lesson: Lesson, now: Date) {
  if (isCancelled(lesson)) return false
  const endsAt = Date.parse(lesson.scheduled_date) + lesson.duration_mins * 60_000
  return lesson.status === 'completed' || endsAt <= now.getTime()
}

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
