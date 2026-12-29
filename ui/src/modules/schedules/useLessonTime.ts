import { ref, watch } from 'vue'
import { parseDateInput, toDateInput, toTimeInput } from '../../lib/dates'

/** When a lesson is, as it's typed into LessonTimeFields. */
export function useLessonTime(
  initialStart: Date,
  initialDuration = 60,
  /** Whether the lesson already exists, so its own time can be in the past. */
  exists = false,
) {
  const date = ref(toDateInput(initialStart))
  const time = ref(toTimeInput(initialStart))
  const duration = ref(initialDuration)

  const dateError = ref('')
  const timeError = ref('')
  watch([date, time], () => {
    dateError.value = ''
    timeError.value = ''
  })

  /** When the lesson starts, or null if the date or time isn't allowed. */
  function readStart() {
    const day = parseDateInput(date.value)
    if (!day) {
      dateError.value = 'Enter a date as YYYY/MM/DD, like 2027/01/06.'
      return null
    }
    const [hours, minutes] = time.value.split(':').map(Number)
    day.setHours(hours, minutes)
    const isUnchanged = exists && day.getTime() === initialStart.getTime()
    if (!isUnchanged && day <= new Date()) {
      timeError.value = "Choose a time that hasn't passed. Lessons are added in advance."
      return null
    }
    return day
  }

  return { date, time, duration, dateError, timeError, readStart }
}
