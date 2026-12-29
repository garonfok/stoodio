<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconAlertCircle, IconPencil } from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'
import ShowAllButton from '../../components/ShowAllButton.vue'
import { formatDate, withYear } from '../../lib/dates'
import { formatCents } from '../../lib/format'
import type { Balance, Charge, Payment } from './api'
import { describeMethod, preferredMethod, type Billing } from './billing'
import { toLedger } from './ledger'

const props = defineProps<{
  balance: Balance
  charges: Charge[]
  payments: Payment[]
  billing?: Billing
  now: Date
}>()
defineEmits<{ recordPayment: []; editBilling: [] }>()

const SHORT_LIST = 5

const showAll = ref(false)
const ledger = computed(() => toLedger(props.charges, props.payments))
const entries = computed(() =>
  showAll.value ? ledger.value : ledger.value.slice(0, SHORT_LIST),
)

const total = computed(() => {
  const cents = props.balance.balance_cents
  const label = cents > 0 ? 'Owes you' : cents < 0 ? 'Paid ahead' : 'Balance'
  return { label, amount: formatCents(Math.abs(cents)) }
})

const pending = computed(() => {
  const { pending_cents, balance_cents } = props.balance
  if (!pending_cents) return ''
  const isPartOfTotal = pending_cents <= balance_cents
  return `${formatCents(pending_cents)}${isPartOfTotal ? ' of this' : ''} is waiting to clear.`
})

const usualMethod = computed(() => {
  const method = props.billing && preferredMethod(props.billing)
  return method ? describeMethod(method) : 'Not set'
})

const dateOf = (date: Date) => withYear(formatDate(date), date, props.now)
</script>

<template>
  <PanelCard title="Money">
    <template v-if="billing" #actions>
      <button
        type="button"
        class="button"
        aria-label="Edit billing"
        @click="$emit('editBilling')"
      >
        <IconPencil :size="14" :stroke="1.75" />
        Edit
      </button>
    </template>

    <div class="section total">
      <div>
        <p class="label">{{ total.label }}</p>
        <p class="amount">{{ total.amount }}</p>
        <p v-if="pending" class="small">{{ pending }}</p>
      </div>
      <button type="button" class="button" @click="$emit('recordPayment')">
        Record payment
      </button>
    </div>

    <dl v-if="billing" class="section">
      <div>
        <dt>Rate</dt>
        <dd>{{ formatCents(billing.profile.default_rate_cents) }} per lesson</dd>
      </div>
      <div>
        <dt>Usually pays by</dt>
        <dd>{{ usualMethod }}</dd>
      </div>
    </dl>
    <div v-else class="section missing">
      <p>
        <IconAlertCircle :size="15" :stroke="1.75" />
        No rate set, so lessons can't be charged
      </p>
      <button type="button" class="button" @click="$emit('editBilling')">
        Set up billing
      </button>
    </div>

    <ul v-if="entries.length">
      <li v-for="entry in entries" :key="entry.id">
        <span class="date">{{ dateOf(entry.date) }}</span>
        <span class="text">
          {{ entry.text }}
          <span v-if="entry.status" class="status">{{ entry.status }}</span>
        </span>
        <span class="cents" :class="{ uncounted: entry.status }">
          {{ formatCents(entry.cents) }}
        </span>
      </li>
    </ul>
    <ShowAllButton
      v-if="ledger.length > SHORT_LIST"
      v-model="showAll"
      :count="ledger.length"
    />
  </PanelCard>
</template>

<style scoped>
.section {
  padding: 12px 14px;
}

.section + .section,
li {
  border-top: 1px solid var(--border);
}

.total,
.missing {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.total > div,
.missing p {
  flex: 1 1 160px;
}

.label,
.small,
.date {
  font-size: 12px;
}

.label,
dt,
.date,
.status,
.uncounted {
  color: var(--text-muted);
}

.amount {
  color: var(--text-strong);
  font-size: 24px;
  font-weight: 600;
  line-height: 1.3;
  font-variant-numeric: tabular-nums;
}

.missing p {
  display: flex;
  gap: 6px;
  color: var(--text-strong);
}

.missing svg {
  flex: none;
  margin-top: 1px;
  color: var(--required);
}

dl {
  display: grid;
  gap: 6px;
}

dl > div {
  display: flex;
  justify-content: space-between;
  gap: 16px;
}

dt {
  flex: none;
}

dd {
  min-width: 0;
  color: var(--text-strong);
  text-align: right;
  overflow-wrap: anywhere;
}

li {
  display: grid;
  grid-template-columns: 48px minmax(0, 1fr) auto;
  align-items: baseline;
  gap: 12px;
  padding: 8px 14px;
  font-variant-numeric: tabular-nums;
}

.text {
  overflow-wrap: anywhere;
}

.status {
  display: block;
  font-size: 12px;
}

.cents {
  font-weight: 500;
}

.cents:not(.uncounted) {
  color: var(--text-strong);
}
</style>
