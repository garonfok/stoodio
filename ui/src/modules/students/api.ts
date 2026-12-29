import { getJson, send, sendJson } from '../../lib/http'

/** How to reach a student or a parent. */
export interface Contact {
  first_name: string
  last_name: string | null
  /** Like +12135550101. See formatPhone. */
  phone_number: string | null
  email: string | null
}

export interface Parent extends Contact {
  id: string
}

export interface Student extends Contact {
  id: string
  instrument: string
  notes: string | null
  is_active: boolean
  /** The first is the primary contact. */
  parents: Parent[]
  created_at: string
}

export type StudentFields = Contact & { instrument: string }

export const fullName = (person: Pick<Contact, 'first_name' | 'last_name'>) =>
  [person.first_name, person.last_name].filter(Boolean).join(' ')

/** In alphabetical order. */
export async function listStudents() {
  const students = await getJson<Student[]>('/students')
  return students.sort((a, b) => fullName(a).localeCompare(fullName(b)))
}

export const getStudent = (id: string) => getJson<Student>(`/students/${id}`)

export const createStudent = (student: StudentFields) =>
  sendJson<Student>('POST', '/students', student)

/** Only send what changed. Null notes clear them. */
export const updateStudent = (
  id: string,
  changes: Partial<StudentFields & Pick<Student, 'notes'>>,
) => sendJson<Student>('PATCH', `/students/${id}`, changes)

/** Marking a student inactive cancels their lessons and stops their weekly ones. */
export const setStudentActive = (id: string, isActive: boolean) =>
  sendJson('POST', `/students/${id}/status`, { is_active: isActive })

/** For a student who was added by mistake. Otherwise mark them inactive. */
export const deleteStudent = (id: string) => send('DELETE', `/students/${id}`)

/** Goes after the student's other parents. */
export const addParent = (studentId: string, parent: Contact) =>
  sendJson<Parent>('POST', `/students/${studentId}/parents`, parent)

export const updateParent = (id: string, parent: Contact) =>
  sendJson<Parent>('PATCH', `/parents/${id}`, parent)

export const removeParent = (studentId: string, parentId: string) =>
  send('DELETE', `/students/${studentId}/parents/${parentId}`)

/** Needs all of the student's parents, primary contact first. */
export const setParentOrder = (studentId: string, parentIds: string[]) =>
  send('PUT', `/students/${studentId}/parents/order`, { parent_ids: parentIds })
