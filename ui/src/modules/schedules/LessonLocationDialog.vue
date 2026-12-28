<script setup lang="ts">
import { reactive, ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { setLessonAddress, setLessonLink, type Lesson } from './api'

const props = defineProps<{ lesson: Lesson; studentName: string }>()
defineEmits<{ close: []; saved: [] }>()

const online = props.lesson.lesson_format === 'online'
const link = ref('')
const address = reactive({
  name: '',
  line_1: '',
  line_2: '',
  locality: '',
  administrative_area: '',
  postal_code: '',
})

const save = () =>
  online
    ? setLessonLink(props.lesson.id, link.value.trim())
    : setLessonAddress(props.lesson.id, {
        name: address.name.trim() || null,
        line_1: address.line_1.trim(),
        line_2: address.line_2.trim() || null,
        locality: address.locality.trim(),
        administrative_area: address.administrative_area.trim().toUpperCase(),
        postal_code: address.postal_code.trim() || null,
      })
</script>

<template>
  <FormDialog
    :title="`${online ? 'Add link' : 'Add address'} for ${studentName}`"
    submit-label="Save"
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <label v-if="online" class="field">
      Lesson link
      <input
        v-model="link"
        type="url"
        required
        placeholder="https://"
        data-autofocus
      />
    </label>
    <template v-else>
      <label class="field">
        Name (optional)
        <input v-model="address.name" data-autofocus />
      </label>
      <label class="field">
        Address
        <input v-model="address.line_1" required />
      </label>
      <label class="field">
        Apartment or suite (optional)
        <input v-model="address.line_2" />
      </label>
      <label class="field">
        City
        <input v-model="address.locality" required />
      </label>
      <div class="field-row">
        <label class="field">
          State
          <input
            v-model="address.administrative_area"
            required
            pattern="[A-Za-z]{2}"
            maxlength="2"
            placeholder="CA"
          />
        </label>
        <label class="field">
          ZIP code (optional)
          <input v-model="address.postal_code" />
        </label>
      </div>
    </template>
  </FormDialog>
</template>
