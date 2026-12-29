import { addDays } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'
import { useLoader } from '../../lib/useLoader'
import { listBalances, listStudentsWithoutBillingProfile } from '../payments/api'
import { listCurrentSchedules, listLessons } from '../schedules/api'
import { endOf, isCancelled } from '../schedules/lessons'
import { weeklyTimes } from '../schedules/weekly'
import { listStudents } from './api'

/** How far ahead to look for each student's next lesson. */
const LOOKAHEAD_DAYS = 365

async function fetchStudents() {
  const now = studioNow()
  const [students, schedules, lessons, balances, withoutBilling] = await Promise.all([
    listStudents(),
    listCurrentSchedules(),
    // Starts a day early to include one that's on now
    listLessons(addDays(now, -1), addDays(now, LOOKAHEAD_DAYS)),
    listBalances(),
    listStudentsWithoutBillingProfile(),
  ])

  const upcoming = lessons.filter((lesson) => endOf(lesson) > now && !isCancelled(lesson))
  return {
    now,
    rows: students.map((student) => {
      const isTheirs = ({ student_id }: { student_id: string }) => student_id === student.id
      const balance = balances.find(isTheirs)
      return {
        student,
        weekly: weeklyTimes(schedules.filter(isTheirs), now),
        // The lessons are in order, soonest first
        next: upcoming.find(isTheirs),
        balanceCents: balance?.balance_cents ?? 0,
        pendingCents: balance?.pending_cents ?? 0,
        needsBilling: withoutBilling.includes(student.id),
      }
    }),
  }
}

/** A student in the list. */
export type StudentRow = Awaited<ReturnType<typeof fetchStudents>>['rows'][number]

export const useStudents = () => useLoader(fetchStudents)
