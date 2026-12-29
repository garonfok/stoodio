<script setup lang="ts">
import { IconChevronRight } from '@tabler/icons-vue'
import { formatShortDay, formatTime, isSameDay } from '../../lib/dates'
import { formatCents } from '../../lib/format'
import { isOn, startOf } from '../schedules/lessons'
import { fullName } from './api'
import type { StudentRow } from './useStudents'

/** The students on a narrow screen, where there's no room for a table. */
const props = defineProps<{ rows: StudentRow[]; now: Date }>()
defineEmits<{ open: [studentId: string] }>()

function describeNext({ next, student }: StudentRow) {
  if (!next) return student.is_active ? 'No lesson booked' : 'Inactive'
  if (isOn(next, props.now)) return 'On now'
  const start = startOf(next)
  const day = isSameDay(start, props.now) ? 'Today' : formatShortDay(start)
  return `Next: ${day} at ${formatTime(start)}`
}

function describeBalance({ balanceCents, needsBilling }: StudentRow) {
  if (!balanceCents) return needsBilling ? 'No rate set' : 'Paid up'
  const amount = formatCents(Math.abs(balanceCents))
  return `${amount} ${balanceCents > 0 ? 'owed' : 'ahead'}`
}
</script>

<template>
  <ul>
    <li v-for="row in rows" :key="row.student.id">
      <button type="button" @click="$emit('open', row.student.id)">
        <span class="student">
          <strong>{{ fullName(row.student) }}</strong>
          <span class="muted">{{ row.student.instrument }}</span>
          <span>{{ describeNext(row) }}</span>
        </span>
        <span class="balance" :class="{ muted: row.balanceCents <= 0 && !row.needsBilling }">
          {{ describeBalance(row) }}
        </span>
        <IconChevronRight :size="16" :stroke="1.75" class="muted" />
      </button>
    </li>
  </ul>
</template>

<style scoped>
ul {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

li + li {
  border-top: 1px solid var(--border);
}

button {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 64px;
  padding: 10px 10px 10px 14px;
  text-align: left;
}

button:focus-visible {
  outline-offset: -2px;
}

.student {
  display: grid;
  flex: 1;
  min-width: 0;
}

strong {
  color: var(--text-strong);
  font-size: 14px;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.balance {
  color: var(--text-strong);
  font-weight: 500;
  text-align: right;
  font-variant-numeric: tabular-nums;
}

svg {
  flex: none;
}

.muted {
  color: var(--text-muted);
}
</style>
