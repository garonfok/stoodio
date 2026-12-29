<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconCheck } from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'

const props = defineProps<{
  title: string
  isChanged: boolean
  save: () => Promise<void>
}>()

const status = ref<'idle' | 'saving' | 'saved' | 'failed'>('idle')
const error = ref('')

const message = computed(() => {
  if (status.value === 'saving') return 'Saving…'
  if (status.value === 'failed') return `Couldn't save: ${error.value}`
  if (props.isChanged) return 'Unsaved changes'
  return status.value === 'saved' ? 'Saved' : ''
})

async function onSubmit() {
  status.value = 'saving'
  try {
    await props.save()
    status.value = 'saved'
  } catch (cause) {
    error.value = (cause as Error).message
    status.value = 'failed'
  }
}
</script>

<template>
  <form @submit.prevent="onSubmit">
    <PanelCard :title="title">
      <div class="body">
        <slot />
        <div class="footer">
          <p class="note"><span>*</span> Required</p>
          <p role="status">
            <IconCheck v-if="message === 'Saved'" :size="14" :stroke="2" />
            {{ message }}
          </p>
          <button
            type="submit"
            class="button button-primary"
            :aria-label="`Save ${title.toLowerCase()}`"
            :disabled="!isChanged || status === 'saving'"
          >
            Save
          </button>
        </div>
      </div>
    </PanelCard>
  </form>
</template>

<style scoped>
form,
.body {
  min-width: 0;
}

.body {
  display: grid;
  gap: 14px;
  padding: 14px;
}

.footer {
  display: flex;
  align-items: center;
  gap: 10px;
}

.footer p {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
}

.footer .note {
  display: block;
  flex: 1 0 auto;
  color: var(--text-muted);
}

.note span {
  color: var(--required);
}

svg {
  flex: none;
  color: var(--now-text);
}

.button:disabled {
  background: var(--bg-control);
  color: var(--text-muted);
  opacity: 1;
}
</style>
