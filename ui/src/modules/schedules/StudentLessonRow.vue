<script setup lang="ts">
import { computed } from 'vue'
import { formatShortDay, formatTime, isSameDay, withYear } from '../../lib/dates'
import type { Lesson } from './api'
import { CANCEL_REASONS, isCancelled, isOn, startOf } from './lessons'

const props = defineProps<{ lesson: Lesson; now: Date }>()

const day = computed(() => {
  const start = startOf(props.lesson)
  if (isSameDay(start, props.now)) return 'Today'
  return withYear(formatShortDay(start), start, props.now)
})
</script>

<template>
  <li>
    <p class="when">
      <span class="day" :class="{ cancelled: isCancelled(lesson) }">{{ day }}</span>
      <span class="time">{{ formatTime(startOf(lesson)) }}</span>
    </p>
    <div class="details"><slot /></div>
    <span v-if="isCancelled(lesson)" class="reason">
      {{ CANCEL_REASONS[lesson.status] }}
    </span>
    <span v-else-if="isOn(lesson, now)" class="badge">Now</span>
  </li>
</template>

<style scoped>
li {
  display: grid;
  grid-template-columns: 108px minmax(0, 1fr) auto;
  align-items: start;
  gap: 16px;
  padding: 10px 14px;
}

li + li {
  border-top: 1px solid var(--border);
}

.when {
  display: grid;
  font-variant-numeric: tabular-nums;
}

.day {
  color: var(--text-strong);
  font-weight: 500;
}

.cancelled {
  color: var(--text-muted);
  text-decoration: line-through;
}

.time {
  color: var(--text-muted);
  font-size: 12px;
}

.details {
  display: grid;
  justify-items: start;
  gap: 4px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

@media (max-width: 767px) {
  li {
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 4px 10px;
  }

  .details {
    grid-column: span 2;
    grid-row: 2;
  }
}
</style>
