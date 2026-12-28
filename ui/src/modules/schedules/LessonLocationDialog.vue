<script setup lang="ts">
import { ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { toAddress, toAddressInput } from './address'
import AddressFields from './AddressFields.vue'
import { setLessonAddress, setLessonLink, type Lesson } from './api'

const props = defineProps<{ lesson: Lesson; studentName: string }>()
defineEmits<{ close: []; saved: [] }>()

const online = props.lesson.lesson_format === 'online'
const link = ref('')
const address = ref(toAddressInput(null))

const save = () =>
  online
    ? setLessonLink(props.lesson.id, link.value.trim())
    : setLessonAddress(props.lesson.id, toAddress(address.value))
</script>

<template>
  <FormDialog
    :title="`${online ? 'Add link' : 'Add address'} for ${studentName}`"
    submit-label="Save"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <label v-if="online" class="field">
      <span class="required">Lesson link</span>
      <input
        v-model="link"
        type="url"
        required
        placeholder="https://"
        data-autofocus
      />
    </label>
    <AddressFields v-else v-model="address" />
  </FormDialog>
</template>
