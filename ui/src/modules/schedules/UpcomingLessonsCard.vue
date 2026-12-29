<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconAlertCircle, IconPlus, IconRepeat } from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'
import ShowAllButton from '../../components/ShowAllButton.vue'
import type { Lesson, Schedule } from './api'
import LessonLocation from './LessonLocation.vue'
import { endOf, startOf } from './lessons'
import StudentLessonRow from './StudentLessonRow.vue'
import { weeklyTimes } from './weekly'

const props = defineProps<{
  /** All of the student's lessons. */
  lessons: Lesson[]
  schedules: Schedule[]
  now: Date
  /** Inactive students can't have new lessons. */
  isActive: boolean
}>()
defineEmits<{ add: []; openLessons: [] }>()

const SHORT_LIST = 4

const weekly = computed(() => weeklyTimes(props.schedules, props.now))

const showAll = ref(false)
/** Soonest first. Includes one that's on now, and cancelled ones. */
const upcoming = computed(() =>
  props.lessons
    .filter((lesson) => endOf(lesson) > props.now)
    .sort((a, b) => startOf(a).getTime() - startOf(b).getTime()),
)
const visible = computed(() =>
  showAll.value ? upcoming.value : upcoming.value.slice(0, SHORT_LIST),
)
</script>

<template>
  <PanelCard title="Upcoming lessons">
    <template #actions>
      <button type="button" class="link open wide-only" @click="$emit('openLessons')">
        Open in Lessons
      </button>
      <button v-if="isActive" type="button" class="button" @click="$emit('add')">
        <IconPlus :size="14" :stroke="1.75" />
        Add lesson
      </button>
    </template>
    <template #header>
      <div class="weekly">
        <IconRepeat :size="15" :stroke="1.75" />
        <div>
          <p v-for="time in weekly" :key="time.id">
            {{ time.text }}<span class="muted">, {{ time.duration }} min</span>
          </p>
          <p v-if="!weekly.length" class="muted">No weekly lesson</p>
        </div>
      </div>
    </template>

    <ul v-if="visible.length">
      <StudentLessonRow
        v-for="lesson in visible"
        :key="lesson.id"
        :lesson="lesson"
        :now="now"
      >
        <LessonLocation :lesson="lesson" />
        <p v-if="lesson.notes">{{ lesson.notes }}</p>
      </StudentLessonRow>
    </ul>
    <p v-else class="empty">
      <IconAlertCircle v-if="isActive" :size="15" :stroke="1.75" />
      No lessons booked
    </p>

    <ShowAllButton
      v-if="upcoming.length > SHORT_LIST"
      v-model="showAll"
      :count="upcoming.length"
    />
    <button type="button" class="link open phone-only" @click="$emit('openLessons')">
      Open in Lessons
    </button>
  </PanelCard>
</template>

<style scoped>
.open {
  text-decoration-line: underline;
}

.phone-only {
  display: none;
}

.weekly {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}

.weekly svg {
  flex: none;
  margin-top: 1px;
  color: var(--text-muted);
}

.muted {
  color: var(--text-muted);
}

.empty {
  display: flex;
  gap: 6px;
  padding: 14px;
}

.empty svg {
  margin-top: 1px;
  color: var(--required);
}

/* There's no room for it next to the title */
@media (max-width: 767px) {
  .wide-only {
    display: none;
  }

  .phone-only {
    display: block;
    width: 100%;
    min-height: 44px;
    padding: 0 14px;
    border-top: 1px solid var(--border);
    text-align: left;
  }
}
</style>
