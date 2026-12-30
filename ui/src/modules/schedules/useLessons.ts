import { computed, ref, watch } from 'vue'
import { addDays, startOfMonth, startOfWeek } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'
import { useLoader } from '../../lib/useLoader'
import { listStudents } from '../students/api'
import { useStudentNames } from '../students/useStudentNames'
import { getLesson, listLessons, listMissingMonths, type Lesson } from './api'
import { startOf } from './lessons'

export type Range = 'week' | 'month'

export interface Period {
  range: Range
  from: Date
  /** The first day after it. */
  to: Date
}

/** Starts at a lesson if there is one, or this week. */
export function useLessons(initialLesson?: Lesson) {
  const range = ref<Range>('week')
  /** Any day in the week or month that's showing. */
  const date = ref(initialLesson ? startOf(initialLesson) : studioNow())
  const selectedId = ref(initialLesson?.id)

  const period = computed((): Period => {
    if (range.value === 'week') {
      const from = startOfWeek(date.value)
      return { range: 'week', from, to: addDays(from, 7) }
    }
    return {
      range: 'month',
      from: startOfMonth(date.value),
      to: startOfMonth(date.value, 1),
    }
  })

  async function fetchLessons() {
    const { from, to } = period.value
    const id = selectedId.value
    const now = studioNow()
    const [students, lessons, missingMonths] = await Promise.all([
      listStudents(),
      // A month also shows the days around it that finish its weeks
      listLessons(startOfWeek(from), addDays(startOfWeek(addDays(to, -1)), 7)),
      listMissingMonths(),
    ])
    // The open lesson can be in a week or month that isn't showing anymore
    const isShowing = lessons.some((lesson) => lesson.id === id)
    const opened =
      id === undefined || isShowing
        ? undefined
        : await getLesson(id).catch(() => undefined)
    return { now, from, students, lessons, missingMonths, opened }
  }

  const isCurrent = ({ from }: { from: Date }) =>
    from.getTime() === period.value.from.getTime()

  const { data, failed, saving, actionError, load, change } = useLoader(
    fetchLessons,
    isCurrent,
  )
  watch(period, load)

  /** False while the lessons are still for the last week or month. */
  const isLoaded = computed(() => !!data.value && isCurrent(data.value))

  const selected = computed(() => {
    if (selectedId.value === undefined) return undefined
    return [...(data.value?.lessons ?? []), data.value?.opened].find(
      (lesson) => lesson?.id === selectedId.value,
    )
  })

  return {
    range,
    date,
    period,
    selectedId,
    selected,
    data,
    isLoaded,
    failed,
    saving,
    actionError,
    load,
    change,
    ...useStudentNames(() => data.value?.students),
  }
}
