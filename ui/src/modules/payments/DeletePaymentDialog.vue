<script setup lang="ts">
import FormDialog from '../../components/FormDialog.vue'
import { formatCents } from '../../lib/format'
import { describeOutcome, type Account } from './accounts'
import { voidPayment, type Payment } from './api'
import { describePayment } from './entries'

const props = defineProps<{ payment: Payment; account: Account }>()
defineEmits<{ close: []; saved: [] }>()

async function save() {
  await voidPayment(props.payment.id)
}
</script>

<template>
  <FormDialog
    title="Delete this payment?"
    submit-label="Delete payment"
    close-label="Keep payment"
    danger
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p class="what">
      {{ account.name }}, {{ formatCents(payment.amount_cents) }},
      {{ describePayment(payment) }}
    </p>
    <p>
      Only delete a payment that was recorded by mistake. If you gave the money back,
      refund it instead.
    </p>
    <p class="effect">
      <template v-if="payment.status === 'cleared'">
        {{ describeOutcome(account, account.balance.balance_cents + payment.amount_cents) }}
      </template>
      This can't be undone.
    </p>
  </FormDialog>
</template>

<style scoped>
.what {
  margin-top: -10px;
  color: var(--text-muted);
}

.effect {
  color: var(--text-strong);
}
</style>
