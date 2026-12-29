import { computed, ref, watch } from 'vue'
import { addDays, parseApiDate, startOfMonth } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'
import { useLoader } from '../../lib/useLoader'
import { listLessons, type Lesson } from '../schedules/api'
import { listStudents } from '../students/api'
import { toAccount } from './accounts'
import {
  listBalances,
  listBillingProfiles,
  listCharges,
  listPayments,
  listPendingPayments,
  type Charge,
} from './api'
import { isLesson } from './entries'

export type Tab = 'balances' | 'payments' | 'charges'

/** The lessons that charges are for, which know what time they were. */
async function listLessonsFor(charges: Charge[]): Promise<Lesson[]> {
  // Newest first
  const dates = charges.filter(isLesson).map((charge) => parseApiDate(charge.charge_date))
  if (!dates.length) return []
  // A day extra on both sides, in case a lesson was in another time zone
  return listLessons(addDays(dates.at(-1)!, -1), addDays(dates[0], 2))
}

export function useBillings() {
  const tab = ref<Tab>('balances')
  /** The first day of the month that's showing. */
  const month = ref(startOfMonth(studioNow()))
  const query = ref('')
  const isSearching = computed(() => !!query.value.trim())

  /** What to load. Balances always are. A search looks through every month. */
  const view = computed(() => ({
    tab: tab.value,
    range: isSearching.value
      ? undefined
      : { from: month.value, to: startOfMonth(month.value, 1) },
  }))

  async function fetchBillings() {
    const now = studioNow()
    const requested = view.value
    const { range } = requested
    const [students, balances, profiles, pending, payments, charges] = await Promise.all([
      listStudents(),
      listBalances(),
      listBillingProfiles(),
      listPendingPayments(),
      requested.tab === 'payments' ? listPayments(range) : [],
      requested.tab === 'charges' ? listCharges(range) : [],
    ])
    const lessons = await listLessonsFor(charges)

    const ids = new Set([
      ...students.map(({ id }) => id),
      // Deleted students can still owe something
      ...balances.map(({ student_id }) => student_id),
    ])
    const accounts = [...ids].map((id) => {
      const profile = profiles.find(({ student_id }) => student_id === id)
      return toAccount(id, {
        student: students.find((student) => student.id === id),
        balance: balances.find(({ student_id }) => student_id === id),
        rateCents: profile?.default_rate_cents,
        usualMethod: profile?.preferred_payment_method ?? undefined,
      })
    })
    return {
      now,
      view: requested,
      accounts: accounts.sort((a, b) => a.name.localeCompare(b.name)),
      pending,
      payments,
      charges,
      lessons: new Map(lessons.map((lesson) => [String(lesson.id), lesson])),
    }
  }

  const { data, failed, load } = useLoader(
    fetchBillings,
    (loaded) => loaded.view === view.value,
  )
  watch(view, load)

  /** False while the payments or charges are still for something else. */
  const isLoaded = computed(() => data.value?.view === view.value)

  const accountsById = computed(
    () => new Map(data.value?.accounts.map((account) => [account.studentId, account])),
  )
  const accountOf = (studentId: string) =>
    accountsById.value.get(studentId) ?? toAccount(studentId, {})

  return { tab, month, query, isSearching, data, isLoaded, failed, load, accountOf }
}
