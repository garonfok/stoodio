<script setup lang="ts">
import { computed } from 'vue'
import DateField from '../../components/DateField.vue'
import FormDialog from '../../components/FormDialog.vue'
import { formatCents } from '../../lib/format'
import { toApiTime } from '../../lib/timeZone'
import { describeOutcome, type Account } from './accounts'
import { updatePayment, type Payment, type PaymentStatus } from './api'
import { describePayment, isRequest, statusName } from './entries'
import { usePastDay } from './usePastDay'

const props = defineProps<{
  payment: Payment
  outcome: Exclude<PaymentStatus, 'pending'>
  account: Account
}>()
const emit = defineEmits<{ close: []; saved: [payment: Payment] }>()

const noun = computed(() => {
  if (props.payment.method === 'check') return 'check'
  return isRequest(props.payment) ? 'request' : 'payment'
})
const status = computed(() =>
  statusName(props.outcome, props.payment.method).toLowerCase(),
)

/** The money counts for the day a request was paid, not the day it was sent. */
const asksForDay = computed(() => noun.value === 'request' && props.outcome === 'cleared')
const { text: paidOn, error: paidOnError, read: readPaidOn } = usePastDay()

const effect = computed(() => {
  const { account, payment, outcome } = props
  const { balance_cents } = account.balance
  switch (outcome) {
    case 'cleared':
      return describeOutcome(account, balance_cents - payment.amount_cents)
    case 'bounced': {
      const stays = describeOutcome(account, balance_cents).replace('will', 'will still')
      return noun.value === 'request'
        ? `For a request they turned down, that expired, or that you took back. ${stays}`
        : stays
    }
    case 'refunded':
      return `For money you've given back. This updates your records, and doesn't send any money. What it paid for is still charged, so ${describeOutcome(account, balance_cents + payment.amount_cents)}`
  }
})

let result: Payment

async function save() {
  const receivedAt = asksForDay.value ? readPaidOn() : undefined
  if (receivedAt === null) return false
  result = await updatePayment(props.payment.id, {
    status: props.outcome,
    ...(receivedAt && { received_at: toApiTime(receivedAt) }),
  })
}
</script>

<template>
  <FormDialog
    :title="`Mark this ${noun} as ${status}?`"
    :submit-label="`Mark as ${status}`"
    close-label="Never mind"
    :required-note="asksForDay"
    :submit="save"
    @close="$emit('close')"
    @saved="emit('saved', result)"
  >
    <p class="what">
      {{ account.name }}, {{ formatCents(payment.amount_cents) }},
      {{ describePayment(payment) }}
    </p>
    <DateField v-if="asksForDay" v-model="paidOn" label="Paid on" :error="paidOnError" />
    <p>{{ effect }}</p>
    <p v-if="!asksForDay" class="undo">
      If this turns out to be wrong, you can change the status with Edit in Billings.
    </p>
  </FormDialog>
</template>

<style scoped>
.what {
  margin-top: -10px;
  color: var(--text-muted);
}

.undo {
  color: var(--text-strong);
}
</style>
