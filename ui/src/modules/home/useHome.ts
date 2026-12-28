import { computed, onMounted, onUnmounted, ref, shallowRef } from 'vue'
import { addDays, startOfMonth, startOfWeek } from '../../lib/dates'
import {
  getReceivedCents,
  listBalances,
  listPendingPayments,
  listStudentsWithoutBillingProfile,
} from '../payments/api'
import {
  listLessons,
  listLessonsMissingLocation,
  listMissingMonths,
} from '../schedules/api'
import { fullName, listStudents } from '../students/api'

/** How far ahead to look for the next teaching day. */
const LOOKAHEAD_DAYS = 28

const REFRESH_MS = 60_000

async function fetchHome(now: Date) {
  const thisMonth = startOfMonth(now)
  const [
    students,
    lessons,
    balances,
    pendingPayments,
    receivedThisMonth,
    receivedLastMonth,
    missingProfiles,
    missingLocations,
    missingMonths,
  ] = await Promise.all([
    listStudents(),
    listLessons(startOfWeek(now), addDays(now, LOOKAHEAD_DAYS)),
    listBalances(),
    listPendingPayments(),
    getReceivedCents(thisMonth, startOfMonth(now, 1)),
    getReceivedCents(startOfMonth(now, -1), thisMonth),
    listStudentsWithoutBillingProfile(),
    listLessonsMissingLocation(),
    listMissingMonths(),
  ])
  return {
    now,
    students,
    lessons,
    balances,
    pendingPayments,
    receivedThisMonth,
    receivedLastMonth,
    missingProfiles,
    missingLocations,
    missingMonths,
  }
}

export type HomeData = Awaited<ReturnType<typeof fetchHome>>

export function useHome() {
  const data = shallowRef<HomeData>()
  const failed = ref(false)
  const saving = ref(false)
  const actionError = ref('')
  let latest = 0

  async function load() {
    const request = ++latest
    try {
      const result = await fetchHome(new Date())
      // A newer request may have finished first
      if (request !== latest) return
      data.value = result
      failed.value = false
    } catch (error) {
      console.error(error)
      // If only a refresh failed, keep showing what's already there
      if (request === latest) failed.value = !data.value
    }
  }

  /** Makes a change and then reloads, because one change affects many cards. */
  async function change(action: () => Promise<unknown>) {
    saving.value = true
    actionError.value = ''
    try {
      await action()
    } catch (error) {
      actionError.value = `That didn't work: ${(error as Error).message}`
    }
    await load()
    saving.value = false
  }

  // The clock moves lessons to done, and the API charges for them
  const refreshIfVisible = () => {
    if (!document.hidden) void load()
  }
  let timer: number | undefined
  onMounted(() => {
    void load()
    timer = window.setInterval(refreshIfVisible, REFRESH_MS)
    document.addEventListener('visibilitychange', refreshIfVisible)
  })
  onUnmounted(() => {
    window.clearInterval(timer)
    document.removeEventListener('visibilitychange', refreshIfVisible)
  })

  const studentsById = computed(
    () => new Map(data.value?.students.map((student) => [student.id, student])),
  )
  // Lessons and balances still have the ids of deleted students
  const nameOf = (studentId: string) => {
    const student = studentsById.value.get(studentId)
    return student ? fullName(student) : 'Deleted student'
  }
  const instrumentOf = (studentId: string) =>
    studentsById.value.get(studentId)?.instrument

  return { data, failed, saving, actionError, load, change, nameOf, instrumentOf }
}
