<script setup lang="ts">
import { computed } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { formatDay, formatTime } from '../../lib/dates'
import { deleteLesson, type Lesson } from './api'
import { startOf } from './lessons'

const props = defineProps<{
  lesson: Lesson
  studentName: string
  /** A lesson is charged once it's done. */
  done: boolean
}>()
defineEmits<{ close: []; saved: [] }>()

const effect = computed(() => {
  const extras = [props.done && 'charge', props.lesson.notes && 'notes']
    .filter(Boolean)
    .join(' and ')
  return extras
    ? `This also removes its ${extras}, and can't be undone.`
    : "This can't be undone."
})
</script>

<template>
  <FormDialog
    :title="`Delete lesson with ${studentName}?`"
    submit-label="Delete lesson"
    close-label="Keep lesson"
    danger
    :submit="() => deleteLesson(lesson.id)"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p class="when">
      {{ formatDay(startOf(lesson)) }} at {{ formatTime(startOf(lesson)) }}
    </p>
    <p>
      Only delete a lesson that was added by mistake. If it was planned but didn't happen,
      cancel it instead, so it stays on record.
    </p>
    <p class="effect">{{ effect }}</p>
  </FormDialog>
</template>

<style scoped>
.when {
  margin-top: -10px;
  color: var(--text-muted);
}

.effect {
  color: var(--text-strong);
}
</style>
