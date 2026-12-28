import { getJson, send, sendJson } from '../../lib/http'

export type LessonStatus =
  | 'scheduled'
  | 'completed'
  | 'cancelled_by_student'
  | 'cancelled_by_teacher'
  | 'no_show'

/** Why a lesson was cancelled. */
export type CancelReason = Exclude<LessonStatus, 'scheduled' | 'completed'>

export interface Address {
  name: string | null
  line_1: string
  line_2: string | null
  locality: string
  administrative_area: string
  postal_code: string | null
}

// Only the fields the UI uses so far
export interface Lesson {
  id: number
  student_id: string
  scheduled_date: string
  duration_mins: number
  status: LessonStatus
  lesson_format: 'in_person' | 'online'
  online_link: string | null
  address: Address | null
}

/** A month that doesn't have all of its weekly lessons yet. */
export interface MissingMonth {
  year: number
  month: number
  lessons: number
}

/** Includes startsAt but not endsAt. */
export const listLessons = (startsAt: Date, endsAt: Date) =>
  getJson<Lesson[]>('/lessons', {
    starts_at: startsAt.toISOString(),
    ends_at: endsAt.toISOString(),
  })

export const listLessonsMissingLocation = () =>
  getJson<Lesson[]>('/lessons/missing-location')

export const listMissingMonths = () =>
  getJson<MissingMonth[]>('/lessons/missing-months')

export const createLessonsForMonth = (year: number, month: number) =>
  sendJson<{ lessons: Lesson[]; incomplete: boolean }>('POST', '/lessons/month', {
    year,
    month,
  })

export const cancelLesson = (id: number, reason: CancelReason) =>
  reason === 'no_show'
    ? sendJson<Lesson>('POST', `/lessons/${id}/no-show`)
    : sendJson<Lesson>('POST', `/lessons/${id}/cancel`, {
        cancelled_by: reason === 'cancelled_by_student' ? 'student' : 'teacher',
      })

export const reopenLesson = (id: number) =>
  sendJson<Lesson>('POST', `/lessons/${id}/reopen`)

export const setLessonLink = (id: number, link: string) =>
  send('PUT', `/lessons/${id}/link`, { link })

export const setLessonAddress = (id: number, address: Address) =>
  send('PUT', `/lessons/${id}/address`, address)
