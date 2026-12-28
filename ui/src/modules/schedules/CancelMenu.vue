<script setup lang="ts">
import { computed } from 'vue'
import { Menu } from '@mantine-vue/core'
import { IconChevronDown } from '@tabler/icons-vue'
import type { CancelReason } from './api'
import { CANCEL_REASONS } from './lessons'

const props = defineProps<{
  studentName: string
  /** A student can't be a no-show before the lesson starts. */
  started: boolean
  disabled: boolean
}>()
defineEmits<{ cancel: [reason: CancelReason] }>()

const reasons = computed(() =>
  (Object.keys(CANCEL_REASONS) as CancelReason[]).filter(
    (reason) => props.started || reason !== 'no_show',
  ),
)
</script>

<template>
  <Menu position="bottom-end" :offset="4">
    <Menu.Target>
      <button
        type="button"
        class="button button-outline"
        :disabled="disabled"
        :aria-label="`Cancel lesson with ${studentName}`"
      >
        Cancel
        <IconChevronDown :size="14" :stroke="1.75" />
      </button>
    </Menu.Target>
    <Menu.Dropdown>
      <Menu.Label>Why was it cancelled?</Menu.Label>
      <Menu.Item v-for="reason in reasons" :key="reason" @click="$emit('cancel', reason)">
        {{ CANCEL_REASONS[reason] }}
      </Menu.Item>
    </Menu.Dropdown>
  </Menu>
</template>
