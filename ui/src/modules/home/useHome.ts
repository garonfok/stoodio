import { ref, shallowRef } from 'vue'
import { addDays, startOfMonth, startOfWeek } from '../../lib/dates'
import { useAutoRefresh } from '../../lib/useAutoRefresh'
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
import { listStudents } from '../students/api'
import { useStudentNames } from '../students/useStudentNames'

/** How far ahead to look for the next teaching day. */
const LOOKAHEAD_DAYS = 28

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
  useAutoRefresh(load)

  const { nameOf, instrumentOf } = useStudentNames(() => data.value?.students)

  return { data, failed, saving, actionError, load, change, nameOf, instrumentOf }
}
