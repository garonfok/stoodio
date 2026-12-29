import { formatPhone, parsePhone } from '../../lib/phone'
import type { Contact, Student, StudentFields } from './api'

/** A student or a parent as they're typed into a form. */
export interface ContactInput {
  firstName: string
  lastName: string
  phone: string
  email: string
}

export type StudentInput = ContactInput & { instrument: string }

export const toContactInput = (contact?: Contact): ContactInput => ({
  firstName: contact?.first_name ?? '',
  lastName: contact?.last_name ?? '',
  phone: contact?.phone_number ? formatPhone(contact.phone_number) : '',
  email: contact?.email ?? '',
})

export const toStudentInput = (student?: Student): StudentInput => ({
  ...toContactInput(student),
  instrument: student?.instrument ?? '',
})

export const toContact = (input: ContactInput): Contact => ({
  first_name: input.firstName.trim(),
  last_name: input.lastName.trim() || null,
  phone_number: parsePhone(input.phone),
  email: input.email.trim() || null,
})

export const toStudentFields = (input: StudentInput): StudentFields => ({
  ...toContact(input),
  instrument: input.instrument.trim(),
})
