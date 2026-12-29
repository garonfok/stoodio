<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  IconAlertCircle,
  IconCalendar,
  IconCash,
  IconCheck,
  IconClock,
  IconPencil,
} from '@tabler/icons-vue'
import { formatShortDay, withYear } from '../../lib/dates'
import { parseApiTime } from '../../lib/timeZone'
import type { Account } from './accounts'
import type { Payment } from './api'
import DeletePaymentDialog from './DeletePaymentDialog.vue'
import { describePayment, isRequest, statusName } from './entries'
import EntryPanel from './EntryPanel.vue'
import PaymentDialog from './PaymentDialog.vue'
import SettlePaymentDialog from './SettlePaymentDialog.vue'

const props = defineProps<{ payment: Payment; account: Account; now: Date }>()
const emit = defineEmits<{
  close: []
  openAccount: []
  saved: [payment: Payment]
  deleted: []
}>()

const dayOf = (time: string) => {
  const date = parseApiTime(time)
  return withYear(formatShortDay(date), date, props.now)
}

const isCheck = computed(() => props.payment.method === 'check')
const isLost = computed(() => ['bounced', 'refunded'].includes(props.payment.status))

const statusText = computed(() => {
  const { status, method, settled_at } = props.payment
  const name = statusName(status, method)
  // Anything else is paid on the day it's received
  return isCheck.value && status === 'cleared' && settled_at
    ? `${name} ${dayOf(settled_at)}`
    : name
})

const effect = computed(() => {
  const balance = `${props.account.firstName}'s balance`
  const uncounted = `It doesn't count toward ${balance}`
  switch (props.payment.status) {
    case 'pending':
      return `${uncounted} until it${isCheck.value ? ' clears' : "'s paid"}.`
    case 'bounced':
      return `${uncounted}. If they pay again, record it as a new payment.`
    case 'refunded':
      return `You gave this back, so it doesn't count toward ${balance}.`
    default:
      return ''
  }
})

const ICONS = {
  pending: IconClock,
  cleared: IconCheck,
  bounced: IconAlertCircle,
  refunded: IconCheck,
}

type Dialog = 'edit' | 'cleared' | 'bounced' | 'refunded' | 'delete'
const dialog = ref<Dialog>()

function onSaved(payment: Payment) {
  dialog.value = undefined
  emit('saved', payment)
}
</script>

<template>
  <EntryPanel
    :account="account"
    kind="Payment"
    :cents="payment.amount_cents"
    :struck="isLost"
    @close="$emit('close')"
    @delete="dialog = 'delete'"
    @open-account="$emit('openAccount')"
  >
    <template #actions>
      <template v-if="payment.status === 'pending'">
        <button type="button" class="button button-primary" @click="dialog = 'cleared'">
          {{ statusName('cleared', payment.method) }}
        </button>
        <button type="button" class="button button-outline" @click="dialog = 'bounced'">
          {{ statusName('bounced', payment.method) }}
        </button>
      </template>
      <button
        type="button"
        class="button"
        aria-label="Edit payment"
        @click="dialog = 'edit'"
      >
        <IconPencil :size="14" :stroke="1.75" />
        Edit
      </button>
      <button
        v-if="payment.status === 'cleared'"
        type="button"
        class="button button-outline"
        @click="dialog = 'refunded'"
      >
        Refund
      </button>
    </template>

    <li>
      <IconCash :size="16" :stroke="1.75" />
      <strong>{{ describePayment(payment) }}</strong>
    </li>
    <li>
      <IconCalendar :size="16" :stroke="1.75" />
      {{ isRequest(payment) ? 'Sent' : 'Received' }} {{ dayOf(payment.received_at) }}
    </li>
    <li>
      <component
        :is="ICONS[payment.status]"
        :size="16"
        :stroke="1.75"
        :class="{ bad: payment.status === 'bounced' }"
      />
      <div>
        <strong>{{ statusText }}</strong>
        <p v-if="effect">{{ effect }}</p>
      </div>
    </li>
  </EntryPanel>

  <PaymentDialog
    v-if="dialog === 'edit'"
    :accounts="[account]"
    :payment="payment"
    @close="dialog = undefined"
    @saved="onSaved"
  />
  <DeletePaymentDialog
    v-else-if="dialog === 'delete'"
    :payment="payment"
    :account="account"
    @close="dialog = undefined"
    @saved="$emit('deleted')"
  />
  <SettlePaymentDialog
    v-else-if="dialog"
    :payment="payment"
    :outcome="dialog"
    :account="account"
    @close="dialog = undefined"
    @saved="onSaved"
  />
</template>

<style scoped>
li > .bad {
  color: var(--required);
}
</style>
