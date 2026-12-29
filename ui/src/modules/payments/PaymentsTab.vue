<script setup lang="ts">
import { computed } from 'vue'
import { IconAlertCircle } from '@tabler/icons-vue'
import RowList, { type Row } from '../../components/RowList.vue'
import TableHead, { type Heading } from '../../components/TableHead.vue'
import { formatDate, withYear } from '../../lib/dates'
import { formatCents } from '../../lib/format'
import { textIncludes } from '../../lib/search'
import { parseApiTime } from '../../lib/timeZone'
import type { Account } from './accounts'
import type { Method, Payment } from './api'
import { METHODS } from './billing'
import { describePayment, statusName } from './entries'
import TotalsCard from './TotalsCard.vue'

const props = defineProps<{
  /** Newest first. */
  payments: Payment[]
  accountOf: (studentId: string) => Account
  now: Date
  query: string
  /** Which payments these are, like "in December". */
  when: string
  selectedId?: string
  /** Too narrow for the table. */
  narrow: boolean
}>()
const emit = defineEmits<{ open: [payment: Payment] }>()

const HEADINGS: Heading<string>[] = ['Date', 'Student', 'Paid by', 'Status', 'Amount'].map(
  (label) => ({ label }),
)

const rows = computed(() =>
  props.payments
    .map((payment) => {
      const { status, method, received_at } = payment
      const date = parseApiTime(received_at)
      return {
        payment,
        date: withYear(formatDate(date), date, props.now),
        name: props.accountOf(payment.student_id).name,
        by: describePayment(payment),
        amount: formatCents(payment.amount_cents),
        status: statusName(status, method),
        // Neither counts toward the balance, but pending ones still might
        isCounted: status === 'cleared',
        isLost: status === 'bounced' || status === 'refunded',
      }
    })
    .filter(({ name, by, status }) => textIncludes(`${name} ${by} ${status}`, props.query)),
)

const listRows = computed(() =>
  rows.value.map(
    (row): Row => ({
      id: row.payment.id,
      title: row.name,
      detail: `${row.date}, ${row.by}`,
      value: row.amount,
      note: row.isCounted ? undefined : row.status,
      muted: !row.isCounted,
      struck: row.isLost,
    }),
  ),
)

function openRow(id: string) {
  const row = rows.value.find(({ payment }) => payment.id === id)
  if (row) emit('open', row.payment)
}

const totals = computed(() => {
  const received = rows.value.filter((row) => row.isCounted).map((row) => row.payment)
  const sum = (payments: Payment[]) =>
    payments.reduce((total, payment) => total + payment.amount_cents, 0)
  return {
    cents: sum(received),
    parts: (Object.keys(METHODS) as Method[])
      .map((method) => ({
        label: METHODS[method],
        cents: sum(received.filter((payment) => payment.method === method)),
      }))
      .filter((part) => part.cents),
  }
})
</script>

<template>
  <p v-if="!rows.length" class="none">
    {{ query.trim() ? `No payments match “${query.trim()}”.` : `No payments ${when}.` }}
  </p>
  <template v-else>
    <TotalsCard :label="`Received ${when}`" v-bind="totals" />
    <RowList v-if="narrow" :rows="listRows" @open="openRow" />
    <div v-else class="table-frame">
      <table class="table">
        <TableHead :headings="HEADINGS" />
        <tbody>
          <tr
            v-for="row in rows"
            :key="row.payment.id"
            :class="{ selected: row.payment.id === selectedId }"
          >
            <td>{{ row.date }}</td>
            <th scope="row">
              <button
                type="button"
                class="open"
                :aria-label="[row.name, row.amount, row.date].join(', ')"
                @click="$emit('open', row.payment)"
              >
                {{ row.name }}
              </button>
            </th>
            <td class="by">{{ row.by }}</td>
            <td>
              <span v-if="row.payment.status === 'pending'" class="reason">
                {{ row.status }}
              </span>
              <span v-else-if="row.payment.status === 'bounced'" class="flag">
                <IconAlertCircle :size="15" :stroke="1.75" />
                {{ row.status }}
              </span>
              <span v-else class="muted">{{ row.status }}</span>
            </td>
            <td class="amount" :class="{ muted: !row.isCounted, struck: row.isLost }">
              {{ row.amount }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </template>
</template>

<style scoped>
.none {
  padding: 32px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  text-align: center;
}

thead :deep(th:nth-child(1)) {
  width: 14%;
}

thead :deep(th:nth-child(2)) {
  width: 28%;
}

thead :deep(th:nth-child(3)) {
  width: 26%;
}

thead :deep(th:nth-child(4)) {
  width: 17%;
}

.by {
  overflow-wrap: anywhere;
}

.amount {
  color: var(--text-strong);
  font-weight: 500;
}

.struck {
  text-decoration: line-through;
}
</style>
