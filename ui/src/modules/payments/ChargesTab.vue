<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import RowList, { type Row } from '../../components/RowList.vue'
import ShowAllButton from '../../components/ShowAllButton.vue'
import TableHead, { type Heading } from '../../components/TableHead.vue'
import { formatDate, formatTime, parseApiDate, withYear } from '../../lib/dates'
import { formatCents, plural } from '../../lib/format'
import { textIncludes } from '../../lib/search'
import type { Lesson } from '../schedules/api'
import { startOf } from '../schedules/lessons'
import type { Account } from './accounts'
import type { Charge, ChargeKind } from './api'
import { describeCharge, isLesson, KINDS } from './entries'
import TotalsCard from './TotalsCard.vue'

const props = defineProps<{
  /** Newest first. */
  charges: Charge[]
  /** By id. */
  lessons: Map<string, Lesson>
  accountOf: (studentId: string) => Account
  now: Date
  query: string
  kind: ChargeKind | 'all'
  /** Which charges these are, like "in December". */
  when: string
  selectedId?: string
  /** Too narrow for the table. */
  narrow: boolean
}>()
const emit = defineEmits<{ open: [charge: Charge] }>()

const SHORT_LIST = 15

const HEADINGS: Heading<string>[] = ['Date', 'Student', 'What for', 'Amount'].map(
  (label) => ({ label }),
)

const found = computed(() =>
  props.charges
    .map((charge) => ({ charge, name: props.accountOf(charge.student_id).name }))
    .filter(
      ({ charge, name }) =>
        (props.kind === 'all' || charge.source_type === props.kind) &&
        textIncludes(`${name} ${charge.description}`, props.query),
    ),
)

const showAll = ref(false)
watch(
  [() => props.selectedId, found],
  () => {
    const isHidden = found.value
      .slice(SHORT_LIST)
      .some(({ charge }) => charge.id === props.selectedId)
    if (isHidden) showAll.value = true
  },
  { immediate: true },
)

const rows = computed(() =>
  (showAll.value ? found.value : found.value.slice(0, SHORT_LIST)).map((row) => {
    const { charge } = row
    const date = parseApiDate(charge.charge_date)
    const lesson = isLesson(charge) ? props.lessons.get(charge.source_id) : undefined
    return {
      ...row,
      date: withYear(formatDate(date), date, props.now),
      what: describeCharge(charge),
      time: lesson && formatTime(startOf(lesson)),
    }
  }),
)

const listRows = computed(() =>
  rows.value.map(
    ({ charge, name, date, what }): Row => ({
      id: charge.id,
      title: name,
      detail: `${date}, ${what}`,
      value: formatCents(charge.amount_cents),
      muted: !charge.amount_cents,
    }),
  ),
)

function openRow(id: string) {
  const row = rows.value.find(({ charge }) => charge.id === id)
  if (row) emit('open', row.charge)
}

const totals = computed(() => {
  const charges = found.value.map(({ charge }) => charge)
  const sum = (list: Charge[]) =>
    list.reduce((total, charge) => total + charge.amount_cents, 0)
  return {
    cents: sum(charges),
    parts: (Object.keys(KINDS) as ChargeKind[])
      .map((kind) => {
        const ofKind = charges.filter((charge) => charge.source_type === kind)
        const isLessons = kind === 'lesson_occurrence'
        return {
          label: isLessons ? plural(ofKind.length, 'lesson') : KINDS[kind],
          count: ofKind.length,
          cents: sum(ofKind),
        }
      })
      .filter((part) => part.count),
  }
})

const NOUNS: Record<ChargeKind | 'all', string> = {
  all: 'charges',
  lesson_occurrence: 'charges for lessons',
  late_fee: 'late fees',
  manual_adjustment: 'other charges',
}
const noneText = computed(() => {
  const search = props.query.trim()
  return `No ${NOUNS[props.kind]} ${search ? `match “${search}”` : props.when}.`
})
</script>

<template>
  <p v-if="!rows.length" class="none">{{ noneText }}</p>
  <template v-else>
    <TotalsCard :label="`Charged ${when}`" v-bind="totals" />
    <div class="list">
      <RowList v-if="narrow" :rows="listRows" @open="openRow" />
      <div v-else class="table-frame">
        <table class="table">
          <TableHead :headings="HEADINGS" />
          <tbody>
            <tr
              v-for="row in rows"
              :key="row.charge.id"
              :class="{ selected: row.charge.id === selectedId }"
            >
              <td>{{ row.date }}</td>
              <th scope="row">
                <button
                  type="button"
                  class="open"
                  :aria-label="`${row.name}, ${row.what}, ${row.date}`"
                  @click="$emit('open', row.charge)"
                >
                  {{ row.name }}
                </button>
              </th>
              <td class="what">
                {{ row.what }}
                <span v-if="row.time" class="muted">at {{ row.time }}</span>
              </td>
              <td class="amount" :class="{ muted: !row.charge.amount_cents }">
                {{ formatCents(row.charge.amount_cents) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <ShowAllButton
        v-if="found.length > SHORT_LIST"
        v-model="showAll"
        class="more"
        :count="found.length"
      />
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
  width: 31%;
}

thead :deep(th:nth-child(3)) {
  width: 40%;
}

.what {
  overflow-wrap: anywhere;
}

.amount {
  color: var(--text-strong);
  font-weight: 500;
}

.more {
  border-top: 0;
}
</style>
