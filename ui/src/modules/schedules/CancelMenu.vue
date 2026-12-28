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
  /** Whether to offer cancelling the student's later lessons as well. */
  hasFuture?: boolean
  /** Lines the menu up with the left of the button instead of the right. */
  alignLeft?: boolean
}>()
defineEmits<{ cancel: [reason: CancelReason]; cancelFuture: [] }>()

const reasons = computed(() =>
  (Object.keys(CANCEL_REASONS) as CancelReason[]).filter(
    (reason) => props.started || reason !== 'no_show',
  ),
)
</script>

<template>
  <Menu :position="alignLeft ? 'bottom-start' : 'bottom-end'" :offset="4">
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
      <template v-if="hasFuture">
        <Menu.Divider />
        <Menu.Item @click="$emit('cancelFuture')">Cancel future lessons…</Menu.Item>
      </template>
    </Menu.Dropdown>
  </Menu>
</template>
