import { addDays, startOfMonth, startOfWeek } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'
import { useLoader } from '../../lib/useLoader'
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

async function fetchHome() {
  const now = studioNow()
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
  // The clock moves lessons to done, and the API charges for them
  const loader = useLoader(fetchHome)
  return { ...loader, ...useStudentNames(() => loader.data.value?.students) }
}
