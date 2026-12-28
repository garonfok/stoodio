<script setup lang="ts">
import { computed } from 'vue'
import PageHeader from '../../components/PageHeader.vue'
import { addDays, formatDate, formatDay, isSameDay, startOfWeek } from '../../lib/dates'
import { plural } from '../../lib/format'
import { cancelLesson, reopenLesson, type Lesson } from '../schedules/api'
import { countLessons, isCancelled } from '../schedules/lessons'
import AttentionCard from './AttentionCard.vue'
import LessonsCard from './LessonsCard.vue'
import MoneyCard from './MoneyCard.vue'
import { useHome } from './useHome'
import WeekCard from './WeekCard.vue'

const { data, failed, saving, actionError, load, change, nameOf, instrumentOf } =
  useHome()

const today = computed(() => data.value?.now ?? new Date())

const lessonsOn = (day: Date) =>
  data.value?.lessons.filter((l) => isSameDay(new Date(l.scheduled_date), day)) ?? []

const todaysLessons = computed(() => lessonsOn(today.value))

const subtitle = computed(() => {
  if (!data.value) return ''
  if (!todaysLessons.value.length) return 'No lessons today'
  const { total, cancelled } = countLessons(todaysLessons.value, today.value)
  return `${plural(total, 'lesson')} today${cancelled ? `, ${cancelled} cancelled` : ''}`
})

/** Today's lessons, or the next teaching day's if there are none today. */
const agenda = computed(() => {
  if (todaysLessons.value.length) {
    const { total, done } = countLessons(todaysLessons.value, today.value)
    return {
      title: 'Today',
      note: total ? `${done} of ${total} done` : 'All cancelled',
      lessons: todaysLessons.value,
    }
  }

  const tomorrow = addDays(today.value, 1)
  const next = data.value?.lessons.find(
    (l) => new Date(l.scheduled_date) >= tomorrow && !isCancelled(l),
  )
  if (!next) return { title: 'Next up', note: '', lessons: [] }

  const day = new Date(next.scheduled_date)
  const lessons = lessonsOn(day)
  return {
    title: `Next up: ${formatDay(day)}`,
    note: plural(countLessons(lessons, today.value).total, 'lesson'),
    lessons,
  }
})

const week = computed(() => {
  const start = startOfWeek(today.value)
  const end = addDays(start, 7)
  const inWeek = (l: Lesson) => new Date(l.scheduled_date) < end
  return {
    label: `${formatDate(start)} to ${formatDate(addDays(end, -1))}`,
    // The list starts on Monday, so there's nothing earlier to leave out
    counts: countLessons(data.value?.lessons.filter(inWeek) ?? [], today.value),
  }
})
</script>

<template>
  <div class="page">
    <main class="main">
      <PageHeader :title="formatDay(today)" :subtitle="subtitle" />

      <div v-if="failed" class="load-error" role="alert">
        <p>Your homepage couldn't be loaded.</p>
        <button type="button" class="button" @click="load">Try again</button>
      </div>
      <p v-else-if="!data" role="status">Loading…</p>

      <template v-else>
        <p v-if="actionError" class="action-error" role="alert">{{ actionError }}</p>
        <LessonsCard
          v-bind="agenda"
          :now="data.now"
          :saving="saving"
          :name-of="nameOf"
          :instrument-of="instrumentOf"
          @cancel="(id, reason) => change(() => cancelLesson(id, reason))"
          @undo="(id) => change(() => reopenLesson(id))"
        />
        <AttentionCard
          :data="data"
          :saving="saving"
          :name-of="nameOf"
          :change="change"
          @saved="load"
        />
      </template>
    </main>

    <aside v-if="data" class="side" aria-label="Money and this week">
      <MoneyCard
        :balances="data.balances"
        :now="data.now"
        :received-this-month="data.receivedThisMonth"
        :received-last-month="data.receivedLastMonth"
        :name-of="nameOf"
      />
      <WeekCard v-bind="week" />
    </aside>
  </div>
</template>

<style scoped>
.page {
  min-width: 0;
}

.main,
.side {
  display: grid;
  align-content: start;
  gap: 12px;
  min-width: 0;
  padding: 20px;
}

.main > :first-child {
  margin-bottom: 6px;
}

.side {
  --card-bg: var(--bg-raised);

  padding-top: 0;
}

.action-error {
  padding: 8px 14px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  color: var(--text-strong);
}

.load-error {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 48px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

@media (min-width: 1000px) {
  .page {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 340px;
  }

  .side {
    padding: 20px 16px;
    border-left: 1px solid var(--border);
  }
}
</style>
