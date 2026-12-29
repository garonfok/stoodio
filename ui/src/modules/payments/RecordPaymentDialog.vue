<script setup lang="ts">
import { ref, watch } from 'vue'
import DateField from '../../components/DateField.vue'
import FormDialog from '../../components/FormDialog.vue'
import { isSameDay, parseDateInput, toDateInput } from '../../lib/dates'
import { newPaymentKey, recordPayment, type Method } from './api'
import { METHODS } from './billing'

const props = defineProps<{
  studentId: string
  studentName: string
  /** What they still have to pay, to fill in. */
  dueCents: number
  usualMethod?: Method
}>()
defineEmits<{ close: []; saved: [] }>()

const amount = ref<number | ''>(props.dueCents > 0 ? props.dueCents / 100 : '')
const method = ref<Method>(props.usualMethod ?? 'cash')
const reference = ref('')
const date = ref(toDateInput(new Date()))
const dateError = ref('')
watch(date, () => (dateError.value = ''))

const key = newPaymentKey()

async function save() {
  const now = new Date()
  const receivedAt = parseDateInput(date.value)
  if (!receivedAt || receivedAt > now) {
    dateError.value = receivedAt
      ? "Choose a day that isn't in the future."
      : 'Enter a date as YYYY/MM/DD, like 2027/01/06.'
    return false
  }
  // Only the day is known, so an earlier one counts as noon
  if (isSameDay(receivedAt, now)) receivedAt.setTime(now.getTime())
  else receivedAt.setHours(12)

  await recordPayment(
    {
      student_id: props.studentId,
      amount_cents: Math.round(Number(amount.value) * 100),
      method: method.value,
      external_reference: (method.value !== 'cash' && reference.value.trim()) || null,
      received_at: receivedAt.toISOString(),
    },
    key,
  )
}
</script>

<template>
  <FormDialog
    :title="`Record payment from ${studentName}`"
    submit-label="Record payment"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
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
          data-autofocus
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
      <DateField v-model="date" label="Received" :error="dateError" />
      <label v-if="method !== 'cash'" class="field">
        {{ method === 'check' ? 'Check number' : 'Reference' }}
        <input v-model="reference" />
      </label>
    </div>
    <p v-if="method === 'check'" class="hint">
      A check counts toward the balance once it clears.
    </p>
  </FormDialog>
</template>

<style scoped>
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: start;
  gap: 12px;
}

.hint {
  color: var(--text-muted);
  font-size: 12px;
}
</style>
