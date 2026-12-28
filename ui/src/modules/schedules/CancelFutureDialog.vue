<script setup lang="ts">
import { computed, ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { formatDay } from '../../lib/dates'
import { plural } from '../../lib/format'
import { cancelFutureLessons, type Lesson, type Schedule } from './api'
import { CANCEL_REASONS, startOf } from './lessons'

const props = defineProps<{
  studentName: string
  /** The lessons this will cancel, newest first. See upcomingFrom. */
  lessons: Lesson[]
  schedules: Schedule[]
}>()
defineEmits<{ close: []; saved: [] }>()

const cancelledBy = ref<'student' | 'teacher'>('student')

const first = computed(() => props.lessons[props.lessons.length - 1])
const isPlural = computed(() => props.lessons.length > 1)

const effect = computed(() => {
  const running = props.schedules.filter((schedule) => !schedule.stops_on).length
  const schedule = `weekly schedule${running > 1 ? 's' : ''}`
  return [
    `This cancels ${plural(props.lessons.length, 'lesson')}`,
    running ? ` and stops the ${schedule}. ` : '. ',
    isPlural.value
      ? "They stay on record and aren't charged."
      : "It stays on record and isn't charged.",
  ].join('')
})

async function save() {
  const { student_id, scheduled_date } = first.value
  await cancelFutureLessons(student_id, scheduled_date, cancelledBy.value)
}
</script>

<template>
  <FormDialog
    :title="`Cancel future lessons with ${studentName}?`"
    :submit-label="`Cancel ${plural(lessons.length, 'lesson')}`"
    :close-label="isPlural ? 'Keep lessons' : 'Keep lesson'"
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p class="when">From {{ formatDay(startOf(first)) }}</p>
    <p>{{ effect }}</p>
    <fieldset>
      <legend>Why {{ isPlural ? 'were they' : 'was it' }} cancelled?</legend>
      <label class="radio">
        <input v-model="cancelledBy" type="radio" value="student" data-autofocus />
        {{ CANCEL_REASONS.cancelled_by_student }}
      </label>
      <label class="radio">
        <input v-model="cancelledBy" type="radio" value="teacher" />
        {{ CANCEL_REASONS.cancelled_by_teacher }}
      </label>
    </fieldset>
  </FormDialog>
</template>

<style scoped>
.when {
  margin-top: -10px;
  color: var(--text-muted);
}
</style>
