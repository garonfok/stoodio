<script setup lang="ts">
import FormDialog from '../../components/FormDialog.vue'
import { plural } from '../../lib/format'
import { deleteStudent, fullName, type Student } from './api'

defineProps<{
  student: Student
  /** How many booked lessons this will cancel. */
  bookedCount: number
}>()
defineEmits<{ close: []; saved: [] }>()
</script>

<template>
  <FormDialog
    :title="`Delete ${fullName(student)}?`"
    submit-label="Delete student"
    close-label="Keep student"
    danger
    :submit="() => deleteStudent(student.id)"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p class="when">For a student added by mistake</p>
    <p>
      If they've stopped lessons, mark them inactive instead, so their page and history stay
      here.
    </p>
    <p class="effect">
      <template v-if="bookedCount">
        This also cancels {{ plural(bookedCount, 'upcoming lesson') }}, and can't be undone.
      </template>
      <template v-else>This can't be undone.</template>
    </p>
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
