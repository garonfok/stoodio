import { ref, watch } from 'vue'
import { isSameDay, parseDateInput, toDateInput } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'

/** A day that isn't in the future, as it's typed into a DateField. */
export function usePastDay(initial = studioNow()) {
  const text = ref(toDateInput(initial))
  const error = ref('')
  watch(text, () => (error.value = ''))

  /** Null if it isn't allowed. */
  function read() {
    const now = studioNow()
    const day = parseDateInput(text.value)
    if (!day || day > now) {
      error.value = day
        ? "Choose a day that isn't in the future."
        : 'Enter a date as YYYY/MM/DD, like 2027/01/06.'
      return null
    }
    // Only the day is known, so an earlier one counts as noon
    if (isSameDay(day, now)) return now
    day.setHours(12)
    return day
  }

  return { text, error, read }
}
