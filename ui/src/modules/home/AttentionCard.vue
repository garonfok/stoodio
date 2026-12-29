<script setup lang="ts">
import { computed, ref, type Component } from 'vue'
import {
  IconCalendarPlus,
  IconChecks,
  IconLink,
  IconMapPin,
  IconReceiptOff,
} from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'
import { formatDate, formatMonth, formatShortDay, formatTime } from '../../lib/dates'
import { formatCents, plural } from '../../lib/format'
import { parseApiTime } from '../../lib/timeZone'
import { toAccount } from '../payments/accounts'
import type { Payment } from '../payments/api'
import { METHODS } from '../payments/billing'
import BillingDialog from '../payments/BillingDialog.vue'
import { describePayment, isRequest, statusName } from '../payments/entries'
import SettlePaymentDialog from '../payments/SettlePaymentDialog.vue'
import { createLessonsForMonth, type Lesson } from '../schedules/api'
import LessonLocationDialog from '../schedules/LessonLocationDialog.vue'
import { startOf } from '../schedules/lessons'
import type { HomeData } from './useHome'

const props = defineProps<{
  data: HomeData
  saving: boolean
  nameOf: (studentId: string) => string
  change: (action: () => Promise<unknown>) => Promise<void>
}>()
const emit = defineEmits<{ saved: [] }>()

type Dialog =
  | { kind: 'profile'; studentId: string }
  | { kind: 'location'; lesson: Lesson }
  | { kind: 'payment'; payment: Payment; outcome: 'cleared' | 'bounced' }

const dialog = ref<Dialog>()

function onSaved() {
  dialog.value = undefined
  emit('saved')
}

const accountOf = (studentId: string) =>
  toAccount(studentId, {
    student: props.data.students.find((student) => student.id === studentId),
    balance: props.data.balances.find((balance) => balance.student_id === studentId),
  })

interface Item {
  key: string
  icon: Component
  title: string
  detail: string
  actions: { label: string; run: () => void; outline?: boolean }[]
}

const profileItems = computed(() =>
  props.data.missingProfiles.map((studentId): Item => ({
    key: `profile-${studentId}`,
    icon: IconReceiptOff,
    title: `${props.nameOf(studentId)} has no billing profile`,
    detail: "Their lessons can't be charged until there is one.",
    actions: [
      { label: 'Add profile', run: () => (dialog.value = { kind: 'profile', studentId }) },
    ],
  })),
)

const monthItems = computed(() =>
  props.data.missingMonths.map(({ year, month, lessons }): Item => {
    const name = formatMonth(new Date(year, month - 1))
    return {
      key: `month-${year}-${month}`,
      icon: IconCalendarPlus,
      title: `${name} is missing ${plural(lessons, 'lesson')}`,
      detail: 'Create them from your weekly schedules.',
      actions: [
        {
          label: 'Create lessons',
          run: () => props.change(() => createLessonsForMonth(year, month)),
        },
      ],
    }
  }),
)

const locationItems = computed(() =>
  props.data.missingLocations.map((lesson): Item => {
    const online = lesson.lesson_format === 'online'
    const date = startOf(lesson)
    const missing = online ? 'link' : 'address'
    return {
      key: `location-${lesson.id}`,
      icon: online ? IconLink : IconMapPin,
      title: `${props.nameOf(lesson.student_id)}'s lesson has no ${missing}`,
      detail: `${formatShortDay(date)} at ${formatTime(date)}`,
      actions: [
        {
          label: `Add ${missing}`,
          run: () => (dialog.value = { kind: 'location', lesson }),
        },
      ],
    }
  }),
)

const paymentItems = computed(() =>
  props.data.pendingPayments.map((payment): Item => {
    const settle = (outcome: 'cleared' | 'bounced') => () =>
      (dialog.value = { kind: 'payment', payment, outcome })
    const { method } = payment
    const name = props.nameOf(payment.student_id)
    const amount = formatCents(payment.amount_cents)
    const verb = isRequest(payment) ? 'sent' : 'received'
    const date = formatDate(parseApiTime(payment.received_at))
    return {
      key: `payment-${payment.id}`,
      icon: IconChecks,
      title: isRequest(payment)
        ? `Did ${name} pay your ${amount} ${METHODS[method]} request?`
        : `Did ${name}'s ${amount} check clear?`,
      detail: `${describePayment(payment)}, ${verb} ${date}`,
      actions: [
        { label: statusName('cleared', method), run: settle('cleared') },
        { label: statusName('bounced', method), run: settle('bounced'), outline: true },
      ],
    }
  }),
)

const items = computed(() => [
  ...profileItems.value,
  ...monthItems.value,
  ...locationItems.value,
  ...paymentItems.value,
])
</script>

<template>
  <PanelCard
    v-if="items.length"
    title="Needs attention"
    :note="plural(items.length, 'thing')"
  >
    <ul>
      <li v-for="item in items" :key="item.key">
        <span class="icon">
          <component :is="item.icon" :size="16" :stroke="1.75" />
        </span>
        <div class="text">
          <h3>{{ item.title }}</h3>
          <p>{{ item.detail }}</p>
        </div>
        <div class="actions">
          <button
            v-for="action in item.actions"
            :key="action.label"
            type="button"
            class="button"
            :class="{ 'button-outline': action.outline }"
            :disabled="saving"
            @click="action.run"
          >
            {{ action.label }}
          </button>
        </div>
      </li>
    </ul>
  </PanelCard>

  <BillingDialog
    v-if="dialog?.kind === 'profile'"
    :student-id="dialog.studentId"
    :student-name="nameOf(dialog.studentId)"
    @close="dialog = undefined"
    @saved="onSaved"
  />
  <LessonLocationDialog
    v-else-if="dialog?.kind === 'location'"
    :lesson="dialog.lesson"
    :student-name="nameOf(dialog.lesson.student_id)"
    @close="dialog = undefined"
    @saved="onSaved"
  />
  <SettlePaymentDialog
    v-else-if="dialog?.kind === 'payment'"
    :payment="dialog.payment"
    :outcome="dialog.outcome"
    :account="accountOf(dialog.payment.student_id)"
    @close="dialog = undefined"
    @saved="onSaved"
  />
</template>

<style scoped>
li {
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
}

li + li {
  border-top: 1px solid var(--border);
}

.icon {
  display: grid;
  place-items: center;
  align-self: start;
  height: 28px;
  border-radius: var(--radius-sm);
  background: var(--bg-control);
}

h3 {
  font-weight: 500;
  text-wrap: pretty;
}

.text p {
  color: var(--text-muted);
  font-size: 12px;
}

.actions {
  display: flex;
  gap: 8px;
}

@media (max-width: 767px) {
  li {
    grid-template-columns: 28px minmax(0, 1fr);
  }

  .actions {
    grid-column: 1 / -1;
  }

  .actions .button {
    flex: 1;
    justify-content: center;
  }
}
</style>
