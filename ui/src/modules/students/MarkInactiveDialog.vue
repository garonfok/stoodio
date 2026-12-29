<script setup lang="ts">
import { computed } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { formatCents, plural } from '../../lib/format'
import { fullName, setStudentActive, type Student } from './api'

const props = defineProps<{
  student: Student
  /** How many booked lessons this will cancel. */
  bookedCount: number
  weeklyCount: number
  balanceCents: number
}>()
defineEmits<{ close: []; saved: [] }>()

const effect = computed(() => {
  const { bookedCount, weeklyCount } = props
  const stops = weeklyCount
    ? `stops the weekly lesson${weeklyCount > 1 ? 's' : ''}`
    : ''
  if (!bookedCount) {
    return `They have no upcoming lessons to cancel.${stops && ` This also ${stops}.`}`
  }
  return [
    `This cancels ${plural(bookedCount, 'upcoming lesson')}${stops && ` and ${stops}`}.`,
    bookedCount > 1
      ? "They stay on record as cancelled by student, and aren't charged."
      : "It stays on record as cancelled by student, and isn't charged.",
  ].join(' ')
})

async function save() {
  await setStudentActive(props.student.id, false)
}
</script>

<template>
  <FormDialog
    :title="`Mark ${fullName(student)} inactive?`"
    submit-label="Mark inactive"
    close-label="Keep active"
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p class="when">For a student who has stopped lessons</p>
    <p>{{ effect }}</p>
    <p v-if="balanceCents > 0">
      {{ student.first_name }} still owes {{ formatCents(balanceCents) }}. You can still
      record payments.
    </p>
  </FormDialog>
</template>

<style scoped>
.when {
  margin-top: -10px;
  color: var(--text-muted);
}
</style>
