import { getJson } from '../../lib/http'

export interface Student {
  id: string
  first_name: string
  last_name: string | null
  instrument: string
  email: string | null
  is_active: boolean
  created_at: string
}

export const fullName = (student: Student) =>
  [student.first_name, student.last_name].filter(Boolean).join(' ')

/** In alphabetical order. */
export async function listStudents() {
  const students = await getJson<Student[]>('/students')
  return students.sort((a, b) => fullName(a).localeCompare(fullName(b)))
}
