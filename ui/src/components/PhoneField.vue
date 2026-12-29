<script setup lang="ts">
import { ref, watchEffect } from 'vue'
import { parsePhone } from '../lib/phone'

const props = defineProps<{
  label: string
  required?: boolean
  /** What else is wrong, if anything. Stops the form from being submitted. */
  problem?: string
}>()
/** What was typed. See parsePhone. */
const text = defineModel<string>({ required: true })

const input = ref<HTMLInputElement>()
watchEffect(
  () => {
    const isInvalid = !!text.value.trim() && !parsePhone(text.value)
    input.value?.setCustomValidity(
      isInvalid ? 'Enter a phone number, like (213) 555-0101.' : (props.problem ?? ''),
    )
  },
  { flush: 'post' },
)
</script>

<template>
  <label class="field">
    <span :class="{ required }">{{ label }}</span>
    <input
      ref="input"
      v-model="text"
      type="tel"
      autocomplete="off"
      :required="required"
    />
  </label>
</template>
