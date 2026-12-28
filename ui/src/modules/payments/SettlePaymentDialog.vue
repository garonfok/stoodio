<script setup lang="ts">
import FormDialog from '../../components/FormDialog.vue'
import { formatCents } from '../../lib/format'
import { bouncePayment, clearPayment, type Payment } from './api'

const props = defineProps<{
  payment: Payment
  studentName: string
  outcome: 'cleared' | 'bounced'
}>()
defineEmits<{ close: []; saved: [] }>()

const save = async () => {
  const settle = props.outcome === 'cleared' ? clearPayment : bouncePayment
  await settle(props.payment.id)
}
</script>

<template>
  <FormDialog
    :title="`Mark payment as ${outcome}?`"
    :submit-label="`Mark as ${outcome}`"
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p>
      {{ studentName }}, {{ formatCents(payment.amount_cents) }}. You can't change
      it back to pending.
    </p>
  </FormDialog>
</template>
