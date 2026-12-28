<script setup lang="ts">
import { computed } from 'vue'
import { IconArrowBackUp, IconMapPin, IconVideo } from '@tabler/icons-vue'
import { formatTime } from '../../lib/dates'
import type { CancelReason, Lesson } from '../schedules/api'
import CancelMenu from '../schedules/CancelMenu.vue'
import { CANCEL_REASONS, isCancelled } from '../schedules/lessons'

const props = defineProps<{
  lesson: Lesson
  studentName: string
  instrument?: string
  isCurrent: boolean
  started: boolean
  done: boolean
  saving: boolean
}>()
defineEmits<{ cancel: [reason: CancelReason]; undo: [] }>()

const online = computed(() => props.lesson.lesson_format === 'online')

const location = computed(() => {
  const { address } = props.lesson
  if (online.value) return props.lesson.online_link ? 'Online' : 'Online, no link yet'
  if (!address) return 'No address yet'
  return [address.name, address.line_1].filter(Boolean).join(', ')
})
</script>

<template>
  <li class="row" :class="{ current: isCurrent, past: done || isCancelled(lesson) }">
    <time :datetime="lesson.scheduled_date">
      {{ formatTime(new Date(lesson.scheduled_date)) }}
    </time>

    <div class="details">
      <div class="name">
        <h3>{{ studentName }}</h3>
        <span v-if="isCurrent" class="badge">{{ started ? 'Now' : 'Next' }}</span>
      </div>
      <div class="meta">
        <span v-if="instrument">{{ instrument }}</span>
        <span class="location">
          <component :is="online ? IconVideo : IconMapPin" :size="15" :stroke="1.75" />
          {{ location }}
        </span>
      </div>
    </div>

    <div class="actions">
      <template v-if="isCancelled(lesson)">
        <span class="reason">{{ CANCEL_REASONS[lesson.status] }}</span>
        <button
          type="button"
          class="button button-outline"
          :disabled="saving"
          :aria-label="`Undo cancelling lesson with ${studentName}`"
          @click="$emit('undo')"
        >
          <IconArrowBackUp :size="14" :stroke="1.75" />
          Undo
        </button>
      </template>
      <template v-else>
        <span v-if="done" class="done">Done</span>
        <a
          v-if="isCurrent && online && lesson.online_link"
          class="button button-primary"
          :href="lesson.online_link"
          target="_blank"
          rel="noopener noreferrer"
        >
          <IconVideo :size="15" :stroke="1.75" />
          Join
        </a>
        <CancelMenu
          :student-name="studentName"
          :started="started"
          :disabled="saving"
          @cancel="$emit('cancel', $event)"
        />
      </template>
    </div>
  </li>
</template>

<style scoped>
.row {
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr) auto;
  align-items: center;
  gap: 4px 16px;
  padding: 14px;
}

.row + .row {
  border-top: 1px solid var(--border);
}

.current {
  background: var(--bg-control);
}

time {
  color: var(--text-strong);
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}

.name,
.meta,
.location,
.actions {
  display: flex;
  align-items: center;
}

.name {
  flex-wrap: wrap;
  gap: 4px 10px;
}

h3 {
  font-size: 14px;
  overflow-wrap: anywhere;
}

.current h3 {
  font-size: 16px;
}

.past time,
.past h3 {
  color: var(--text-muted);
}

.badge {
  padding: 1px 7px;
  border-radius: var(--radius-sm);
  background: #1c3a36;
  color: #5cc4b6;
  font-size: 12px;
  font-weight: 600;
}

.meta {
  flex-wrap: wrap;
  gap: 2px 14px;
  margin-top: 2px;
  color: var(--text-muted);
}

.location {
  gap: 5px;
}

.location svg {
  flex: none;
}

.actions {
  justify-content: flex-end;
  gap: 8px;
}

.done {
  color: var(--text-muted);
}

.reason {
  padding: 3px 8px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  font-size: 12px;
  white-space: nowrap;
}

@media (max-width: 767px) {
  .row {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
