<script setup lang="ts">
import { ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { useSettings } from '../settings/useSettings'
import { saveBilling, toBillingInput, type Billing } from './billing'
import BillingFields from './BillingFields.vue'

const props = defineProps<{
  studentId: string
  studentName: string
  /** Leave it out to set billing up. */
  billing?: Billing
}>()
defineEmits<{ close: []; saved: [] }>()

const input = ref(toBillingInput(props.billing, useSettings().default_rate_cents))
</script>

<template>
  <FormDialog
    :title="`Billing for ${studentName}`"
    submit-label="Save"
    required-note
    :submit="() => saveBilling(studentId, input)"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <BillingFields v-model="input" :methods="billing?.methods" />
  </FormDialog>
</template>
