<script setup lang="ts">
import { IconMail, IconPhone } from '@tabler/icons-vue'
import { formatPhone } from '../../lib/phone'
import type { Contact } from './api'

defineProps<{ contact: Contact }>()
</script>

<template>
  <a v-if="contact.phone_number" :href="`tel:${contact.phone_number}`">
    <IconPhone :size="15" :stroke="1.75" />
    <span class="link">{{ formatPhone(contact.phone_number) }}</span>
  </a>
  <a v-if="contact.email" :href="`mailto:${contact.email}`">
    <IconMail :size="15" :stroke="1.75" />
    <span class="link">{{ contact.email }}</span>
  </a>
</template>

<style scoped>
a {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  text-decoration: none;
}

svg {
  flex: none;
  color: var(--text-muted);
}

.link {
  min-width: 0;
  text-decoration-line: underline;
}

@media (max-width: 767px) {
  a {
    min-height: 44px;
  }
}
</style>
