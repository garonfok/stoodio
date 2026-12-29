import { studioNow } from '../../lib/timeZone'
import { useLoader } from '../../lib/useLoader'
import {
  getStudentBalance,
  listStudentCharges,
  listStudentPayments,
} from '../payments/api'
import { getBilling } from '../payments/billing'
import { listCurrentSchedules, listStudentLessons } from '../schedules/api'
import { getStudent } from './api'

/** Everything on a student's page. */
export function useStudent(id: string) {
  return useLoader(async () => {
    const now = studioNow()
    const [student, schedules, lessons, balance, charges, payments, billing] =
      await Promise.all([
        getStudent(id),
        listCurrentSchedules(),
        listStudentLessons(id),
        getStudentBalance(id),
        listStudentCharges(id),
        listStudentPayments(id),
        getBilling(id),
      ])
    return {
      now,
      student,
      schedules: schedules.filter((schedule) => schedule.student_id === id),
      lessons,
      balance,
      charges,
      payments,
      billing,
    }
  })
}
