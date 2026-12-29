<script setup lang="ts">
import { computed, ref } from 'vue'
import PanelCard from '../../components/PanelCard.vue'
import ShowAllButton from '../../components/ShowAllButton.vue'
import type { CancelReason, Lesson } from './api'
import { endOf, isCancelled } from './lessons'
import StudentLessonRow from './StudentLessonRow.vue'

const props = defineProps<{
  /** All of the student's lessons, newest first. */
  lessons: Lesson[]
  now: Date
}>()

const SHORT_LIST = 6

const showAll = ref(false)
const past = computed(() => props.lessons.filter((lesson) => endOf(lesson) <= props.now))
const visible = computed(() =>
  showAll.value ? past.value : past.value.slice(0, SHORT_LIST),
)

const counts = computed(() => {
  const taught = past.value.filter((lesson) => !isCancelled(lesson)).length
  const countOf = (reason: CancelReason) =>
    past.value.filter(({ status }) => status === reason).length
  const noShows = countOf('no_show')
  return [
    { label: taught === 1 ? 'Lesson' : 'Lessons', count: taught },
    { label: noShows === 1 ? 'No-show' : 'No-shows', count: noShows },
    { label: 'Cancelled by student', count: countOf('cancelled_by_student') },
    { label: 'Cancelled by teacher', count: countOf('cancelled_by_teacher') },
  ]
})
</script>

<template>
  <PanelCard title="Past lessons">
    <template v-if="past.length" #header>
      <dl>
        <div v-for="{ label, count } in counts" :key="label">
          <dt>{{ label }}</dt>
          <dd :class="{ none: !count }">{{ count }}</dd>
        </div>
      </dl>
    </template>

    <ul v-if="visible.length">
      <StudentLessonRow
        v-for="lesson in visible"
        :key="lesson.id"
        :lesson="lesson"
        :now="now"
      >
        <p v-if="lesson.notes" class="notes">{{ lesson.notes }}</p>
        <p v-else class="muted">No notes</p>
      </StudentLessonRow>
    </ul>
    <p v-else class="empty">No lessons yet.</p>

    <ShowAllButton
      v-if="past.length > SHORT_LIST"
      v-model="showAll"
      :count="past.length"
    />
  </PanelCard>
</template>

<style scoped>
dl {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 36px;
  margin-top: 10px;
}

dl > div {
  display: flex;
  flex-direction: column-reverse;
}

dt {
  color: var(--text-muted);
  font-size: 12px;
}

dd {
  color: var(--text-strong);
  font-size: 18px;
  font-weight: 600;
  line-height: 1.3;
  font-variant-numeric: tabular-nums;
}

.none,
.muted {
  color: var(--text-muted);
}

.notes {
  white-space: pre-line;
}

.empty {
  padding: 14px;
}

@media (max-width: 767px) {
  dl {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
}
</style>
