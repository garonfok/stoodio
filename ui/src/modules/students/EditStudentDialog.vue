<script setup lang="ts">
import { ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { fullName, updateStudent, type Student } from './api'
import { toStudentFields, toStudentInput } from './forms'
import StudentFields from './StudentFields.vue'

const props = defineProps<{ student: Student }>()
defineEmits<{ close: []; saved: [] }>()

const input = ref(toStudentInput(props.student))

async function save() {
  await updateStudent(props.student.id, toStudentFields(input.value))
}
</script>

<template>
  <FormDialog
    :title="`Edit ${fullName(student)}`"
    submit-label="Save"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <StudentFields v-model="input" />
  </FormDialog>
</template>
