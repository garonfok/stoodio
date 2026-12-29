<script setup lang="ts">
import { computed, ref } from 'vue'
import FormDialog from '../../components/FormDialog.vue'
import { formatCents } from '../../lib/format'
import { describeOutcome, type Account } from './accounts'
import { replaceCharge, type Charge } from './api'
import { isLesson, nameCharge } from './entries'

const props = defineProps<{ charge: Charge; account: Account }>()
const emit = defineEmits<{ close: []; saved: [charge: Charge] }>()

// The charge can change while this is open, but the form shouldn't
const { id, amount_cents: oldCents, description: oldDescription } = props.charge

const amount = ref<number | ''>(oldCents / 100)
const description = ref(oldDescription)
const amountCents = computed(() => Math.round(Number(amount.value) * 100))

let result: Charge

async function save() {
  const text = description.value.trim()
  const isChanged = amountCents.value !== oldCents || text !== oldDescription
  result = isChanged ? await replaceCharge(id, amountCents.value, text) : props.charge
}
</script>

<template>
  <FormDialog
    title="Change amount"
    submit-label="Save"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="emit('saved', result)"
  >
    <p class="what">
      {{ account.name }}, {{ nameCharge(charge) }}, now {{ formatCents(oldCents) }}
    </p>
    <label class="field">
      <span class="required">New amount ($)</span>
      <input
        v-model.number="amount"
        type="number"
        inputmode="decimal"
        min="0"
        step="0.01"
        required
        data-autofocus
      />
    </label>
    <label class="field">
      <span class="required">What it's for</span>
      <input
        v-model="description"
        required
        pattern=".*\S.*"
        title="Say what it's for"
      />
    </label>
    <p v-if="isLesson(charge)" class="hint">Use 0 for a free lesson.</p>
    <p v-if="amount !== '' && amountCents !== oldCents" role="status">
      {{ describeOutcome(account, account.balance.balance_cents - oldCents + amountCents) }}
    </p>
  </FormDialog>
</template>

<style scoped>
.what {
  margin-top: -10px;
  color: var(--text-muted);
}

.hint {
  color: var(--text-muted);
  font-size: 12px;
}
</style>
