<script lang="ts">
import { reactive } from 'vue'

// Notes that aren't saved yet, by lesson id. They're kept here so that opening
// another lesson or page doesn't lose them
const drafts = reactive(new Map<number, string>())
</script>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { IconCheck } from '@tabler/icons-vue'
import { updateLesson, type Lesson } from './api'

const props = defineProps<{
  lesson: Lesson
  /** Fetches the lesson again. */
  reload: () => Promise<void>
}>()

const status = ref<'idle' | 'saving' | 'saved' | 'failed'>('idle')
watch(
  () => props.lesson.id,
  () => (status.value = 'idle'),
)

const saved = computed(() => props.lesson.notes ?? '')

const text = computed({
  get: () => drafts.get(props.lesson.id) ?? saved.value,
  set: (value) => {
    if (value === saved.value) drafts.delete(props.lesson.id)
    else drafts.set(props.lesson.id, value)
    status.value = 'idle'
  },
})
const isChanged = computed(() => text.value !== saved.value)

const message = computed(() => {
  if (status.value === 'saving') return 'Saving…'
  if (status.value === 'failed') return "Couldn't save. Try again."
  if (isChanged.value) return 'Unsaved changes'
  return status.value === 'saved' ? 'Saved' : ''
})

async function save() {
  const { id } = props.lesson
  const notes = text.value.trim()
  status.value = 'saving'
  let result: 'saved' | 'failed' = 'saved'
  try {
    await updateLesson(id, { notes: notes || null })
    await props.reload()
    drafts.delete(id)
  } catch (error) {
    console.error(error)
    result = 'failed'
  }
  // Another lesson may be open by now
  if (id === props.lesson.id) status.value = result
}
</script>

<template>
  <form @submit.prevent="save">
    <label>
      <span class="title">Notes</span>
      <textarea
        v-model="text"
        rows="4"
        placeholder="What you worked on, and what to practice"
        :class="{ changed: isChanged }"
        :readonly="status === 'saving'"
      />
    </label>
    <div class="footer">
      <p role="status">
        <IconCheck v-if="message === 'Saved'" :size="14" :stroke="2" />
        {{ message }}
      </p>
      <button
        type="submit"
        class="button button-primary"
        :disabled="!isChanged || status === 'saving'"
      >
        Save notes
      </button>
    </div>
  </form>
</template>

<style scoped>
form,
label {
  display: grid;
  gap: 8px;
}

.title {
  color: var(--text-strong);
  font-weight: 600;
}

textarea {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--bg);
  color: var(--text-strong);
  font: inherit;
  line-height: 1.5;
  resize: vertical;
}

.changed {
  border-color: var(--text-muted);
}

.footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
}

p {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
}

p svg {
  color: var(--now-text);
}

.button:disabled {
  background: var(--bg-control);
  color: var(--text-muted);
  opacity: 1;
}

@media (max-width: 767px) {
  textarea {
    font-size: 16px;
  }
}
</style>
