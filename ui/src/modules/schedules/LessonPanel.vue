<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import {
  IconArrowBackUp,
  IconClock,
  IconLinkOff,
  IconMapPin,
  IconPencil,
  IconRepeat,
  IconTrash,
  IconVideo,
  IconX,
} from '@tabler/icons-vue'
import NotesForm from '../../components/NotesForm.vue'
import { formatDay, formatShortDay, formatTime, toTimeInput } from '../../lib/dates'
import type { Student } from '../students/api'
import { addressRest, addressTitle, mapsUrl, shortLink } from './address'
import {
  cancelLesson,
  listStudentLessons,
  listStudentSchedules,
  reopenLesson,
  updateLesson,
  type DayOfWeek,
  type Lesson,
  type Schedule,
} from './api'
import CancelFutureDialog from './CancelFutureDialog.vue'
import CancelMenu from './CancelMenu.vue'
import DeleteLessonDialog from './DeleteLessonDialog.vue'
import LessonForm, { type SavedLesson } from './LessonForm.vue'
import {
  CANCEL_REASONS,
  hasStarted,
  isCancelled,
  isDone,
  isOn,
  startOf,
  upcomingFrom,
} from './lessons'

const props = defineProps<{
  lesson: Lesson
  studentName: string
  instrument?: string
  students: Student[]
  now: Date
  saving: boolean
  change: (action: () => Promise<unknown>) => Promise<void>
  reload: () => Promise<void>
}>()
const emit = defineEmits<{
  close: []
  saved: [lesson: SavedLesson]
  deleted: []
}>()

const DAYS: Record<DayOfWeek, string> = {
  sun: 'Sundays',
  mon: 'Mondays',
  tue: 'Tuesdays',
  wed: 'Wednesdays',
  thu: 'Thursdays',
  fri: 'Fridays',
  sat: 'Saturdays',
}
const DAY_KEYS = Object.keys(DAYS) as DayOfWeek[]

const NOTES_SHOWN = 2

/** The student's other lessons, newest first, and their weekly schedules. */
const history = shallowRef<{
  studentId: string
  lessons: Lesson[]
  schedules: Schedule[]
}>()

async function loadHistory() {
  const studentId = props.lesson.student_id
  try {
    const [lessons, schedules] = await Promise.all([
      listStudentLessons(studentId),
      listStudentSchedules(studentId),
    ])
    // Another student's lesson may be open by now
    if (studentId === props.lesson.student_id) {
      history.value = { studentId, lessons, schedules }
    }
  } catch (error) {
    // The panel still works without it, and the next refresh tries again
    console.error(error)
  }
}
// now changes with every reload of the page's lessons
watch([() => props.lesson.student_id, () => props.now], loadHistory, { immediate: true })

const loaded = computed(() =>
  history.value?.studentId === props.lesson.student_id ? history.value : undefined,
)

const start = computed(() => startOf(props.lesson))
const done = computed(() => isDone(props.lesson, props.now))
const isCurrent = computed(() => isOn(props.lesson, props.now))
const online = computed(() => props.lesson.lesson_format === 'online')

const repeats = computed(() => {
  if (props.lesson.schedule_id === null) return 'One-time lesson'
  const schedule = loaded.value?.schedules.find((s) => s.id === props.lesson.schedule_id)
  const isUsual =
    !schedule ||
    (schedule.day_of_week === DAY_KEYS[start.value.getDay()] &&
      schedule.start_time === toTimeInput(start.value))
  // The schedule may have changed since an old lesson
  if (isUsual || done.value || isCancelled(props.lesson)) return 'Every week'
  const time = formatTime(new Date(`2026-01-01T${schedule.start_time}`))
  return `Usually ${DAYS[schedule.day_of_week]} at ${time}`
})

const previousNotes = computed(() =>
  (loaded.value?.lessons ?? [])
    .filter((l) => l.notes && !isCancelled(l) && startOf(l) < start.value)
    .slice(0, NOTES_SHOWN),
)

const upcoming = computed(() =>
  upcomingFrom(loaded.value?.lessons ?? [], props.lesson, props.now),
)
const hasFuture = computed(() => upcoming.value.some((l) => l.id !== props.lesson.id))

const dialog = ref<'edit' | 'cancelFuture' | 'delete'>()

watch(
  () => props.lesson.id,
  () => (dialog.value = undefined),
)

function onSaved(lesson: SavedLesson) {
  dialog.value = undefined
  emit('saved', lesson)
}

function onFutureCancelled() {
  dialog.value = undefined
  void props.reload()
}

async function saveNotes(notes: string | null) {
  await updateLesson(props.lesson.id, { notes })
  await props.reload()
}
</script>

<template>
  <aside class="panel" aria-label="Lesson details" @keydown.esc="$emit('close')">
    <header>
      <div>
        <h2>{{ studentName }}</h2>
        <p class="subtitle">
          <span v-if="instrument">{{ instrument }}</span>
          <span v-if="isCurrent" class="badge">Now</span>
          <span v-else-if="done">Done</span>
        </p>
      </div>
      <button
        type="button"
        class="icon-button close"
        aria-label="Close lesson"
        @click="$emit('close')"
      >
        <IconX :size="16" :stroke="1.75" />
      </button>
    </header>

    <div class="actions">
      <template v-if="isCancelled(lesson)">
        <span class="reason">{{ CANCEL_REASONS[lesson.status] }}</span>
        <button
          type="button"
          class="button button-outline"
          :disabled="saving"
          @click="change(() => reopenLesson(lesson.id))"
        >
          <IconArrowBackUp :size="14" :stroke="1.75" />
          Undo
        </button>
      </template>
      <template v-else>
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
        <button v-if="!done" type="button" class="button" @click="dialog = 'edit'">
          <IconPencil :size="14" :stroke="1.75" />
          Edit
        </button>
        <CancelMenu
          :student-name="studentName"
          :started="hasStarted(lesson, now)"
          :disabled="saving"
          :has-future="hasFuture"
          align-left
          @cancel="(reason) => change(() => cancelLesson(lesson.id, reason))"
          @cancel-future="dialog = 'cancelFuture'"
        />
      </template>
      <button
        type="button"
        class="icon-button delete"
        aria-label="Delete lesson"
        title="Delete lesson"
        @click="dialog = 'delete'"
      >
        <IconTrash :size="16" :stroke="1.75" />
      </button>
    </div>

    <ul class="details">
      <li>
        <IconClock :size="16" :stroke="1.75" />
        <div>
          <strong>{{ formatDay(start) }}</strong>
          <br />
          {{ formatTime(start) }}
        </div>
      </li>
      <li>
        <IconRepeat :size="16" :stroke="1.75" />
        {{ repeats }}
      </li>
      <li v-if="online && lesson.online_link">
        <IconVideo :size="16" :stroke="1.75" />
        <a
          class="link"
          :href="lesson.online_link"
          target="_blank"
          rel="noopener noreferrer"
          >{{ shortLink(lesson.online_link) }}</a
        >
      </li>
      <li v-else-if="!online && lesson.address">
        <IconMapPin :size="16" :stroke="1.75" />
        <div>
          <a
            class="link"
            :href="mapsUrl(lesson.address)"
            target="_blank"
            rel="noopener noreferrer"
            >{{ addressTitle(lesson.address) }}</a
          >
          <p class="muted">{{ addressRest(lesson.address) }}</p>
        </div>
      </li>
      <li v-else>
        <IconLinkOff :size="16" :stroke="1.75" />
        {{ online ? 'Online, no link yet' : 'No address yet' }}
      </li>
    </ul>

    <NotesForm
      :draft-key="`lesson-${lesson.id}`"
      :saved="lesson.notes"
      placeholder="What you worked on, and what to practice"
      :save="saveNotes"
    />

    <section class="previous">
      <h3>Previous lesson notes</h3>
      <article v-for="l in previousNotes" :key="l.id">
        <p class="muted">{{ formatShortDay(startOf(l)) }}</p>
        <p class="text">{{ l.notes }}</p>
      </article>
      <p v-if="loaded && !previousNotes.length" class="muted">
        No notes from previous lessons.
      </p>
    </section>

    <LessonForm
      v-if="dialog === 'edit'"
      :lesson="lesson"
      :students="students"
      :now="now"
      @close="dialog = undefined"
      @saved="onSaved"
    />
    <CancelFutureDialog
      v-else-if="dialog === 'cancelFuture' && loaded && upcoming.length"
      :student-name="studentName"
      :lessons="upcoming"
      :schedules="loaded.schedules"
      @close="dialog = undefined"
      @saved="onFutureCancelled"
    />
    <DeleteLessonDialog
      v-else-if="dialog === 'delete'"
      :lesson="lesson"
      :student-name="studentName"
      :done="done"
      @close="dialog = undefined"
      @saved="$emit('deleted')"
    />
  </aside>
</template>

<style scoped>
.panel {
  display: grid;
  align-content: start;
  gap: 16px;
  min-width: 0;
  padding: 20px 16px;
}

header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

h2 {
  font-size: 16px;
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.subtitle {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 2px;
  color: var(--text-muted);
}

.close {
  flex: none;
  margin: -3px -6px 0 0;
}

.actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.delete {
  flex: none;
  margin-left: auto;
}

.details {
  display: grid;
  gap: 10px;
  padding: 14px 0;
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  line-height: 1.45;
}

.details li {
  display: flex;
  gap: 10px;
}

.details svg {
  flex: none;
  margin-top: 1px;
  color: var(--text-muted);
}

strong {
  color: var(--text-strong);
  font-weight: 500;
}

.muted {
  color: var(--text-muted);
}

.previous {
  display: grid;
  gap: 10px;
}

article {
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-sidebar);
}

article .muted {
  margin-bottom: 2px;
  font-size: 12px;
}

.text {
  line-height: 1.5;
  white-space: pre-line;
  overflow-wrap: anywhere;
}

@media (max-width: 767px) {
  .panel {
    padding-top: 18px;
  }

  h2 {
    font-size: 20px;
  }

  .icon-button {
    width: 44px;
    height: 44px;
  }

  .close {
    margin: -6px -10px 0 0;
  }

  .actions .button {
    flex: 1;
    justify-content: center;
  }
}
</style>
