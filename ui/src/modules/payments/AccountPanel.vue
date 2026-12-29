<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue'
import { IconAlertCircle, IconPencil } from '@tabler/icons-vue'
import { formatDate, parseApiDate, withYear } from '../../lib/dates'
import { formatCents, plural } from '../../lib/format'
import { parseApiTime } from '../../lib/timeZone'
import { fullName } from '../students/api'
import ContactLinks from '../students/ContactLinks.vue'
import { contactFor } from '../students/search'
import {
  countUnpaid,
  describePending,
  describeRate,
  lessonsAhead,
  type Account,
} from './accounts'
import { listStudentPayments, type Charge, type Payment } from './api'
import { describeMethod, getBilling, type Billing } from './billing'
import DetailPanel from './DetailPanel.vue'
import { describeCharge, describePayment, statusName } from './entries'

const props = defineProps<{ account: Account; now: Date }>()
defineEmits<{
  close: []
  recordPayment: []
  addCharge: []
  editBilling: [billing?: Billing]
  openPayment: [payment: Payment]
  openCharge: [charge: Charge]
  openStudent: []
}>()

const LATEST = 3

/** What the page didn't load, because it's only for this student. */
const details = shallowRef<{ studentId: string; payments: Payment[]; billing?: Billing }>()

async function loadDetails() {
  const { studentId } = props.account
  try {
    const [payments, billing] = await Promise.all([
      listStudentPayments(studentId),
      getBilling(studentId),
    ])
    // Another account may be open by now
    if (studentId === props.account.studentId) {
      details.value = { studentId, payments, billing }
    }
  } catch (error) {
    // The panel still works without them, and the next refresh tries again
    console.error(error)
  }
}
// now changes with every reload of the page
watch([() => props.account.studentId, () => props.now], loadDetails, { immediate: true })

const loaded = computed(() =>
  details.value?.studentId === props.account.studentId ? details.value : undefined,
)

const latest = computed(() =>
  (loaded.value?.payments ?? [])
    .filter((payment) => !payment.voided_at)
    .slice(0, LATEST)
    .map((payment) => ({
      payment,
      date: dateOf(parseApiTime(payment.received_at)),
      text: describePayment(payment),
      status: statusName(payment.status, payment.method),
      isCounted: payment.status === 'cleared',
      isLost: payment.status === 'bounced' || payment.status === 'refunded',
    })),
)

const total = computed(() => {
  const cents = props.account.balance.balance_cents
  const label = cents > 0 ? 'Owes you' : cents < 0 ? 'Paid ahead' : 'Balance'
  return { label, cents: Math.abs(cents) }
})
const ahead = computed(() => lessonsAhead(props.account))

/** The same as in the list of students. */
const contact = computed(() => {
  const { student } = props.account
  return student && contactFor(student, '')
})
const isReachable = computed(
  () => !!(contact.value?.contact.phone_number || contact.value?.contact.email),
)

function dateOf(date: Date) {
  return withYear(formatDate(date), date, props.now)
}
</script>

<template>
  <DetailPanel
    :account="account"
    name="Account"
    :label="total.label"
    :cents="total.cents"
    @close="$emit('close')"
  >
    <template #below-amount>
      <p v-if="account.balance.pending_cents">{{ describePending(account.balance) }}</p>
      <p v-if="ahead">
        Covers the next {{ ahead === 1 ? 'lesson' : plural(ahead, 'lesson') }}.
      </p>
    </template>

    <div v-if="account.student" class="actions">
      <button type="button" class="button button-primary" @click="$emit('recordPayment')">
        Record payment
      </button>
      <button type="button" class="button" @click="$emit('addCharge')">Add charge</button>
    </div>

    <section>
      <div class="heading">
        <h3>Unpaid</h3>
        <span v-if="account.balance.unpaid.length" class="small">
          {{ countUnpaid(account.balance) }}
        </span>
      </div>
      <template v-if="account.balance.unpaid.length">
        <ul class="entries">
          <li v-for="charge in account.balance.unpaid" :key="charge.id">
            <button type="button" @click="$emit('openCharge', charge)">
              <span class="small">{{ dateOf(parseApiDate(charge.charge_date)) }}</span>
              <span class="text">{{ describeCharge(charge) }}</span>
              <span class="cents">
                {{ formatCents(charge.unpaid_cents) }}
                <span v-if="charge.unpaid_cents < charge.amount_cents" class="small">
                  of {{ formatCents(charge.amount_cents) }}
                </span>
              </span>
            </button>
          </li>
        </ul>
        <p class="small">Payments cover the oldest charges first.</p>
      </template>
      <p v-else>Nothing unpaid.</p>
    </section>

    <section v-if="latest.length">
      <h3>Latest payments</h3>
      <ul class="entries">
        <li v-for="entry in latest" :key="entry.payment.id">
          <button type="button" @click="$emit('openPayment', entry.payment)">
            <span class="small">{{ entry.date }}</span>
            <span class="text">
              {{ entry.text }}
              <span v-if="!entry.isCounted" class="small status">{{ entry.status }}</span>
            </span>
            <span class="cents" :class="{ muted: !entry.isCounted, struck: entry.isLost }">
              {{ formatCents(entry.payment.amount_cents) }}
            </span>
          </button>
        </li>
      </ul>
    </section>

    <section v-if="contact" class="contact">
      <div class="heading">
        <h3>Contact</h3>
        <span v-if="contact.parent" class="parent">
          Parent: <strong>{{ fullName(contact.parent) }}</strong>
        </span>
      </div>
      <ContactLinks v-if="isReachable" :contact="contact.contact" />
      <p v-else class="flag">
        <IconAlertCircle :size="15" :stroke="1.75" />
        No contact details
      </p>
    </section>

    <section v-if="account.student">
      <div class="heading">
        <h3>Billing</h3>
        <button
          type="button"
          class="button"
          :disabled="!loaded"
          :aria-label="account.rateCents === undefined ? undefined : 'Edit billing'"
          @click="$emit('editBilling', loaded?.billing)"
        >
          <template v-if="account.rateCents === undefined">Set up billing</template>
          <template v-else>
            <IconPencil :size="14" :stroke="1.75" />
            Edit
          </template>
        </button>
      </div>
      <p v-if="account.rateCents === undefined" class="flag">
        <IconAlertCircle :size="15" :stroke="1.75" />
        No rate set, so lessons can't be charged
      </p>
      <dl v-else>
        <div>
          <dt>Rate</dt>
          <dd>{{ describeRate(account) }}</dd>
        </div>
        <div>
          <dt>Usually pays by</dt>
          <dd>
            {{ account.usualMethod ? describeMethod(account.usualMethod) : 'Not set' }}
          </dd>
        </div>
      </dl>
    </section>

    <div v-if="account.student" class="more">
      <button type="button" class="link" @click="$emit('openStudent')">Open student</button>
    </div>
  </DetailPanel>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 8px;
}

section {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 8px;
}

.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.small,
.muted,
dt {
  color: var(--text-muted);
}

.small {
  font-size: 12px;
  font-weight: 400;
}

.entries {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-sidebar);
}

.entries li + li {
  border-top: 1px solid var(--border);
}

.entries button {
  display: grid;
  grid-template-columns: 48px minmax(0, 1fr) auto;
  align-items: baseline;
  gap: 12px;
  width: 100%;
  min-height: 34px;
  padding: 7px 12px;
  text-align: left;
  font-variant-numeric: tabular-nums;
}

.entries button:focus-visible {
  outline-offset: -2px;
}

.text {
  overflow-wrap: anywhere;
}

.status {
  display: block;
}

.cents {
  font-weight: 500;
  text-align: right;
}

.cents:not(.muted) {
  color: var(--text-strong);
}

.struck {
  text-decoration: line-through;
}

.contact {
  gap: 6px;
}

.parent {
  padding: 1px 6px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  color: var(--text-muted);
  font-size: 11px;
}

.parent strong {
  color: var(--text);
  font-weight: 400;
}

dl {
  display: grid;
  gap: 6px;
}

dl > div {
  display: flex;
  justify-content: space-between;
  gap: 16px;
}

dt {
  flex: none;
}

dd {
  min-width: 0;
  color: var(--text-strong);
  text-align: right;
  overflow-wrap: anywhere;
}

.more {
  padding-top: 14px;
  border-top: 1px solid var(--border);
}

@media (hover: hover) {
  .entries button:hover {
    background: var(--bg-raised);
  }
}

@media (max-width: 767px) {
  .actions .button {
    flex: 1;
    justify-content: center;
  }

  .entries button {
    min-height: 44px;
    padding-block: 11px;
  }

  .contact {
    gap: 0;
  }

  .more .link {
    min-height: 44px;
  }
}
</style>
