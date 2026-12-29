import { toApiDate, toTimeInput } from '../../lib/dates'
import { getStudioZone, toApiTime } from '../../lib/timeZone'
import {
  createLesson,
  createSchedule,
  listStudentLessons,
  type Address,
  type DayOfWeek,
  type Lesson,
} from './api'

export interface LessonInput {
  studentId: string
  startsAt: Date
  duration: number
  weekly: boolean
  online: boolean
  link: string | null
  address: Address | null
}

const DAY_KEYS: DayOfWeek[] = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat']

/** Returns the lesson, or the first one if it's weekly. */
export async function addLesson(input: LessonInput) {
  const common = {
    student_id: input.studentId,
    timezone: getStudioZone(),
    duration_mins: input.duration,
    lesson_format: input.online ? 'online' : 'in_person',
  } as const

  if (!input.weekly) {
    return createLesson({
      ...common,
      scheduled_date: toApiTime(input.startsAt),
      online_link: input.link,
      address: input.address,
    })
  }

  const schedule = await createSchedule({
    ...common,
    day_of_week: DAY_KEYS[input.startsAt.getDay()],
    start_time: toTimeInput(input.startsAt),
    starts_on: toApiDate(input.startsAt),
    default_online_link: input.link,
    default_address: input.address,
  })
  // It's saved now, so a problem here shouldn't look like it wasn't
  const lessons = await listStudentLessons(input.studentId).catch((): Lesson[] => [])
  // The list is newest first, so the last one is the schedule's first lesson
  return lessons.filter((lesson) => lesson.schedule_id === schedule.id).at(-1)
}
