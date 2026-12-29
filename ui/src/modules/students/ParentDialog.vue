<script setup lang="ts">
import { ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { addParent, fullName, updateParent, type Parent, type Student } from './api'
import ContactFields from './ContactFields.vue'
import { toContact, toContactInput } from './forms'

const props = defineProps<{
  student: Student
  /** The parent to edit. Leave it out to add one. */
  parent?: Parent
}>()
defineEmits<{ close: []; saved: []; remove: [] }>()

const input = ref(toContactInput(props.parent))

async function save() {
  const contact = toContact(input.value)
  if (props.parent) await updateParent(props.parent.id, contact)
  else await addParent(props.student.id, contact)
}
</script>

<template>
  <FormDialog
    :title="parent ? `Edit ${fullName(parent)}` : `Add parent for ${fullName(student)}`"
    :submit-label="parent ? 'Save' : 'Add parent'"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <ContactFields v-model="input" must-be-reachable />
    <button v-if="parent" type="button" class="remove link" @click="$emit('remove')">
      Remove this parent
    </button>
  </FormDialog>
</template>

<style scoped>
.remove {
  justify-self: start;
  text-decoration-line: underline;
}

@media (max-width: 767px) {
  .remove {
    min-height: 44px;
  }
}
</style>
