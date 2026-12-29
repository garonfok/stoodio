<script setup lang="ts">
import { computed, ref } from 'vue'
import PanelCard from '../../components/PanelCard.vue'
import { formatShortDay, withYear } from '../../lib/dates'
import { formatCents } from '../../lib/format'
import { parseApiTime } from '../../lib/timeZone'
import type { Account } from './accounts'
import type { Payment } from './api'
import { describePayment, isRequest, statusName } from './entries'
import SettlePaymentDialog from './SettlePaymentDialog.vue'

const props = defineProps<{
  /** Whichever has waited longest comes first. */
  payments: Payment[]
  now: Date
  accountOf: (studentId: string) => Account
}>()
const emit = defineEmits<{ saved: [payment: Payment] }>()

const totalCents = computed(() =>
  props.payments.reduce((total, payment) => total + payment.amount_cents, 0),
)

const settling = ref<{ payment: Payment; outcome: 'cleared' | 'bounced' }>()

function describe(payment: Payment) {
  const date = parseApiTime(payment.received_at)
  const verb = isRequest(payment) ? 'sent' : 'received'
  const day = withYear(formatShortDay(date), date, props.now)
  return `${describePayment(payment)}, ${verb} ${day}`
}

const nameOf = (payment: Payment) =>
  `${props.accountOf(payment.student_id).name}, ${formatCents(payment.amount_cents)}`

function onSaved(payment: Payment) {
  settling.value = undefined
  emit('saved', payment)
}
</script>

<template>
  <PanelCard title="Pending" :note="formatCents(totalCents)">
    <ul>
      <li v-for="payment in payments" :key="payment.id">
        <div class="text">
          <h3>{{ nameOf(payment) }}</h3>
          <p>{{ describe(payment) }}</p>
        </div>
        <div class="actions">
          <button
            v-for="outcome in ['cleared', 'bounced'] as const"
            :key="outcome"
            type="button"
            class="button"
            :class="{ 'button-outline': outcome === 'bounced' }"
            :aria-label="`${statusName(outcome, payment.method)}: ${nameOf(payment)}`"
            @click="settling = { payment, outcome }"
          >
            {{ statusName(outcome, payment.method) }}
          </button>
        </div>
      </li>
    </ul>
  </PanelCard>

  <SettlePaymentDialog
    v-if="settling"
    :payment="settling.payment"
    :outcome="settling.outcome"
    :account="accountOf(settling.payment.student_id)"
    @close="settling = undefined"
    @saved="onSaved"
  />
</template>

<style scoped>
li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 16px;
  padding: 10px 14px;
}

li + li {
  border-top: 1px solid var(--border);
}

.text {
  flex: 1 1 200px;
  min-width: 0;
}

h3 {
  font-weight: 500;
}

.text p {
  color: var(--text-muted);
}

.actions {
  display: flex;
  gap: 8px;
}

@media (max-width: 767px) {
  .actions {
    width: 100%;
  }

  .actions .button {
    flex: 1;
    justify-content: center;
  }
}
</style>
