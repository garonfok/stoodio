<script setup lang="ts">
import { computed } from 'vue'
import { IconChevronRight } from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'
import { formatDay, formatTime, isSameDay } from '../../lib/dates'
import { plural } from '../../lib/format'
import type { Lesson } from './api'
import LessonLocation from './LessonLocation.vue'
import {
  CANCEL_REASONS,
  countLessons,
  isCancelled,
  isDone,
  isOn,
  startOf,
} from './lessons'

const props = defineProps<{
  lessons: Lesson[]
  now: Date
  selectedId?: number
  nameOf: (studentId: string) => string
  instrumentOf: (studentId: string) => string | undefined
}>()
defineEmits<{ select: [lesson: Lesson] }>()

const days = computed(() => {
  const days: { day: Date; lessons: Lesson[] }[] = []
  for (const lesson of props.lessons) {
    const start = startOf(lesson)
    const last = days.at(-1)
    if (last && isSameDay(last.day, start)) last.lessons.push(lesson)
    else days.push({ day: start, lessons: [lesson] })
  }
  return days
})

const labelFor = (lesson: Lesson) =>
  `Open lesson with ${props.nameOf(lesson.student_id)} at ${formatTime(startOf(lesson))}`

function noteFor(lessons: Lesson[]) {
  const { total } = countLessons(lessons, props.now)
  return total ? plural(total, 'lesson') : 'All cancelled'
}
</script>

<template>
  <p v-if="!days.length" class="empty">No lessons to show.</p>
  <div v-else class="agenda">
    <PanelCard
      v-for="{ day, lessons: list } in days"
      :key="day.toDateString()"
      :title="formatDay(day)"
      :tag="isSameDay(day, now) ? 'Today' : undefined"
      :note="noteFor(list)"
    >
      <ul>
        <li
          v-for="lesson in list"
          :key="lesson.id"
          :class="{
            muted: isDone(lesson, now) || isCancelled(lesson),
            selected: lesson.id === selectedId,
          }"
        >
          <!-- Covers the row, so clicking anywhere but a link opens the lesson -->
          <button
            type="button"
            class="open"
            :aria-label="labelFor(lesson)"
            @click="$emit('select', lesson)"
          />
          <time :datetime="lesson.scheduled_date">{{ formatTime(startOf(lesson)) }}</time>
          <div class="details">
            <h3>{{ nameOf(lesson.student_id) }}</h3>
            <div class="meta">
              <span v-if="instrumentOf(lesson.student_id)">
                {{ instrumentOf(lesson.student_id) }}
              </span>
              <LessonLocation :lesson="lesson" />
            </div>
            <p v-if="lesson.notes" class="notes">{{ lesson.notes }}</p>
          </div>
          <span v-if="isCancelled(lesson)" class="status reason">
            {{ CANCEL_REASONS[lesson.status] }}
          </span>
          <span v-else-if="isOn(lesson, now)" class="status badge">Now</span>
          <span v-else-if="isDone(lesson, now)" class="status">Done</span>
          <IconChevronRight class="chevron" :size="16" :stroke="1.75" />
        </li>
      </ul>
    </PanelCard>
  </div>
</template>

<style scoped>
.empty {
  padding: 32px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  text-align: center;
}

.agenda {
  display: grid;
  gap: 10px;
}

li {
  position: relative;
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr) auto auto;
  align-items: center;
  gap: 2px 16px;
  padding: 12px 14px;
}

li + li {
  border-top: 1px solid var(--border);
}

.open {
  position: absolute;
  inset: 0;
}

.selected {
  background: var(--bg-control);
}

@media (hover: hover) {
  li:hover {
    background: var(--bg-raised);
  }
}

time,
h3 {
  color: var(--text-strong);
}

.muted time,
.muted h3 {
  color: var(--text-muted);
}

time {
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}

.details {
  display: grid;
  gap: 2px;
}

h3 {
  font-size: 14px;
  overflow-wrap: anywhere;
}

.meta {
  display: flex;
  flex-wrap: wrap;
  gap: 2px 14px;
  color: var(--text-muted);
}

/* Keeps the link above the button that covers the row */
.meta :deep(a) {
  position: relative;
}

.notes {
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status {
  color: var(--text-muted);
}

.reason {
  color: var(--text);
}

.badge {
  color: var(--now-text);
}

.chevron {
  grid-column: 4;
  color: var(--text-muted);
}

@media (max-width: 767px) {
  li {
    grid-template-columns: 66px minmax(0, 1fr) auto;
    align-items: start;
    gap: 4px 10px;
  }

  .chevron {
    grid-area: 1 / 3;
    margin-top: 2px;
  }

  .status {
    grid-column: 2;
    justify-self: start;
  }
}
</style>
