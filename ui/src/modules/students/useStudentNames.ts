import { computed } from 'vue'
import { fullName, type Student } from './api'

/** Lessons and balances still have the ids of deleted students. */
export function useStudentNames(students: () => Student[] | undefined) {
  const byId = computed(
    () => new Map(students()?.map((student) => [student.id, student])),
  )
  const nameOf = (studentId: string) => {
    const student = byId.value.get(studentId)
    return student ? fullName(student) : 'Deleted student'
  }
  const instrumentOf = (studentId: string) => byId.value.get(studentId)?.instrument
  return { nameOf, instrumentOf }
}
