<script lang="ts">
import { reactive } from 'vue'

// Notes that aren't saved yet, by draftKey. They're kept here so that opening
// another lesson, student or page doesn't lose them
const drafts = reactive(new Map<string, string>())
</script>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { IconCheck } from '@tabler/icons-vue'

const props = defineProps<{
  /** Says whose notes these are, like lesson-12. */
  draftKey: string
  saved: string | null
  placeholder: string
  /** Saves the notes and loads them again. Null clears them. */
  save: (notes: string | null) => Promise<void>
}>()

const status = ref<'idle' | 'saving' | 'saved' | 'failed'>('idle')
watch(
  () => props.draftKey,
  () => (status.value = 'idle'),
)

const text = computed({
  get: () => drafts.get(props.draftKey) ?? props.saved ?? '',
  set: (value) => {
    if (value === (props.saved ?? '')) drafts.delete(props.draftKey)
    else drafts.set(props.draftKey, value)
    status.value = 'idle'
  },
})
const isChanged = computed(() => text.value !== (props.saved ?? ''))

const message = computed(() => {
  if (status.value === 'saving') return 'Saving…'
  if (status.value === 'failed') return "Couldn't save. Try again."
  if (isChanged.value) return 'Unsaved changes'
  return status.value === 'saved' ? 'Saved' : ''
})

async function onSubmit() {
  const key = props.draftKey
  status.value = 'saving'
  let result: 'saved' | 'failed' = 'saved'
  try {
    await props.save(text.value.trim() || null)
    drafts.delete(key)
  } catch (error) {
    console.error(error)
    result = 'failed'
  }
  // Another lesson or student may be open by now
  if (key === props.draftKey) status.value = result
}
</script>

<template>
  <form @submit.prevent="onSubmit">
    <label>
      <span class="title">Notes</span>
      <textarea
        v-model="text"
        rows="4"
        :placeholder="placeholder"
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
