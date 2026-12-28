<script setup lang="ts">
import { ref } from 'vue'
import { Modal } from '@mantine-vue/core'

const props = defineProps<{
  title: string
  submitLabel: string
  /** If it fails, the dialog stays open and shows why. */
  submit: () => Promise<void>
}>()
const emit = defineEmits<{ close: []; saved: [] }>()

const saving = ref(false)
const error = ref('')

async function onSubmit() {
  saving.value = true
  error.value = ''
  try {
    await props.submit()
    emit('saved')
  } catch (cause) {
    error.value = `Couldn't save: ${(cause as Error).message}`
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Modal opened :title="title" :with-close-button="false" @close="$emit('close')">
    <form @submit.prevent="onSubmit">
      <slot />
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <div class="buttons">
        <button type="button" class="button button-outline" @click="$emit('close')">
          Close
        </button>
        <button type="submit" class="button button-primary" :disabled="saving">
          {{ submitLabel }}
        </button>
      </div>
    </form>
  </Modal>
</template>

<style scoped>
form {
  display: grid;
  gap: 12px;
}

.error {
  color: var(--text-strong);
}

.buttons {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
}
</style>
