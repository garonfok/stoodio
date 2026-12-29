<script setup lang="ts">
import { ref } from 'vue'
import { Modal } from '@mantine-vue/core'

const props = defineProps<{
  title: string
  submitLabel: string
  closeLabel?: string
  /** Room for two columns. */
  wide?: boolean
  /** For something that can't be undone. */
  danger?: boolean
  /** Explains the * on required fields. */
  requiredNote?: boolean
  /**
   * If it fails, the dialog stays open and shows why. It also stays open if this
   * returns false, for when a field shows what's wrong.
   */
  submit: () => Promise<void | false>
}>()
const emit = defineEmits<{ close: []; saved: [] }>()

const saving = ref(false)
const error = ref('')

async function onSubmit() {
  saving.value = true
  error.value = ''
  try {
    if ((await props.submit()) !== false) emit('saved')
  } catch (cause) {
    error.value = `Couldn't save: ${(cause as Error).message}`
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Modal
    opened
    :title="title"
    :with-close-button="false"
    :class-names="wide ? { content: 'modal modal-wide' } : undefined"
    @close="$emit('close')"
  >
    <form @submit.prevent="onSubmit">
      <slot />
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <div class="buttons">
        <p v-if="requiredNote" class="note"><span>*</span> Required</p>
        <button type="button" class="button button-outline" @click="$emit('close')">
          {{ closeLabel ?? 'Close' }}
        </button>
        <button
          type="submit"
          class="button"
          :class="danger ? 'button-danger' : 'button-primary'"
          :disabled="saving"
        >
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

.note {
  margin-right: auto;
  color: var(--text-muted);
  font-size: 12px;
}

.note span {
  color: var(--required);
}

.buttons {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
}
</style>
