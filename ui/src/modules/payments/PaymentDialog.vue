<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import DateField from '../../components/DateField.vue'
import FormDialog from '../../components/FormDialog.vue'
import { toDateInput } from '../../lib/dates'
import { formatCents } from '../../lib/format'
import { parseApiTime, studioNow, toApiTime } from '../../lib/timeZone'
import { describeOutcome, describeStanding, type Account } from './accounts'
import {
  newKey,
  recordPayment,
  updatePayment,
  type Method,
  type Payment,
  type PaymentChanges,
  type PaymentStatus,
} from './api'
import { METHODS } from './billing'
import { isRequest, statusName } from './entries'
import { usePastDay } from './usePastDay'

const props = defineProps<{
  /** Who it can be from. If there's only one, there's nothing to choose. */
  accounts: Account[]
  /** The payment to edit. Leave it out to record one. */
  payment?: Payment
}>()
const emit = defineEmits<{ close: []; saved: [payment: Payment] }>()

// The payment can change while this is open, but the form shouldn't
const editing = props.payment
const isFixed = props.accounts.length === 1

const studentId = ref(isFixed ? props.accounts[0].studentId : '')
const account = computed(() =>
  props.accounts.find((option) => option.studentId === studentId.value),
)

const amount = ref<number | ''>(editing ? editing.amount_cents / 100 : '')
const method = ref<Method>(editing?.method ?? 'cash')
const status = ref<PaymentStatus>(editing?.status ?? 'cleared')
const reference = ref(editing?.external_reference ?? '')
const receivedAt = editing ? parseApiTime(editing.received_at) : studioNow()
const { text: date, error: dateError, read: readDate } = usePastDay(receivedAt)

/** A check takes a while to clear. Anything else is usually here already. */
const usualStatus = () => (method.value === 'check' ? 'pending' : 'cleared')

if (!editing) {
  watch(
    account,
    (chosen) => {
      if (!chosen) return
      const { balance_cents, pending_cents } = chosen.balance
      const due = balance_cents - pending_cents
      amount.value = due > 0 ? due / 100 : ''
      method.value = chosen.usualMethod?.method ?? 'cash'
      status.value = usualStatus()
    },
    { immediate: true },
  )
}

watch(method, () => {
  if (!editing) status.value = usualStatus()
  // There's no waiting for cash
  else if (method.value === 'cash' && status.value !== 'refunded') status.value = 'cleared'
})

// A request that got paid needs the day it was paid, not the day it was sent
watch(status, () => {
  if (!editing || !isRequest(editing)) return
  date.value = toDateInput(status.value === 'cleared' ? studioNow() : receivedAt)
})

const statuses = computed((): PaymentStatus[] => {
  if (!editing) return method.value === 'cash' ? [] : ['cleared', 'pending']
  if (method.value === 'cash') return ['cleared', 'refunded']
  return ['pending', 'cleared', 'bounced', 'refunded']
})

const isCheck = computed(() => method.value === 'check')
const isAsking = computed(() =>
  isRequest({ method: method.value, status: status.value }),
)

const amountCents = computed(() => Math.round(Number(amount.value) * 100))

/** What saving does to the balance, if it does anything. */
const outcome = computed(() => {
  if (!account.value) return ''
  const before = account.value.balance.balance_cents
  const removed = editing?.status === 'cleared' ? editing.amount_cents : 0
  const added = status.value === 'cleared' ? amountCents.value : 0
  return added === removed ? '' : describeOutcome(account.value, before + removed - added)
})

const readReference = () => (method.value !== 'cash' && reference.value.trim()) || null

function changesTo(payment: Payment, received: Date) {
  const changes: PaymentChanges = {}
  const newReference = readReference()
  if (amountCents.value !== payment.amount_cents) changes.amount_cents = amountCents.value
  if (method.value !== payment.method) changes.method = method.value
  if (status.value !== payment.status) changes.status = status.value
  if (newReference !== payment.external_reference) {
    changes.external_reference = newReference
  }
  if (date.value !== toDateInput(receivedAt)) changes.received_at = toApiTime(received)
  return changes
}

async function edit(payment: Payment, received: Date) {
  const changes = changesTo(payment, received)
  return Object.keys(changes).length ? updatePayment(payment.id, changes) : payment
}

const key = newKey()
let result: Payment

async function save() {
  const received = readDate()
  if (!received) return false
  result = editing
    ? await edit(editing, received)
    : await recordPayment(
        {
          student_id: studentId.value,
          amount_cents: amountCents.value,
          method: method.value,
          status: status.value === 'pending' ? 'pending' : 'cleared',
          external_reference: readReference(),
          received_at: toApiTime(received),
        },
        key,
      )
}

const title = computed(() => {
  const action = editing ? 'Edit payment' : 'Record payment'
  return isFixed ? `${action} from ${props.accounts[0].name}` : action
})
</script>

<template>
  <FormDialog
    :title="title"
    :submit-label="editing ? 'Save' : 'Record payment'"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="emit('saved', result)"
  >
    <label v-if="!isFixed" class="field">
      <span class="required">Student</span>
      <select v-model="studentId" required>
        <option value="" disabled>Choose a student</option>
        <option
          v-for="option in accounts"
          :key="option.studentId"
          :value="option.studentId"
        >
          {{ option.name }}
        </option>
      </select>
    </label>
    <p v-if="account && !editing">
      {{ account.firstName }} {{ describeStanding(account.balance.balance_cents) }}.
      <template v-if="account.balance.pending_cents">
        {{ formatCents(account.balance.pending_cents) }} is pending.
      </template>
    </p>

    <div class="row">
      <label class="field">
        <span class="required">Amount ($)</span>
        <input
          v-model.number="amount"
          type="number"
          inputmode="decimal"
          min="0.01"
          step="0.01"
          required
          :data-autofocus="isFixed || undefined"
        />
      </label>
      <label class="field">
        <span class="required">Paid by</span>
        <select v-model="method" required>
          <option v-for="(label, value) in METHODS" :key="value" :value="value">
            {{ label }}
          </option>
        </select>
      </label>
    </div>

    <div class="row">
      <label v-if="statuses.length" class="field">
        <span class="required">Status</span>
        <select v-model="status" required>
          <option v-for="value in statuses" :key="value" :value="value">
            {{ statusName(value, method) }}
          </option>
        </select>
      </label>
      <DateField
        v-model="date"
        :label="isAsking ? 'Requested' : 'Received'"
        :error="dateError"
      />
    </div>
    <p v-if="status === 'pending'" class="hint">
      {{
        isCheck
          ? 'It counts toward the balance once it clears.'
          : "For a request they haven't paid yet. It counts toward the balance once it's paid."
      }}
    </p>

    <label v-if="method !== 'cash'" class="field">
      {{ isCheck ? 'Check number' : 'Reference' }}
      <input v-model="reference" />
    </label>

    <p v-if="outcome" role="status">{{ outcome }}</p>
  </FormDialog>
</template>

<style scoped>
.row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.row > * {
  flex: 1 1 0;
}

.hint {
  color: var(--text-muted);
  font-size: 12px;
}
</style>
