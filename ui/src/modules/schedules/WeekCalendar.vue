<script setup lang="ts">
import { computed } from 'vue'
import {
  addDays,
  formatDay,
  formatHour,
  formatTime,
  formatWeekday,
  isSameDay,
} from '../../lib/dates'
import type { Lesson } from './api'
import { HOUR_HEIGHT, hoursFor, offsetOf, placeLessons } from './calendar'
import LessonBlock from './LessonBlock.vue'
import { startOf } from './lessons'

const props = defineProps<{
  monday: Date
  lessons: Lesson[]
  now: Date
  selectedId?: number
  nameOf: (studentId: string) => string
}>()
defineEmits<{ select: [lesson: Lesson]; add: [startsAt: Date] }>()

const hours = computed(() => hoursFor(props.lessons))

const days = computed(() =>
  Array.from({ length: 7 }, (_, i) => {
    const day = addDays(props.monday, i)
    return {
      day,
      isToday: isSameDay(day, props.now),
      lessons: placeLessons(
        props.lessons.filter((lesson) => isSameDay(startOf(lesson), day)),
      ),
      // Lessons are added in advance, so past hours can't be clicked
      freeHours: hours.value
        .map((hour) => new Date(day.getFullYear(), day.getMonth(), day.getDate(), hour))
        .filter((startsAt) => startsAt > props.now),
    }
  }),
)

const top = (date: Date) => `${offsetOf(date, hours.value[0])}px`

const heightOf = (lesson: Lesson) =>
  Math.max((lesson.duration_mins / 60) * HOUR_HEIGHT, 22)

const nowTop = computed(() => {
  const offset = offsetOf(props.now, hours.value[0])
  const isVisible = offset >= 0 && offset <= hours.value.length * HOUR_HEIGHT
  return isVisible ? `${offset}px` : null
})
</script>

<template>
  <div class="scroller">
    <div class="calendar" :style="{ '--hour': `${HOUR_HEIGHT}px` }">
      <div class="days header">
        <span />
        <div v-for="{ day, isToday } in days" :key="day.getTime()" class="day-name">
          {{ formatWeekday(day) }}
          <span class="number" :class="{ today: isToday }">{{ day.getDate() }}</span>
        </div>
      </div>

      <div class="days grid" :style="{ height: `${hours.length * HOUR_HEIGHT}px` }">
        <div class="hours" aria-hidden="true">
          <span v-for="hour in hours" :key="hour">
            {{ formatHour(new Date(2026, 0, 1, hour)) }}
          </span>
        </div>
        <div
          v-for="{ day, isToday, lessons: placed, freeHours } in days"
          :key="day.getTime()"
          class="day"
          role="group"
          :aria-label="formatDay(day)"
        >
          <!-- A shortcut for the mouse. Everyone else has the Add lesson button -->
          <button
            v-for="startsAt in freeHours"
            :key="startsAt.getTime()"
            type="button"
            class="slot"
            tabindex="-1"
            aria-hidden="true"
            :title="`Add lesson at ${formatTime(startsAt)}`"
            :style="{ top: top(startsAt) }"
            @click="$emit('add', startsAt)"
          >
            + Add lesson
          </button>
          <LessonBlock
            v-for="{ lesson, lane, lanes } in placed"
            :key="lesson.id"
            class="block"
            :style="{
              top: `calc(${top(startOf(lesson))} + 1px)`,
              left: `calc(${(lane / lanes) * 100}% + 3px)`,
              width: `calc(${100 / lanes}% - 6px)`,
              height: `${heightOf(lesson) - 3}px`,
            }"
            :lesson="lesson"
            :student-name="nameOf(lesson.student_id)"
            :now="now"
            :selected="lesson.id === selectedId"
            :small="lesson.duration_mins < 45"
            @click="$emit('select', lesson)"
          />
          <div
            v-if="isToday && nowTop"
            class="now"
            aria-hidden="true"
            :style="{ top: nowTop }"
          />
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

.days {
  display: grid;
  grid-template-columns: 52px repeat(7, minmax(0, 1fr));
}

.header {
  border-bottom: 1px solid var(--border);
  background: var(--bg-sidebar);
}

.day-name {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 40px;
  border-left: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 12px;
}

.number {
  display: grid;
  place-items: center;
  min-width: 24px;
  height: 24px;
  border-radius: 12px;
  color: var(--text-strong);
  font-size: 13px;
  font-weight: 600;
}

.today {
  background: var(--text-strong);
  color: var(--bg-sidebar);
}

.grid {
  background: repeating-linear-gradient(
    to bottom,
    transparent 0 calc(var(--hour) - 1px),
    var(--bg-control) calc(var(--hour) - 1px) var(--hour)
  );
}

.hours span {
  display: block;
  height: var(--hour);
  padding: 4px 8px 0 0;
  color: var(--text-muted);
  font-size: 11px;
  text-align: right;
  white-space: nowrap;
}

.day {
  position: relative;
  border-left: 1px solid var(--border);
}

.slot {
  position: absolute;
  right: 3px;
  left: 3px;
  height: calc(var(--hour) - 2px);
  border: 1px dashed var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--bg-sidebar);
  font-size: 12px;
  opacity: 0;
}

@media (hover: hover) {
  .slot:hover {
    opacity: 1;
  }
}

.block {
  position: absolute;
  z-index: 2;
}

.now {
  position: absolute;
  right: 0;
  left: 0;
  z-index: 1;
  height: 2px;
  background: var(--now-text);
  pointer-events: none;
}

.now::before {
  position: absolute;
  top: -3px;
  left: -4px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--now-text);
  content: '';
}
</style>
