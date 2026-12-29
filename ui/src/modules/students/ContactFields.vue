<script setup lang="ts" generic="T extends ContactInput">
import PhoneField from '../../components/PhoneField.vue'
import type { ContactInput } from './forms'

defineProps<{
  /** Whether they need a phone or an email. */
  mustBeReachable?: boolean
}>()
const contact = defineModel<T>({ required: true })
</script>

<template>
  <div class="row" :class="{ removable: $slots.end }">
    <label class="field">
      <span class="required">First name</span>
      <input v-model="contact.firstName" autocomplete="off" maxlength="100" required />
    </label>
    <label class="field">
      Last name
      <input v-model="contact.lastName" autocomplete="off" maxlength="100" />
    </label>
    <slot name="end" />
  </div>
  <slot />
  <div class="row">
    <PhoneField
      v-model="contact.phone"
      label="Phone"
      :problem="
        mustBeReachable && !contact.phone.trim() && !contact.email.trim()
          ? 'Add a phone number or an email.'
          : undefined
      "
    />
    <label class="field">
      Email
      <input v-model="contact.email" type="email" autocomplete="off" />
    </label>
  </div>
  <p v-if="mustBeReachable" class="hint">Add a phone number, an email, or both.</p>
</template>

<style scoped>
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.removable {
  grid-template-columns: 1fr 1fr auto;
  align-items: end;
}

.hint {
  margin-top: -6px;
  color: var(--text-muted);
  font-size: 12px;
}
</style>
