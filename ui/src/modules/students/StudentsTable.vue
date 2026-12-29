<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconAlertCircle } from '@tabler/icons-vue'
import TableHead, { type Heading, type Sort } from '../../components/TableHead.vue'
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

const sort = ref<Sort<Column>>({ column: 'name', descending: false })
const sorted = computed(() => {
  const { column, descending } = sort.value
  const direction = descending ? -1 : 1
  return [...props.rows].sort((a, b) => COMPARE[column](a, b) * direction)
})

const HEADINGS: Heading<Column>[] = [
  { label: 'Student', column: 'name' },
  { label: 'Contact' },
  { label: 'Weekly lesson' },
  { label: 'Next lesson', column: 'next' },
  // Whoever owes the most comes first
  { label: 'Balance', column: 'balance', descendsFirst: true },
]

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
  <div class="table-frame">
    <table class="table">
      <TableHead v-model="sort" :headings="HEADINGS" />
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
              <a class="link above" :href="link.href">{{ link.text }}</a>
              <span v-if="item.parent && index === 0" class="parent">
                Parent: <strong>{{ fullName(item.parent) }}</strong>
              </span>
            </p>
            <p v-if="!item.links.length" class="flag">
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
            <p v-else-if="item.student.is_active" class="flag">
              <IconAlertCircle :size="15" :stroke="1.75" />
              None booked
            </p>
            <p v-else class="muted">None</p>
          </td>
          <td>
            <p v-if="item.needsBilling && !item.balanceCents" class="flag">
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
thead :deep(th:nth-child(1)) {
  width: 23%;
}

thead :deep(th:nth-child(2)) {
  width: 30%;
}

thead :deep(th:nth-child(3)) {
  width: 18%;
}

thead :deep(th:nth-child(4)) {
  width: 14%;
}

thead :deep(th:nth-child(5)) {
  width: 15%;
}

td:last-child .flag {
  justify-content: flex-end;
}

.weekly {
  text-wrap: balance;
}

.contact {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 10px;
  min-height: 20px;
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

@media (max-width: 1179px) {
  thead :deep(th:nth-child(1)) {
    width: 19%;
  }

  thead :deep(th:nth-child(2)) {
    width: 34%;
  }

  thead :deep(th:nth-child(3)) {
    width: 15%;
  }

  thead :deep(th:nth-child(4)),
  thead :deep(th:nth-child(5)) {
    width: 16%;
  }
}
</style>
