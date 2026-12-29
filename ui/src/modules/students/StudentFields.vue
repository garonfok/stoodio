<script setup lang="ts">
import ContactFields from './ContactFields.vue'
import type { StudentInput } from './forms'

const student = defineModel<StudentInput>({ required: true })
</script>

<template>
  <ContactFields v-model="student">
    <label class="field">
      <span class="required">Instrument</span>
      <input v-model="student.instrument" autocomplete="off" maxlength="100" required />
    </label>
  </ContactFields>
</template>
