<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Popover } from '@mantine-vue/core'
import { IconChevronDown } from '@tabler/icons-vue'
import MiniCalendar from '../../components/MiniCalendar.vue'
import MonthSwitcher from '../../components/MonthSwitcher.vue'
import {
  addDays,
  formatMonthYear,
  formatShortMonth,
  startOfMonth,
  startOfWeek,
} from '../../lib/dates'
import { listLessons } from './api'
import { isCancelled, startOf } from './lessons'
import type { Period } from './useLessons'

const props = defineProps<{ label: string; period: Period; today: Date }>()
const emit = defineEmits<{ jump: [day: Date] }>()

const opened = ref(false)
/** The first day of the month that's showing, which isn't where the page is. */
const month = ref(startOfMonth(props.period.from))

function toggle() {
  month.value = startOfMonth(props.period.from)
  opened.value = !opened.value
}

function jump(day: Date) {
  opened.value = false
  emit('jump', day)
}

const months = computed(() =>
  Array.from({ length: 12 }, (_, i) => new Date(month.value.getFullYear(), i)),
)
const isShowing = (day: Date) => day.getTime() === props.period.from.getTime()

// Dots show which days have lessons
const lessonDays = ref(new Set<string>())
watch([opened, month], async () => {
  if (!opened.value || props.period.range === 'month') return
  const first = startOfWeek(month.value)
  try {
    const lessons = await listLessons(first, addDays(first, 42))
    if (first.getTime() !== startOfWeek(month.value).getTime()) return
    lessonDays.value = new Set(
      lessons
        .filter((lesson) => !isCancelled(lesson))
        .map((lesson) => startOf(lesson).toDateString()),
    )
  } catch (error) {
    // The calendar works without them
    console.error(error)
  }
})
</script>

<template>
  <Popover v-model:opened="opened" position="bottom-start" :offset="4" trap-focus>
    <Popover.Target>
      <button type="button" class="label" title="Go to a date" @click="toggle">
        {{ label }}
        <IconChevronDown :size="14" :stroke="1.75" />
      </button>
    </Popover.Target>
    <Popover.Dropdown aria-label="Go to a date">
      <MiniCalendar
        v-if="period.range === 'week'"
        v-model:month="month"
        :selected="today"
        :week="period.from"
        :has-dot="(day) => lessonDays.has(day.toDateString())"
        @select="jump"
      />
      <template v-else>
        <MonthSwitcher v-model="month" year-only />
        <div class="months">
          <button
            v-for="day in months"
            :key="day.getTime()"
            type="button"
            :class="{ selected: isShowing(day) }"
            :aria-label="formatMonthYear(day)"
            :aria-current="isShowing(day) ? 'date' : undefined"
            @click="jump(day)"
          >
            {{ formatShortMonth(day) }}
          </button>
        </div>
      </template>
    </Popover.Dropdown>
  </Popover>
</template>

<style scoped>
.label {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 28px;
  padding: 0 6px;
  border-radius: var(--radius-sm);
  color: var(--text-strong);
  font-size: 14px;
  font-weight: 600;
  white-space: nowrap;
}

.label svg {
  color: var(--text-muted);
}

.months {
  display: grid;
  grid-template-columns: repeat(3, 72px);
  gap: 4px;
}

.months button {
  height: 36px;
  border-radius: var(--radius-sm);
  color: var(--text-strong);
  font-weight: 500;
}

.months .selected {
  background: var(--text-strong);
  color: var(--bg-sidebar);
}

@media (hover: hover) {
  .label:hover,
  .months button:not(.selected):hover {
    background: var(--bg-control-hover);
  }
}

@media (max-width: 767px) {
  .label,
  .months button {
    height: 44px;
  }

  .months {
    grid-template-columns: repeat(3, 96px);
  }
}
</style>
