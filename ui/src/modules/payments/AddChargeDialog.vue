<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import DateField from '../../components/DateField.vue'
import FormDialog from '../../components/FormDialog.vue'
import { parseDateInput, toApiDate, toDateInput } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'
import { describeOutcome, describeStanding, type Account } from './accounts'
import { addCharge, newKey, type Charge } from './api'

const props = defineProps<{
  /** Who it can be for. If there's only one, there's nothing to choose. */
  accounts: Account[]
}>()
const emit = defineEmits<{ close: []; saved: [charge: Charge] }>()

const isFixed = props.accounts.length === 1
const studentId = ref(isFixed ? props.accounts[0].studentId : '')
const account = computed(() =>
  props.accounts.find((option) => option.studentId === studentId.value),
)

const description = ref('')
const amount = ref<number | ''>('')
const amountCents = computed(() => Math.round(Number(amount.value) * 100))

const date = ref(toDateInput(studioNow()))
const dateError = ref('')
watch(date, () => (dateError.value = ''))

const key = newKey()
let result: Charge

async function save() {
  const day = parseDateInput(date.value)
  if (!day) {
    dateError.value = 'Enter a date as YYYY/MM/DD, like 2027/01/06.'
    return false
  }
  result = await addCharge(
    {
      student_id: studentId.value,
      amount_cents: amountCents.value,
      description: description.value.trim(),
      charge_date: toApiDate(day),
    },
    key,
  )
}
</script>

<template>
  <FormDialog
    :title="isFixed ? `Add charge for ${accounts[0].name}` : 'Add charge'"
    submit-label="Add charge"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="emit('saved', result)"
  >
    <p class="about">
      Lessons are charged automatically. Use this for anything else, like books.
    </p>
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
    <p v-if="account">
      {{ account.firstName }} {{ describeStanding(account.balance.balance_cents) }}.
    </p>
    <label class="field">
      <span class="required">What it's for</span>
      <input
        v-model="description"
        placeholder="Sheet music, recital fee"
        required
        pattern=".*\S.*"
        title="Say what it's for"
        :data-autofocus="isFixed || undefined"
      />
    </label>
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
        />
      </label>
      <DateField v-model="date" label="Date" :error="dateError" />
    </div>
    <p v-if="account && amountCents > 0" role="status">
      {{ describeOutcome(account, account.balance.balance_cents + amountCents) }}
    </p>
  </FormDialog>
</template>

<style scoped>
.about {
  margin-top: -10px;
  color: var(--text-muted);
}

.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: start;
  gap: 12px;
}

input::placeholder {
  color: #8f8f8f;
  opacity: 1;
}
</style>
