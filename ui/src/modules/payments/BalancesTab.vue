<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconAlertCircle } from '@tabler/icons-vue'
import RowList, { type Row } from '../../components/RowList.vue'
import SelectMenu from '../../components/SelectMenu.vue'
import TableHead, { type Heading, type Sort } from '../../components/TableHead.vue'
import { formatDate, parseApiDate, withYear } from '../../lib/dates'
import { formatCents, plural } from '../../lib/format'
import { parseApiTime } from '../../lib/timeZone'
import { countUnpaid, describeRate, lessonsAhead, type Account } from './accounts'
import { describeAccount, METHODS } from './billing'
import { paidBy } from './entries'

const props = defineProps<{
  accounts: Account[]
  now: Date
  /** The student whose account is open. */
  selectedId?: string
  /** Too narrow for the table. */
  narrow: boolean
}>()
defineEmits<{
  open: [studentId: string]
  recordPayment: [account: Account]
  setUpBilling: [account: Account]
}>()

type Column = 'name' | 'owed' | 'since' | 'last'

const HEADINGS: Heading<Column>[] = [
  { label: 'Student', column: 'name' },
  { label: 'Balance', column: 'owed', descendsFirst: true },
  { label: 'Unpaid since', column: 'since' },
  { label: 'Last payment', column: 'last', descendsFirst: true },
  { label: 'Usually pays by' },
  { label: 'Record payment', hidden: true },
]

const owedBy = ({ balance }: Account) => balance.balance_cents
/** Dates from the API are in order as text. A student without one comes last. */
const unpaidSince = ({ balance }: Account) => balance.unpaid[0]?.charge_date ?? '9999'
const lastPaid = ({ balance }: Account) => balance.last_payment?.received_at ?? ''

const COMPARE: Record<Column, (a: Account, b: Account) => number> = {
  // They're already in order by name, which also settles ties
  name: () => 0,
  owed: (a, b) => owedBy(a) - owedBy(b),
  since: (a, b) => unpaidSince(a).localeCompare(unpaidSince(b)),
  last: (a, b) => lastPaid(a).localeCompare(lastPaid(b)),
}

const sort = ref<Sort<Column>>({ column: 'owed', descending: true })
const sorted = computed(() => {
  const { column, descending } = sort.value
  if (column === 'name' && descending) return [...props.accounts].reverse()
  const direction = descending ? -1 : 1
  return [...props.accounts].sort((a, b) => COMPARE[column](a, b) * direction)
})

const SORTS: { value: Column; label: string }[] = [
  { value: 'owed', label: 'Most owed' },
  { value: 'since', label: 'Unpaid the longest' },
  { value: 'last', label: 'Latest payment' },
  { value: 'name', label: 'Name' },
]
const chosenSort = computed({
  get: () => sort.value.column,
  set: (column) =>
    (sort.value = { column, descending: column === 'owed' || column === 'last' }),
})

const dateOf = (date: Date) => withYear(formatDate(date), date, props.now)

function toRow(account: Account) {
  const { student, balance, rateCents, usualMethod } = account
  const { balance_cents: cents, pending_cents, unpaid, last_payment: last } = balance
  const ahead = lessonsAhead(account)
  return {
    account,
    isInactive: !!student && !student.is_active,
    // Without a rate there's nothing to owe, unless they have other charges
    needsRate: rateCents === undefined && !cents && !!student,
    cents,
    detail: [
      cents > 0 && 'owed',
      cents < 0 && 'paid ahead',
      ahead && plural(ahead, 'lesson'),
      pending_cents && `${formatCents(pending_cents)} pending`,
    ]
      .filter(Boolean)
      .join(', '),
    since: unpaid.length ? dateOf(parseApiDate(unpaid[0].charge_date)) : undefined,
    ahead,
    last: last && {
      date: dateOf(parseApiTime(last.received_at)),
      text: `${formatCents(last.amount_cents)} by ${paidBy(last.method)}`,
    },
    method: usualMethod && METHODS[usualMethod.method],
    handle: usualMethod && describeAccount(usualMethod),
  }
}

const rows = computed(() => sorted.value.map(toRow))

function describe({ account, needsRate, since, ahead, last }: ReturnType<typeof toRow>) {
  if (needsRate) return "Lessons can't be charged yet"
  if (since) return `${countUnpaid(account.balance)} unpaid since ${since}`
  if (ahead) return `${plural(ahead, 'lesson')} paid ahead`
  return last ? `Last paid ${last.date}` : 'No payments yet'
}

function shortBalance(cents: number) {
  if (!cents) return 'Paid up'
  return `${formatCents(Math.abs(cents))}${cents < 0 ? ' ahead' : ''}`
}

const listRows = computed(() =>
  rows.value.map(
    (row): Row => ({
      id: row.account.studentId,
      title: row.account.name,
      detail: describe(row),
      value: row.needsRate ? 'No rate set' : shortBalance(row.cents),
      muted: !row.needsRate && row.cents <= 0,
    }),
  ),
)
</script>

<template>
  <template v-if="narrow">
    <div class="sort">
      <span>Sort by</span>
      <SelectMenu v-model="chosenSort" label="Sort by" :options="SORTS" />
    </div>
    <RowList :rows="listRows" @open="$emit('open', $event)" />
  </template>

  <div v-else class="table-frame">
    <table class="table">
      <TableHead v-model="sort" :headings="HEADINGS" />
      <tbody>
        <tr
          v-for="row in rows"
          :key="row.account.studentId"
          :class="{ selected: row.account.studentId === selectedId }"
        >
          <th scope="row">
            <p class="name">
              <button
                type="button"
                class="open"
                @click="$emit('open', row.account.studentId)"
              >
                {{ row.account.name }}
              </button>
              <span v-if="row.isInactive" class="reason">Inactive</span>
            </p>
            <p v-if="!row.needsRate" class="small">{{ describeRate(row.account) }}</p>
          </th>
          <td>
            <p v-if="row.needsRate" class="flag">
              <IconAlertCircle :size="15" :stroke="1.75" />
              No rate set
            </p>
            <p v-else class="amount" :class="{ muted: row.cents <= 0 }">
              {{ row.cents ? formatCents(Math.abs(row.cents)) : 'Paid up' }}
            </p>
            <p v-if="row.detail" class="small">{{ row.detail }}</p>
          </td>
          <td>
            <template v-if="row.since">
              <p class="since">{{ row.since }}</p>
              <p class="small">{{ countUnpaid(row.account.balance) }}</p>
            </template>
            <p v-else class="muted">None</p>
          </td>
          <td>
            <template v-if="row.last">
              <p>{{ row.last.date }}</p>
              <p class="small">{{ row.last.text }}</p>
            </template>
            <p v-else class="muted">None yet</p>
          </td>
          <td class="method">
            <p :class="{ muted: !row.method }">{{ row.method ?? 'Not set' }}</p>
            <p v-if="row.handle" class="small">{{ row.handle }}</p>
          </td>
          <td>
            <button
              v-if="row.needsRate"
              type="button"
              class="button above"
              :aria-label="`Set up billing for ${row.account.name}`"
              @click="$emit('setUpBilling', row.account)"
            >
              Set up billing
            </button>
            <button
              v-else-if="row.account.student"
              type="button"
              class="button button-outline above"
              :aria-label="`Record payment from ${row.account.name}`"
              @click="$emit('recordPayment', row.account)"
            >
              Record payment
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.sort {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--text-muted);
}

.table-frame {
  container-type: inline-size;
}

thead :deep(th:nth-child(2)),
thead :deep(th:nth-child(4)) {
  width: 15%;
}

thead :deep(th:nth-child(3)) {
  width: 13%;
}

thead :deep(th:nth-child(5)) {
  width: 20%;
}

thead :deep(th:nth-child(6)) {
  width: 162px;
}

.name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 8px;
}

.amount {
  font-weight: 500;
}

.amount:not(.muted),
.since {
  color: var(--text-strong);
}

.method {
  overflow-wrap: anywhere;
}

/* Just enough for each heading and button, and the names get the rest */
@container (max-width: 899px) {
  .table :deep(:is(th, td)) {
    padding-inline: 10px;
  }

  thead :deep(th:nth-child(2)),
  thead :deep(th:nth-child(4)) {
    width: 122px;
  }

  thead :deep(th:nth-child(3)) {
    width: 116px;
  }

  thead :deep(th:nth-child(5)) {
    width: 152px;
  }

  thead :deep(th:nth-child(6)) {
    width: 154px;
  }
}

/* The open account also shows how they usually pay */
@container (max-width: 819px) {
  thead :deep(th:nth-child(5)),
  .method {
    display: none;
  }
}

@media (max-width: 767px) {
  .sort > :last-child {
    flex: 1;
    justify-content: space-between;
  }
}
</style>
