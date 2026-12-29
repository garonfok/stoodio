import { getJson, send, sendJson } from '../../lib/http'
import { toApiTime } from '../../lib/timeZone'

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

export type LessonFormat = 'in_person' | 'online'

// Only the fields the UI uses so far
export interface Lesson {
  id: number
  /** Null for a one-time lesson. */
  schedule_id: number | null
  student_id: string
  scheduled_date: string
  duration_mins: number
  status: LessonStatus
  notes: string | null
  lesson_format: LessonFormat
  online_link: string | null
  address: Address | null
}

export type DayOfWeek = 'sun' | 'mon' | 'tue' | 'wed' | 'thu' | 'fri' | 'sat'

/** A weekly lesson time. */
export interface Schedule {
  id: number
  student_id: string
  day_of_week: DayOfWeek
  /** Like 16:30, in its own timezone. */
  start_time: string
  timezone: string
  duration_mins: number
  /** The first day without a lesson, or null if it hasn't been stopped. */
  stops_on: string | null
}

export interface NewLesson {
  student_id: string
  scheduled_date: string
  timezone: string
  duration_mins: number
  lesson_format: LessonFormat
  online_link: string | null
  address: Address | null
}

export interface NewSchedule {
  student_id: string
  day_of_week: DayOfWeek
  start_time: string
  timezone: string
  /** Like 2027-01-06. */
  starts_on: string
  duration_mins: number
  lesson_format: LessonFormat
  default_online_link: string | null
  default_address: Address | null
}

/** Only send what changed. */
export type LessonChanges = Partial<{
  scheduled_date: string
  duration_mins: number
  lesson_format: LessonFormat
  online_link: string
  address: Address
  /** Null clears them. */
  notes: string | null
  /** Also changes the weekly lessons after this one. */
  include_future: boolean
}>

/** A month that doesn't have all of its weekly lessons yet. */
export interface MissingMonth {
  year: number
  month: number
  lessons: number
}

/** Includes startsAt but not endsAt. */
export const listLessons = (startsAt: Date, endsAt: Date) =>
  getJson<Lesson[]>('/lessons', {
    starts_at: toApiTime(startsAt),
    ends_at: toApiTime(endsAt),
  })

export const listLessonsMissingLocation = () =>
  getJson<Lesson[]>('/lessons/missing-location')

export const listMissingMonths = () =>
  getJson<MissingMonth[]>('/lessons/missing-months')

export async function createLessonsForMonth(year: number, month: number) {
  const { incomplete } = await sendJson<{ incomplete: boolean }>(
    'POST',
    '/lessons/month',
    { year, month },
  )
  if (incomplete) throw new Error("some lessons couldn't be created")
}

export const getLesson = (id: number) => getJson<Lesson>(`/lessons/${id}`)

/** Newest first. */
export const listStudentLessons = (studentId: string) =>
  getJson<Lesson[]>(`/students/${studentId}/lessons`)

/** Active students' weekly lesson times that haven't been stopped. */
export const listCurrentSchedules = () => getJson<Schedule[]>('/schedules')

/** Includes stopped ones. */
export const listStudentSchedules = (studentId: string) =>
  getJson<Schedule[]>(`/students/${studentId}/schedules`)

export const createLesson = (lesson: NewLesson) =>
  sendJson<Lesson>('POST', '/lessons', lesson)

/** Also creates the first lessons. */
export const createSchedule = (schedule: NewSchedule) =>
  sendJson<Schedule>('POST', '/schedules', schedule)

export const updateLesson = (id: number, changes: LessonChanges) =>
  sendJson<Lesson>('PATCH', `/lessons/${id}`, changes)

/** For a lesson that was added by mistake. Otherwise cancel it. */
export const deleteLesson = (id: number) => send('DELETE', `/lessons/${id}`)

export const cancelLesson = (id: number, reason: CancelReason) =>
  reason === 'no_show'
    ? sendJson<Lesson>('POST', `/lessons/${id}/no-show`)
    : sendJson<Lesson>('POST', `/lessons/${id}/cancel`, {
        cancelled_by: reason === 'cancelled_by_student' ? 'student' : 'teacher',
      })

/** Also stops the student's weekly schedules. */
export const cancelFutureLessons = (
  studentId: string,
  from: string,
  cancelledBy: 'student' | 'teacher',
) =>
  sendJson<{ cancelled: number }>('POST', `/students/${studentId}/lessons/cancel`, {
    from,
    cancelled_by: cancelledBy,
  })

export const reopenLesson = (id: number) =>
  sendJson<Lesson>('POST', `/lessons/${id}/reopen`)

export const setLessonLink = (id: number, link: string) =>
  send('PUT', `/lessons/${id}/link`, { link })

export const setLessonAddress = (id: number, address: Address) =>
  send('PUT', `/lessons/${id}/address`, address)
