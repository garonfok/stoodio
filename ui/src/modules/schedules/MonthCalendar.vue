<script setup lang="ts">
import { computed } from 'vue'
import {
  addDays,
  formatDay,
  formatWeekday,
  isSameDay,
  startOfMonth,
  startOfWeek,
} from '../../lib/dates'
import type { Lesson } from './api'
import LessonBlock from './LessonBlock.vue'
import { startOf } from './lessons'

const props = defineProps<{
  /** The first day of the month. */
  month: Date
  lessons: Lesson[]
  now: Date
  selectedId?: number
  nameOf: (studentId: string) => string
}>()
defineEmits<{ select: [lesson: Lesson]; openWeek: [day: Date] }>()

const MAX_LESSONS = 3

const days = computed(() => {
  const end = startOfMonth(props.month, 1)
  const days: Date[] = []
  // Whole weeks, so it also has the last days of the month before
  for (let day = startOfWeek(props.month); day < end || days.length % 7; ) {
    days.push(day)
    day = addDays(day, 1)
  }
  return days.map((day) => {
    const lessons = props.lessons.filter((lesson) => isSameDay(startOf(lesson), day))
    return {
      day,
      isToday: isSameDay(day, props.now),
      isOutside: day.getMonth() !== props.month.getMonth(),
      lessons: lessons.slice(0, MAX_LESSONS),
      hidden: Math.max(lessons.length - MAX_LESSONS, 0),
    }
  })
})
</script>

<template>
  <div class="scroller">
    <div class="calendar">
      <div class="names" aria-hidden="true">
        <span v-for="{ day } in days.slice(0, 7)" :key="day.getDay()">
          {{ formatWeekday(day) }}
        </span>
      </div>
      <div class="days">
        <div
          v-for="{ day, isToday, isOutside, lessons: shown, hidden } in days"
          :key="day.getTime()"
          class="day"
          :class="{ outside: isOutside }"
          role="group"
          :aria-label="formatDay(day)"
        >
          <span class="number" :class="{ today: isToday }">{{ day.getDate() }}</span>
          <LessonBlock
            v-for="lesson in shown"
            :key="lesson.id"
            class="block"
            small
            :lesson="lesson"
            :student-name="nameOf(lesson.student_id)"
            :now="now"
            :selected="lesson.id === selectedId"
            @click="$emit('select', lesson)"
          />
          <button
            v-if="hidden"
            type="button"
            class="more"
            @click="$emit('openWeek', day)"
          >
            +{{ hidden }} more
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.scroller {
  overflow-x: auto;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

.calendar {
  min-width: 720px;
}

.names,
.days {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
}

.names {
  background: var(--bg-sidebar);
  color: var(--text-muted);
  font-size: 12px;
}

.names span {
  display: grid;
  place-items: center;
  height: 32px;
}

.day {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-height: 108px;
  padding: 4px;
  border-top: 1px solid var(--border);
}

.day:not(:nth-child(7n + 1)) {
  border-left: 1px solid var(--border);
}

.outside {
  background: var(--bg-sidebar);
}

.number {
  display: grid;
  place-items: center;
  align-self: flex-start;
  min-width: 24px;
  height: 24px;
  border-radius: 12px;
  color: var(--text-strong);
  font-size: 12px;
  font-weight: 600;
}

.outside .number {
  color: #8f8f8f;
}

.number.today {
  background: var(--text-strong);
  color: var(--bg-sidebar);
}

.block {
  height: 22px;
}

.more {
  align-self: flex-start;
  height: 20px;
  padding: 0 5px;
  border-radius: var(--radius-sm);
  color: var(--text-muted);
  font-size: 12px;
}

@media (hover: hover) {
  .more:hover {
    background: var(--bg-control);
    color: var(--text-strong);
  }
}
</style>
