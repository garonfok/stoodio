<script setup lang="ts">
import { computed, ref } from 'vue'
import PanelCard from '../../components/PanelCard.vue'
import { formatMonth, startOfMonth } from '../../lib/dates'
import { formatCents } from '../../lib/format'
import type { Balance } from '../payments/api'
import { summarizeOwed } from '../payments/balances'

const props = defineProps<{
  balances: Balance[]
  now: Date
  receivedThisMonth: number
  receivedLastMonth: number
  nameOf: (studentId: string) => string
}>()

const SHORT_LIST = 5

const showAll = ref(false)
const owed = computed(() => summarizeOwed(props.balances))
const rows = computed(() =>
  showAll.value ? owed.value.owing : owed.value.owing.slice(0, SHORT_LIST),
)

const received = computed(() => {
  const most = Math.max(props.receivedThisMonth, props.receivedLastMonth, 1)
  return [
    {
      label: `${formatMonth(props.now)} so far`,
      cents: props.receivedThisMonth,
      width: (props.receivedThisMonth / most) * 100,
    },
    {
      label: formatMonth(startOfMonth(props.now, -1)),
      cents: props.receivedLastMonth,
      width: (props.receivedLastMonth / most) * 100,
    },
  ]
})
</script>

<template>
  <PanelCard title="Money">
    <div class="section">
      <div>
        <p class="label">Students owe you</p>
        <p class="total">{{ formatCents(owed.totalCents) }}</p>
        <p v-if="owed.pendingCents" class="pending">
          {{ formatCents(owed.pendingCents) }} of this is waiting to clear.
        </p>
      </div>

      <table v-if="rows.length">
        <thead>
          <tr>
            <th scope="col">Student</th>
            <th v-if="owed.pendingCents" scope="col">Pending</th>
            <th scope="col">Owes</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="balance in rows" :key="balance.student_id">
            <th scope="row">{{ nameOf(balance.student_id) }}</th>
            <td v-if="owed.pendingCents" class="muted">
              {{ balance.pending_cents ? formatCents(balance.pending_cents) : '' }}
            </td>
            <td>{{ formatCents(balance.balance_cents) }}</td>
          </tr>
        </tbody>
      </table>

      <button
        v-if="owed.owing.length > SHORT_LIST"
        type="button"
        class="toggle"
        :aria-expanded="showAll"
        @click="showAll = !showAll"
      >
        {{ showAll ? 'Show fewer' : `See all ${owed.owing.length} balances` }}
      </button>
    </div>

    <div class="section">
      <h3 class="label">Received</h3>
      <div v-for="month in received" :key="month.label">
        <p class="month">
          {{ month.label }}
          <strong>{{ formatCents(month.cents) }}</strong>
        </p>
        <div class="track">
          <div class="bar" :style="{ width: `${month.width}%` }" />
        </div>
      </div>
    </div>
  </PanelCard>
</template>

<style scoped>
.section {
  display: grid;
  gap: 12px;
  padding: 14px;
}

.section + .section {
  border-top: 1px solid var(--border);
}

.label {
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 400;
}

.total {
  color: var(--text-strong);
  font-size: 24px;
  font-weight: 600;
  line-height: 1.3;
  font-variant-numeric: tabular-nums;
}

.pending {
  font-size: 12px;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-variant-numeric: tabular-nums;
}

th,
td {
  padding: 8px 0 8px 12px;
  border-bottom: 1px solid var(--border);
  color: var(--text-strong);
  font-weight: 500;
  text-align: right;
  white-space: nowrap;
}

/* Names take all the spare width, so a long one wraps instead of moving the
   other columns when the list expands */
th:first-child {
  width: 100%;
  padding-left: 0;
  color: var(--text);
  font-weight: 400;
  text-align: left;
  white-space: normal;
  overflow-wrap: anywhere;
}

thead th,
thead th:first-child {
  padding-top: 0;
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 400;
}

tbody tr:last-child > * {
  border-bottom: 0;
}

.muted {
  color: var(--text-muted);
  font-weight: 400;
}

.toggle {
  justify-self: start;
  color: var(--text-strong);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.month {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}

.month strong {
  color: var(--text-strong);
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}

.track {
  height: 6px;
  margin-top: 6px;
  border-radius: 2px;
  background: var(--bg-control);
}

.bar {
  height: 100%;
  border-radius: 2px;
  background: #7a7a7a;
}

/* This month */
.label + div .bar {
  background: var(--text-strong);
}

@media (max-width: 767px) {
  .toggle {
    min-height: 44px;
    margin-block: -8px;
  }
}
</style>
