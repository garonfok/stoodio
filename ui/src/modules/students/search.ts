import { fullName, type Parent, type Student } from './api'

/** Ignores capitals and accents, so "nunez" finds Núñez. */
const simplify = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
    .trim()

const includes = (text: string, query: string) => simplify(text).includes(simplify(query))

const matchesStudent = (student: Student, query: string) =>
  includes(`${fullName(student)} ${student.instrument}`, query)

const findParent = (student: Student, query: string) =>
  student.parents.find((parent) => includes(fullName(parent), query))

export const matches = (student: Student, query: string) =>
  matchesStudent(student, query) || !!findParent(student, query)

const isReachable = ({ phone_number, email }: Student | Parent) => !!(phone_number || email)

/**
 * Whose contact details to show in the list: the first parent who has any, or
 * the student. If the student was found by another parent, it's that parent, to
 * show why.
 */
export function contactFor(student: Student, query: string) {
  const parent =
    (matchesStudent(student, query) ? undefined : findParent(student, query)) ??
    student.parents.find(isReachable)
  return { contact: parent ?? student, parent }
}
