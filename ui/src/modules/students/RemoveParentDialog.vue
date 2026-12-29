<script setup lang="ts">
import FormDialog from '../../components/FormDialog.vue'
import { fullName, removeParent, type Parent, type Student } from './api'

defineProps<{ student: Student; parent: Parent }>()
defineEmits<{ close: []; saved: [] }>()
</script>

<template>
  <FormDialog
    :title="`Remove ${fullName(parent)}?`"
    submit-label="Remove parent"
    close-label="Keep parent"
    danger
    :submit="() => removeParent(student.id, parent.id)"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p>
      This removes them and their contact details from {{ fullName(student) }}'s page, and
      can't be undone.
    </p>
  </FormDialog>
</template>
