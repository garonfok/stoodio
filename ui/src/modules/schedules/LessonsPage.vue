<script setup lang="ts">
import { computed, ref } from 'vue'
import { useMediaQuery } from '@mantine-vue/hooks'
import { IconCalendarPlus, IconPlus } from '@tabler/icons-vue'
import PageHeader from '../../components/PageHeader.vue'
import { formatMonth, isSameDay, startOfWeek } from '../../lib/dates'
import { plural } from '../../lib/format'
import { studioNow } from '../../lib/timeZone'
import { createLessonsForMonth, type Lesson } from './api'
import LessonForm, { type SavedLesson } from './LessonForm.vue'
import LessonPanel from './LessonPanel.vue'
import { countLessons, isCancelled, startOf } from './lessons'
import LessonsAgenda from './LessonsAgenda.vue'
import LessonsToolbar, { type View } from './LessonsToolbar.vue'
import MonthCalendar from './MonthCalendar.vue'
import { useLessons } from './useLessons'
import WeekCalendar from './WeekCalendar.vue'

const props = defineProps<{
  /** Whose lessons to show first. Leave it out for everyone's. */
  initialStudentId?: string
  /** The lesson to open first, if there is one. */
  initialLesson?: Lesson
}>()

const {
  range,
  date,
  period,
  selectedId,
  selected,
  data,
  isLoaded,
  failed,
  saving,
  actionError,
  load,
  change,
  nameOf,
  instrumentOf,
} = useLessons(props.initialLesson)

const view = ref<View>('calendar')
const studentId = ref(props.initialStudentId ?? 'all')
const showCancelled = ref(true)

const query = { getInitialValueInEffect: false }
const isPhone = useMediaQuery('(max-width: 767px)', false, query)
/** There's no room next to an open lesson, so it takes over the page. */
const isNarrow = useMediaQuery('(max-width: 1099px)', false, query)

const now = computed(() => data.value?.now ?? studioNow())
const students = computed(() => data.value?.students ?? [])

/** Includes the days around a month. */
const visible = computed(() =>
  (data.value?.lessons ?? []).filter(
    (lesson) =>
      (studentId.value === 'all' || lesson.student_id === studentId.value) &&
      (showCancelled.value || isPhone.value || !isCancelled(lesson)),
  ),
)

const isInPeriod = (lesson: Lesson) =>
  startOf(lesson) >= period.value.from && startOf(lesson) < period.value.to

const subtitle = computed(() => {
  if (!isLoaded.value) return failed.value ? '' : 'Loading…'
  const lessons = (data.value?.lessons ?? []).filter(
    (lesson) =>
      isInPeriod(lesson) &&
      (studentId.value === 'all' || lesson.student_id === studentId.value),
  )
  const { total, cancelled } = countLessons(lessons, now.value)
  const { range, from } = period.value
  const when =
    range === 'month'
      ? ` in ${formatMonth(from)}`
      : isSameDay(from, startOfWeek(now.value))
        ? ' this week'
        : ''
  return `${plural(total, 'lesson')}${when}${cancelled ? `, ${cancelled} cancelled` : ''}`
})

const missing = computed(() => {
  const { range, from } = period.value
  if (range !== 'month' || studentId.value !== 'all') return undefined
  return data.value?.missingMonths.find(
    ({ year, month }) => year === from.getFullYear() && month === from.getMonth() + 1,
  )
})

const toggle = (lesson: Lesson) =>
  (selectedId.value = lesson.id === selectedId.value ? undefined : lesson.id)

/** When a new lesson starts, or undefined if the form is closed. */
const adding = ref<Date>()

function addAtNextHour() {
  const start = studioNow()
  start.setHours(start.getHours() + 1, 0, 0, 0)
  adding.value = start
}

/** Shows a lesson that was just added or changed. */
function show(saved: SavedLesson) {
  adding.value = undefined
  selectedId.value = saved.lessonId
  if (studentId.value !== saved.studentId) studentId.value = 'all'
  // This also reloads the lessons
  date.value = saved.startsAt
}

function onDeleted() {
  selectedId.value = undefined
  void load()
}

function openWeek(day: Date) {
  date.value = day
  range.value = 'week'
}
</script>

<template>
  <div class="page" :class="{ split: selected && !isNarrow }">
    <main v-if="!selected || !isNarrow" class="main">
      <div class="header">
        <PageHeader title="Lessons" :subtitle="subtitle" />
        <button
          type="button"
          class="button button-primary"
          :disabled="!data"
          @click="addAtNextHour"
        >
          <IconPlus :size="16" :stroke="1.75" />
          {{ isPhone ? 'Add' : 'Add lesson' }}
        </button>
      </div>

      <LessonsToolbar
        v-model:date="date"
        v-model:range="range"
        v-model:view="view"
        v-model:student-id="studentId"
        v-model:show-cancelled="showCancelled"
        :period="period"
        :now="now"
        :students="students"
        :agenda-only="isPhone"
      />

      <p v-if="actionError" class="notice" role="alert">{{ actionError }}</p>

      <div v-if="failed" class="load-error" role="alert">
        <p>Your lessons couldn't be loaded.</p>
        <button type="button" class="button" @click="load">Try again</button>
      </div>

      <template v-else>
        <div v-if="missing" class="notice missing">
          <IconCalendarPlus :size="16" :stroke="1.75" />
          <p>
            <strong>
              {{ formatMonth(period.from) }} is missing
              {{ plural(missing.lessons, 'lesson') }}
            </strong>
            from your weekly schedules.
          </p>
          <button
            type="button"
            class="button"
            :disabled="saving"
            @click="change(() => createLessonsForMonth(missing!.year, missing!.month))"
          >
            Create lessons
          </button>
        </div>

        <template v-if="isPhone || view === 'agenda'">
          <LessonsAgenda
            v-if="isLoaded"
            :lessons="visible.filter(isInPeriod)"
            :now="now"
            :selected-id="selectedId"
            :name-of="nameOf"
            :instrument-of="instrumentOf"
            @select="toggle"
          />
        </template>
        <WeekCalendar
          v-else-if="period.range === 'week'"
          :monday="period.from"
          :lessons="visible"
          :now="now"
          :selected-id="selectedId"
          :name-of="nameOf"
          @select="toggle"
          @add="adding = $event"
        />
        <MonthCalendar
          v-else
          :month="period.from"
          :lessons="visible"
          :now="now"
          :selected-id="selectedId"
          :name-of="nameOf"
          @select="toggle"
          @open-week="openWeek"
        />
      </template>
    </main>

    <div v-if="selected" class="side">
      <p v-if="actionError && isNarrow" class="notice" role="alert">{{ actionError }}</p>
      <LessonPanel
        :lesson="selected"
        :student-name="nameOf(selected.student_id)"
        :instrument="instrumentOf(selected.student_id)"
        :students="students"
        :now="now"
        :saving="saving"
        :change="change"
        :reload="load"
        @close="selectedId = undefined"
        @saved="show"
        @deleted="onDeleted"
      />
    </div>

    <LessonForm
      v-if="adding"
      :students="students"
      :now="now"
      :starts-at="adding"
      :student-id="studentId === 'all' ? undefined : studentId"
      @close="adding = undefined"
      @saved="show"
    />
  </div>
</template>

<style scoped>
.page {
  min-width: 0;
}

.main {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 12px;
  min-width: 0;
  padding: 20px;
}

.header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.notice {
  padding: 8px 14px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  color: var(--text-strong);
}

.side .notice {
  margin: 16px 16px 0;
}

.missing {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  border-color: var(--border);
  background: var(--bg-sidebar);
  color: var(--text);
}

.missing p {
  flex: 1 1 200px;
}

.missing strong {
  color: var(--text-strong);
  font-weight: 500;
}

.load-error {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 48px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

.split {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
}

.split .side {
  position: sticky;
  top: 0;
  height: 100dvh;
  overflow-y: auto;
  border-left: 1px solid var(--border);
}

@media (max-width: 767px) {
  .main {
    padding: 18px 12px 24px;
  }
}
</style>
