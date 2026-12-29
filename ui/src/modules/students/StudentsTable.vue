<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  IconAlertCircle,
  IconArrowDown,
  IconArrowUp,
  IconSelector,
} from '@tabler/icons-vue'
import { formatShortDay, formatTime, isSameDay } from '../../lib/dates'
import { formatCents } from '../../lib/format'
import { formatPhone } from '../../lib/phone'
import { isOn, startOf } from '../schedules/lessons'
import { fullName, type Student } from './api'
import { contactFor } from './search'
import type { StudentRow } from './useStudents'

const props = defineProps<{ rows: StudentRow[]; now: Date; query: string }>()
defineEmits<{ open: [studentId: string] }>()

type Column = 'name' | 'next' | 'balance'

const nextTime = ({ next }: StudentRow) => (next ? startOf(next).getTime() : Infinity)
const COMPARE: Record<Column, (a: StudentRow, b: StudentRow) => number> = {
  name: (a, b) => fullName(a.student).localeCompare(fullName(b.student)),
  next: (a, b) => (nextTime(a) === nextTime(b) ? 0 : nextTime(a) - nextTime(b)),
  balance: (a, b) => a.balanceCents - b.balanceCents,
}

const sort = ref<{ column: Column; descending: boolean }>({
  column: 'name',
  descending: false,
})
const sorted = computed(() => {
  const { column, descending } = sort.value
  const direction = descending ? -1 : 1
  return [...props.rows].sort((a, b) => COMPARE[column](a, b) * direction)
})

const HEADINGS: { label: string; column?: Column }[] = [
  { label: 'Student', column: 'name' },
  { label: 'Contact' },
  { label: 'Weekly lesson' },
  { label: 'Next lesson', column: 'next' },
  { label: 'Balance', column: 'balance' },
]

function sortBy(column: Column) {
  const isSame = sort.value.column === column
  sort.value = {
    column,
    // Whoever owes the most comes first
    descending: isSame ? !sort.value.descending : column === 'balance',
  }
}

function sortOf(column?: Column) {
  if (!column) return undefined
  if (sort.value.column !== column) return 'none'
  return sort.value.descending ? 'descending' : 'ascending'
}
const ICONS = { none: IconSelector, ascending: IconArrowUp, descending: IconArrowDown }

/** Phone first, then email. */
function linksFor(student: Student) {
  const { contact, parent } = contactFor(student, props.query)
  const links = []
  if (contact.phone_number) {
    links.push({
      text: formatPhone(contact.phone_number),
      href: `tel:${contact.phone_number}`,
    })
  }
  if (contact.email) links.push({ text: contact.email, href: `mailto:${contact.email}` })
  return { links, parent }
}

const items = computed(() =>
  sorted.value.map((row) => ({ ...row, ...linksFor(row.student) })),
)

function describeBalance({ balanceCents, pendingCents }: StudentRow) {
  const pending = pendingCents ? `, ${formatCents(pendingCents)} pending` : ''
  return (balanceCents > 0 ? 'owed' : 'paid ahead') + pending
}

function dayOf(date: Date) {
  return isSameDay(date, props.now) ? 'Today' : formatShortDay(date)
}
</script>

<template>
  <div class="frame">
    <table>
      <thead>
        <tr>
          <th
            v-for="{ label, column } in HEADINGS"
            :key="label"
            scope="col"
            :aria-sort="sortOf(column)"
          >
            <button v-if="column" type="button" @click="sortBy(column)">
              {{ label }}
              <component :is="ICONS[sortOf(column)!]" :size="13" :stroke="1.75" />
            </button>
            <template v-else>{{ label }}</template>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in items" :key="item.student.id">
          <th scope="row">
            <button type="button" class="open" @click="$emit('open', item.student.id)">
              {{ fullName(item.student) }}
            </button>
            <p class="small">{{ item.student.instrument }}</p>
          </th>
          <td>
            <p v-for="(link, index) in item.links" :key="link.href" class="contact">
              <a class="link" :href="link.href">{{ link.text }}</a>
              <span v-if="item.parent && index === 0" class="parent">
                Parent: <strong>{{ fullName(item.parent) }}</strong>
              </span>
            </p>
            <p v-if="!item.links.length" class="missing">
              <IconAlertCircle :size="15" :stroke="1.75" />
              No contact details
            </p>
          </td>
          <td class="weekly">
            <p v-for="time in item.weekly" :key="time.id">{{ time.text }}</p>
            <p v-if="!item.weekly.length" class="muted">None</p>
          </td>
          <td>
            <template v-if="item.next">
              <p class="next">
                {{ dayOf(startOf(item.next)) }}
                <span v-if="isOn(item.next, now)" class="badge">Now</span>
              </p>
              <p class="small">{{ formatTime(startOf(item.next)) }}</p>
            </template>
            <p v-else-if="item.student.is_active" class="missing">
              <IconAlertCircle :size="15" :stroke="1.75" />
              None booked
            </p>
            <p v-else class="muted">None</p>
          </td>
          <td>
            <p v-if="item.needsBilling && !item.balanceCents" class="missing">
              <IconAlertCircle :size="15" :stroke="1.75" />
              No rate set
            </p>
            <template v-else-if="item.balanceCents">
              <p class="amount" :class="{ muted: item.balanceCents < 0 }">
                {{ formatCents(Math.abs(item.balanceCents)) }}
              </p>
              <p class="small">{{ describeBalance(item) }}</p>
            </template>
            <p v-else class="muted">Paid up</p>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.frame {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

table {
  width: 100%;
  border-spacing: 0;
  table-layout: fixed;
  font-variant-numeric: tabular-nums;
}

th,
td {
  padding: 9px 14px;
  font-weight: 400;
  text-align: left;
}

thead th {
  height: 36px;
  padding-block: 0;
  background: var(--bg-sidebar);
  color: var(--text-muted);
  font-size: 12px;
}

thead th:nth-child(1) {
  width: 23%;
}

thead th:nth-child(2) {
  width: 30%;
}

thead th:nth-child(3) {
  width: 18%;
}

thead th:nth-child(4) {
  width: 14%;
}

thead th:nth-child(5) {
  width: 15%;
}

:is(th, td):last-child {
  text-align: right;
}

td:last-child .missing {
  justify-content: flex-end;
}

thead button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
}

[aria-sort='ascending'] button,
[aria-sort='descending'] button {
  color: var(--text-strong);
}

tbody tr {
  position: relative;
}

tbody :is(th, td) {
  border-top: 1px solid var(--border);
}

/* Covers the row, so clicking anywhere on it opens the student */
.open {
  color: var(--text-strong);
  font-weight: 600;
  text-align: left;
  overflow-wrap: anywhere;
}

.open::after {
  position: absolute;
  inset: 0;
  content: '';
}

.open:focus-visible {
  outline: none;
}

.open:focus-visible::after {
  outline: 2px solid var(--text-strong);
  outline-offset: -2px;
}

.weekly {
  text-wrap: balance;
}

.small {
  color: var(--text-muted);
  font-size: 12px;
}

.muted {
  color: var(--text-muted);
}

.contact {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 10px;
  min-height: 20px;
}

/* Above the button that covers the row */
.contact .link {
  position: relative;
}

.parent {
  padding: 1px 6px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  color: var(--text-muted);
  font-size: 11px;
}

.parent strong {
  color: var(--text);
  font-weight: 400;
}

.next {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-strong);
}

.amount {
  font-weight: 500;
}

.amount:not(.muted) {
  color: var(--text-strong);
}

.missing {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-strong);
}

.missing svg {
  flex: none;
  color: var(--required);
}

@media (max-width: 1179px) {
  th,
  td {
    padding-inline: 8px;
  }

  thead th:nth-child(1) {
    width: 19%;
  }

  thead th:nth-child(2) {
    width: 34%;
  }

  thead th:nth-child(3) {
    width: 15%;
  }

  thead th:nth-child(4),
  thead th:nth-child(5) {
    width: 16%;
  }
}

@media (hover: hover) {
  thead button:hover {
    color: var(--text-strong);
  }

  tbody tr:hover {
    background: var(--bg-raised);
  }
}
</style>
