<script setup lang="ts">
import { computed } from 'vue'
import PanelCard from '../../components/PanelCard.vue'
import type { CancelReason, Lesson } from '../schedules/api'
import { hasStarted, isCancelled, isDone } from '../schedules/lessons'
import LessonRow from './LessonRow.vue'

const props = defineProps<{
  title: string
  note: string
  lessons: Lesson[]
  now: Date
  saving: boolean
  nameOf: (studentId: string) => string
  instrumentOf: (studentId: string) => string | undefined
}>()
defineEmits<{
  cancel: [id: number, reason: CancelReason]
  undo: [id: number]
}>()

/** The lesson going on now, or else the next one. */
const current = computed(() =>
  props.lessons.find((l) => !isCancelled(l) && !isDone(l, props.now)),
)
</script>

<template>
  <PanelCard :title="title" :note="note">
    <ul v-if="lessons.length">
      <LessonRow
        v-for="lesson in lessons"
        :key="lesson.id"
        :lesson="lesson"
        :student-name="nameOf(lesson.student_id)"
        :instrument="instrumentOf(lesson.student_id)"
        :is-current="lesson === current"
        :started="hasStarted(lesson, now)"
        :done="isDone(lesson, now)"
        :saving="saving"
        @cancel="$emit('cancel', lesson.id, $event)"
        @undo="$emit('undo', lesson.id)"
      />
    </ul>
    <p v-else class="empty">No lessons in the next four weeks.</p>
  </PanelCard>
</template>

<style scoped>
.empty {
  padding: 14px;
}
</style>
