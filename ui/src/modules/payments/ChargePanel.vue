<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconCalendar, IconPencil, IconReceipt } from '@tabler/icons-vue'
import { formatShortDay, formatTime, parseApiDate, withYear } from '../../lib/dates'
import type { Lesson } from '../schedules/api'
import { startOf } from '../schedules/lessons'
import type { Account } from './accounts'
import type { Charge } from './api'
import ChangeChargeDialog from './ChangeChargeDialog.vue'
import DeleteChargeDialog from './DeleteChargeDialog.vue'
import { describeCharge } from './entries'
import EntryPanel from './EntryPanel.vue'

const props = defineProps<{
  charge: Charge
  /** The lesson it's for, if there is one. */
  lesson?: Lesson
  account: Account
  now: Date
}>()
const emit = defineEmits<{
  close: []
  openAccount: []
  openLesson: [lesson: Lesson]
  saved: [charge: Charge]
  deleted: []
}>()

const when = computed(() => {
  const date = parseApiDate(props.charge.charge_date)
  const day = withYear(formatShortDay(date), date, props.now)
  return props.lesson ? `${day} at ${formatTime(startOf(props.lesson))}` : day
})

const dialog = ref<'change' | 'delete'>()

function onSaved(charge: Charge) {
  dialog.value = undefined
  emit('saved', charge)
}
</script>

<template>
  <EntryPanel
    :account="account"
    kind="Charge"
    :cents="charge.amount_cents"
    @close="$emit('close')"
    @delete="dialog = 'delete'"
    @open-account="$emit('openAccount')"
  >
    <template #actions>
      <button type="button" class="button" @click="dialog = 'change'">
        <IconPencil :size="14" :stroke="1.75" />
        Change amount
      </button>
    </template>

    <li>
      <IconReceipt :size="16" :stroke="1.75" />
      <strong>{{ describeCharge(charge) }}</strong>
    </li>
    <li>
      <IconCalendar :size="16" :stroke="1.75" />
      <div>
        <p>{{ when }}</p>
        <button
          v-if="lesson"
          type="button"
          class="link"
          @click="$emit('openLesson', lesson)"
        >
          Open in Lessons
        </button>
      </div>
    </li>
  </EntryPanel>

  <ChangeChargeDialog
    v-if="dialog === 'change'"
    :charge="charge"
    :account="account"
    @close="dialog = undefined"
    @saved="onSaved"
  />
  <DeleteChargeDialog
    v-else-if="dialog === 'delete'"
    :charge="charge"
    :account="account"
    @close="dialog = undefined"
    @saved="$emit('deleted')"
  />
</template>

<style scoped>
@media (max-width: 767px) {
  .link {
    min-height: 44px;
  }
}
</style>
