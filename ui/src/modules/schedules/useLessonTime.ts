import { ref, watch } from 'vue'
import { INVALID_DATE, parseDateInput, toDateInput, toTimeInput } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'

/** Where to start when adding a lesson. */
export function nextHour() {
  const start = studioNow()
  start.setHours(start.getHours() + 1, 0, 0, 0)
  return start
}

/** When a lesson is, as it's typed into LessonTimeFields. */
export function useLessonTime(
  initialStart: Date,
  initialDuration: number,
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
      dateError.value = INVALID_DATE
      return null
    }
    const [hours, minutes] = time.value.split(':').map(Number)
    day.setHours(hours, minutes)
    const isUnchanged = exists && day.getTime() === initialStart.getTime()
    if (!isUnchanged && day <= studioNow()) {
      timeError.value = "Choose a time that hasn't passed. Lessons are added in advance."
      return null
    }
    return day
  }

  return { date, time, duration, dateError, timeError, readStart }
}
