<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  addDays,
  formatFullDay,
  formatWeekday,
  isSameDay,
  startOfMonth,
  startOfWeek,
} from '../lib/dates'
import MonthSwitcher from './MonthSwitcher.vue'

const props = defineProps<{
  /** Shown filled in. */
  selected?: Date
  /** Highlights the week this date is in. */
  week?: Date
  /** Puts a dot under a day. */
  hasDot?: (day: Date) => boolean
}>()
defineEmits<{ select: [day: Date] }>()
/** The first day of the month that's showing. */
const month = defineModel<Date>('month', { required: true })

// Always six weeks, so the size doesn't change from month to month
const weeks = computed(() => {
  const first = startOfWeek(month.value)
  return Array.from({ length: 6 }, (_, week) =>
    Array.from({ length: 7 }, (_, day) => addDays(first, week * 7 + day)),
  )
})

const isSelected = (day: Date) => !!props.selected && isSameDay(day, props.selected)
const isHighlighted = (monday: Date) =>
  !!props.week && isSameDay(monday, startOfWeek(props.week))

/** Tab reaches one day, and the arrow keys move between them. */
const tabStop = computed(() => {
  const days = weeks.value.flat()
  return (
    days.find(isSelected) ??
    days.find((day) => !!props.week && isSameDay(day, props.week)) ??
    startOfMonth(month.value)
  )
})

const grid = ref<HTMLElement>()
const STEPS: Record<string, number> = {
  ArrowLeft: -1,
  ArrowRight: 1,
  ArrowUp: -7,
  ArrowDown: 7,
}

function onKeydown(event: KeyboardEvent) {
  const step = STEPS[event.key]
  if (!step) return
  event.preventDefault()
  const days = [...(grid.value?.querySelectorAll('button') ?? [])]
  days[days.indexOf(event.target as HTMLButtonElement) + step]?.focus()
}
</script>

<template>
  <MonthSwitcher v-model="month" />
  <div class="names" aria-hidden="true">
    <span v-for="day in weeks[0]" :key="day.getDay()">
      {{ formatWeekday(day).slice(0, 2) }}
    </span>
  </div>
  <div ref="grid" @keydown="onKeydown">
    <div
      v-for="days in weeks"
      :key="days[0].getTime()"
      class="week"
      :class="{ highlighted: isHighlighted(days[0]) }"
    >
      <button
        v-for="day in days"
        :key="day.getTime()"
        type="button"
        :class="{
          selected: isSelected(day),
          outside: day.getMonth() !== month.getMonth(),
          dot: hasDot?.(day),
        }"
        :tabindex="isSameDay(day, tabStop) ? 0 : -1"
        :data-autofocus="isSameDay(day, tabStop) || undefined"
        :aria-label="formatFullDay(day)"
        :aria-current="isSelected(day) ? 'date' : undefined"
        @click="$emit('select', day)"
      >
        {{ day.getDate() }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.names,
.week {
  --size: 32px;

  display: grid;
  grid-template-columns: repeat(7, var(--size));
}

.names {
  color: var(--text-muted);
  font-size: 11px;
  text-align: center;
}

.week {
  margin-top: 2px;
  border-radius: calc(var(--size) / 2);
}

.highlighted {
  background: #3a3a3a;
}

button {
  position: relative;
  height: var(--size);
  padding-bottom: 4px;
  border-radius: 50%;
  color: var(--text-strong);
  font-size: 12px;
}

.outside {
  color: #8f8f8f;
}

.selected {
  background: var(--text-strong);
  color: var(--bg-sidebar);
}

.dot::after {
  position: absolute;
  bottom: 5px;
  left: calc(50% - 2px);
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--text-muted);
  content: '';
}

.selected.dot::after {
  background: var(--bg-sidebar);
}

@media (hover: hover) {
  button:not(.selected):hover {
    background: var(--border-strong);
  }
}

@media (max-width: 767px) {
  .names,
  .week {
    --size: 44px;
  }

  button {
    font-size: 14px;
  }

  .dot::after {
    bottom: 8px;
  }
}
</style>
