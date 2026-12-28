<script setup lang="ts">
import { computed } from 'vue'
import { IconLinkOff, IconVideo } from '@tabler/icons-vue'
import { formatDay, formatTime } from '../../lib/dates'
import type { Lesson } from './api'
import { CANCEL_REASONS, isCancelled, isDone, isOn, locationOf, startOf } from './lessons'

const props = defineProps<{
  lesson: Lesson
  studentName: string
  now: Date
  selected: boolean
  /** Puts the name and time on one line. */
  small?: boolean
}>()

const label = computed(() => {
  const start = startOf(props.lesson)
  const when = `${props.studentName}, ${formatDay(start)} at ${formatTime(start)}`
  return isCancelled(props.lesson)
    ? `${when}, ${CANCEL_REASONS[props.lesson.status]}`
    : when
})

const time = computed(() => {
  if (props.lesson.status === 'no_show') return CANCEL_REASONS.no_show
  const text = formatTime(startOf(props.lesson))
  // 4:00 instead of 4:00 PM
  return props.small ? text.replace(/\s?[AP]M$/i, '') : text
})

const icon = computed(() => {
  if (!locationOf(props.lesson)) return IconLinkOff
  return props.lesson.lesson_format === 'online' ? IconVideo : null
})
</script>

<template>
  <button
    type="button"
    class="lesson"
    :class="{
      small,
      selected,
      on: isOn(lesson, now),
      done: isDone(lesson, now),
      cancelled: isCancelled(lesson),
    }"
    :aria-label="label"
    :aria-pressed="selected"
  >
    <span class="name">{{ studentName }}</span>
    <span class="time">
      {{ time }}
      <component :is="icon" v-if="icon && !small" :size="12" :stroke="1.75" />
    </span>
  </button>
</template>

<style scoped>
.lesson {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 0 7px;
  overflow: hidden;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: #2c2c2c;
  color: var(--text-strong);
  text-align: left;
  container-type: inline-size;
}

.small {
  flex-direction: row;
  align-items: center;
  justify-content: flex-start;
  gap: 6px;
}

.name {
  min-width: 0;
  overflow: hidden;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.time {
  display: flex;
  flex: none;
  align-items: center;
  gap: 5px;
  color: var(--text-muted);
  font-size: 11px;
  line-height: 1.35;
  white-space: nowrap;
}

/* Lessons at the same time share the width. The name matters more */
@container (max-width: 64px) {
  .small .time {
    display: none;
  }
}

.done {
  border-color: var(--border);
  background: var(--bg-raised);
  color: var(--text-muted);
}

.on {
  border-color: var(--now-border);
  background: var(--now-bg);
}

.cancelled {
  border-color: #5a5a5a;
  border-style: dashed;
  background: var(--bg);
  color: var(--text-muted);
}

.cancelled .name {
  text-decoration: line-through;
}

.selected {
  border-color: var(--text-strong);
}

@media (hover: hover) {
  .lesson:hover {
    border-color: var(--text-muted);
  }
}
</style>
