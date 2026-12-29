import { computed, ref, shallowRef } from 'vue'
import { listLessons, type Lesson } from '../schedules/api'
import { fullName, listStudents, type Student } from '../students/api'
import { lessonsIn, summarize, summarizeByWeek } from './metrics'
import { addDays, startOfWeek } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'
import { currentRange, PERIODS, previousRange, type Period } from './periods'

const TREND_WEEKS = 12

export const ALL_STUDENTS = 'all'

export function useReports() {
  const now = shallowRef(studioNow())
  const period = ref<Period>('month')
  const studentId = ref(ALL_STUDENTS)

  const students = shallowRef<Student[]>([])
  const lessons = shallowRef<Lesson[]>([])
  const status = ref<'loading' | 'ready' | 'error'>('loading')

  // Loads enough for every period at once, so changing a filter is instant
  async function load() {
    status.value = 'loading'
    now.value = studioNow()
    const starts = [
      addDays(startOfWeek(now.value), (1 - TREND_WEEKS) * 7),
      ...PERIODS.map(({ value }) => previousRange(value, now.value).start),
    ]
    const earliest = new Date(Math.min(...starts.map(Number)))

    try {
      ;[students.value, lessons.value] = await Promise.all([
        listStudents(),
        listLessons(earliest, addDays(now.value, 1)),
      ])
      status.value = 'ready'
    } catch (error) {
      console.error(error)
      status.value = 'error'
    }
  }

  const studentOptions = computed(() => [
    { value: ALL_STUDENTS, label: 'All students' },
    ...students.value.map((s) => ({ value: s.id, label: fullName(s) })),
  ])

  const selected = computed(() =>
    studentId.value === ALL_STUDENTS
      ? lessons.value
      : lessons.value.filter((l) => l.student_id === studentId.value),
  )
  const current = computed(() =>
    summarize(lessonsIn(selected.value, currentRange(period.value, now.value))),
  )
  const previous = computed(() =>
    summarize(lessonsIn(selected.value, previousRange(period.value, now.value))),
  )
  const weeks = computed(() =>
    summarizeByWeek(selected.value, now.value, TREND_WEEKS),
  )

  return { period, studentId, studentOptions, status, load, current, previous, weeks }
}
