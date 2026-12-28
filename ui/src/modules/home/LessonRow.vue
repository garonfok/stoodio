<script setup lang="ts">
import { computed } from 'vue'
import { IconArrowBackUp, IconVideo } from '@tabler/icons-vue'
import { formatTime } from '../../lib/dates'
import type { CancelReason, Lesson } from '../schedules/api'
import CancelMenu from '../schedules/CancelMenu.vue'
import LessonLocation from '../schedules/LessonLocation.vue'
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
        <LessonLocation :lesson="lesson" />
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

.meta {
  flex-wrap: wrap;
  gap: 2px 14px;
  margin-top: 2px;
  color: var(--text-muted);
}

.actions {
  justify-content: flex-end;
  gap: 8px;
}

.done {
  color: var(--text-muted);
}

@media (max-width: 767px) {
  .row {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
