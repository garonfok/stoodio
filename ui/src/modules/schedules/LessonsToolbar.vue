<script setup lang="ts">
import { computed } from 'vue'
import { IconChevronLeft, IconChevronRight, IconUsers } from '@tabler/icons-vue'
import SegmentedControl from '../../components/SegmentedControl.vue'
import SelectMenu from '../../components/SelectMenu.vue'
import { addDays, formatDate, formatMonthYear, startOfMonth } from '../../lib/dates'
import { fullName, type Student } from '../students/api'
import DateJump from './DateJump.vue'
import type { Period, Range } from './useLessons'

export type View = 'calendar' | 'agenda'

const props = defineProps<{
  period: Period
  now: Date
  students: Student[]
  /** Phones only have the agenda. */
  agendaOnly: boolean
}>()
/** Any day in the week or month that's showing. */
const date = defineModel<Date>('date', { required: true })
const range = defineModel<Range>('range', { required: true })
const view = defineModel<View>('view', { required: true })
const studentId = defineModel<string>('studentId', { required: true })
const showCancelled = defineModel<boolean>('showCancelled', { required: true })

const VIEWS = [
  { value: 'calendar', label: 'Calendar' },
  { value: 'agenda', label: 'Agenda' },
] as const
const RANGES = [
  { value: 'week', label: 'Week' },
  { value: 'month', label: 'Month' },
] as const

const studentOptions = computed(() => [
  { value: 'all', label: 'All students' },
  ...props.students.map((student) => ({ value: student.id, label: fullName(student) })),
])

const label = computed(() => {
  const { range, from, to } = props.period
  if (range === 'month') return formatMonthYear(from)
  const isThisYear = from.getFullYear() === props.now.getFullYear()
  const week = `${formatDate(from)} to ${formatDate(addDays(to, -1))}`
  return isThisYear ? week : `${week}, ${from.getFullYear()}`
})

const step = (direction: 1 | -1) =>
  (date.value =
    range.value === 'week'
      ? addDays(date.value, 7 * direction)
      : startOfMonth(date.value, direction))
</script>

<template>
  <div class="toolbar">
    <button type="button" class="button today" @click="date = now">Today</button>
    <button
      type="button"
      class="button step"
      :aria-label="`Previous ${range}`"
      @click="step(-1)"
    >
      <IconChevronLeft :size="16" :stroke="1.75" />
    </button>
    <button
      type="button"
      class="button step next"
      :aria-label="`Next ${range}`"
      @click="step(1)"
    >
      <IconChevronRight :size="16" :stroke="1.75" />
    </button>
    <DateJump
      class="jump"
      :label="label"
      :period="period"
      :today="now"
      @jump="date = $event"
    />

    <div class="filters">
      <label v-if="!agendaOnly" class="checkbox">
        <input v-model="showCancelled" type="checkbox" />
        Show cancelled
      </label>
      <SelectMenu v-model="studentId" label="Student" :options="studentOptions">
        <template #icon><IconUsers :size="15" :stroke="1.75" /></template>
      </SelectMenu>
      <SegmentedControl v-if="!agendaOnly" v-model="view" label="View" :options="VIEWS" />
      <SegmentedControl v-model="range" label="Show" :options="RANGES" />
    </div>
  </div>
</template>

<style scoped>
.toolbar,
.filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.step {
  justify-content: center;
  width: 28px;
  padding: 0;
}

.next {
  margin-left: -4px;
}

.filters {
  margin-left: auto;
}

.filters :deep(.selected) {
  max-width: 140px;
}

@media (max-width: 767px) {
  .toolbar {
    display: grid;
    grid-template-columns: 44px minmax(0, 1fr) 44px auto;
  }

  .step {
    width: 44px;
  }

  .next {
    grid-area: 1 / 3;
    margin: 0;
  }

  .today {
    grid-area: 1 / 4;
  }

  .step:not(.next) {
    grid-area: 1 / 1;
  }

  .filters {
    grid-column: 1 / -1;
    flex-wrap: nowrap;
    flex-direction: row-reverse;
    margin: 0;
  }

  .filters > * {
    flex: 1;
  }
}
</style>
