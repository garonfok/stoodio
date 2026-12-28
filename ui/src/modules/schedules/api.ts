import { getJson } from '../../lib/http'

export type LessonStatus =
  | 'scheduled'
  | 'completed'
  | 'cancelled_by_student'
  | 'cancelled_by_teacher'
  | 'no_show'

// Only the fields the UI uses so far
export interface Lesson {
  id: number
  student_id: string
  scheduled_date: string
  duration_mins: number
  status: LessonStatus
}

/** Includes startsAt but not endsAt. */
export const listLessons = (startsAt: Date, endsAt: Date) =>
  getJson<Lesson[]>('/lessons', {
    starts_at: startsAt.toISOString(),
    ends_at: endsAt.toISOString(),
  })
