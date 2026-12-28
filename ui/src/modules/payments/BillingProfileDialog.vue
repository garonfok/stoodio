<script setup lang="ts">
import { ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { createBillingProfile } from './api'

const props = defineProps<{ studentId: string; studentName: string }>()
defineEmits<{ close: []; saved: [] }>()

const rate = ref<number>()

const save = async () => {
  await createBillingProfile(props.studentId, Math.round(rate.value! * 100))
}
</script>

<template>
  <FormDialog
    :title="`Add billing profile for ${studentName}`"
    submit-label="Add profile"
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <label class="field">
      Rate per lesson ($)
      <input
        v-model.number="rate"
        type="number"
        inputmode="decimal"
        min="0"
        step="0.01"
        required
        data-autofocus
      />
    </label>
  </FormDialog>
</template>
