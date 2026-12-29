<script setup lang="ts">
import { computed, nextTick, ref, shallowRef } from 'vue'
import { useMediaQuery } from '@mantine-vue/hooks'
import { IconPlus } from '@tabler/icons-vue'
import PageHeader from '../../components/PageHeader.vue'
import { formatMonth, formatMonthYear, parseApiDate, startOfMonth } from '../../lib/dates'
import { formatCents, plural } from '../../lib/format'
import { parseApiTime, studioNow } from '../../lib/timeZone'
import type { Lesson } from '../schedules/api'
import AccountPanel from './AccountPanel.vue'
import type { Account } from './accounts'
import AddChargeDialog from './AddChargeDialog.vue'
import type { Charge, ChargeKind, Payment } from './api'
import { summarizeOwed } from './balances'
import BalancesTab from './BalancesTab.vue'
import type { Billing } from './billing'
import BillingDialog from './BillingDialog.vue'
import BillingsToolbar from './BillingsToolbar.vue'
import ChargePanel from './ChargePanel.vue'
import ChargesTab from './ChargesTab.vue'
import PaymentDialog from './PaymentDialog.vue'
import PaymentPanel from './PaymentPanel.vue'
import PaymentsTab from './PaymentsTab.vue'
import PendingCard from './PendingCard.vue'
import { useBillings, type Tab } from './useBillings'

defineEmits<{ openLesson: [lesson: Lesson]; openStudent: [studentId: string] }>()

const { tab, month, query, isSearching, data, isLoaded, failed, load, accountOf } =
  useBillings()
const kind = ref<ChargeKind | 'all'>('all')

const mediaOptions = { getInitialValueInEffect: false }
/** There's no room next to an open panel, so it takes over the page. */
const isNarrow = useMediaQuery('(max-width: 1279px)', false, mediaOptions)
/** Too narrow for the tables. */
const isList = useMediaQuery('(max-width: 899px)', false, mediaOptions)

const now = computed(() => data.value?.now ?? studioNow())

const subtitle = computed(() => {
  if (!data.value) return failed.value ? '' : 'Loading…'
  const { owing, totalCents } = summarizeOwed(
    data.value.accounts.map((account) => account.balance),
  )
  if (!owing.length) return 'Everyone is paid up'
  const verb = owing.length === 1 ? 'owes' : 'owe'
  return `${plural(owing.length, 'student')} ${verb} you ${formatCents(totalCents)}`
})

/** Everyone who's active, and anyone else whose account isn't settled. */
const accounts = computed(() =>
  (data.value?.accounts ?? []).filter(
    ({ student, balance }) => student?.is_active || balance.balance_cents,
  ),
)
/** The API doesn't take payments or charges for a deleted student. */
const existing = computed(() => accounts.value.filter(({ student }) => student))

const when = computed(() => {
  if (isSearching.value) return 'in any month'
  const isThisYear = month.value.getFullYear() === now.value.getFullYear()
  return `in ${isThisYear ? formatMonth(month.value) : formatMonthYear(month.value)}`
})

// ---------------------------------------------------------------------------
// The panel. It shows an account, a payment or a charge
// ---------------------------------------------------------------------------

type Opened =
  | { kind: 'account'; studentId: string }
  | { kind: 'payment'; payment: Payment }
  | { kind: 'charge'; charge: Charge }

const opened = shallowRef<Opened>()

/** The newest version of what's open. It may not be loaded yet. */
const openedAccount = computed(() =>
  opened.value?.kind === 'account' ? accountOf(opened.value.studentId) : undefined,
)
const openedPayment = computed(() => {
  if (opened.value?.kind !== 'payment') return undefined
  const { payment } = opened.value
  return data.value?.payments.find(({ id }) => id === payment.id) ?? payment
})
const openedCharge = computed(() => {
  if (opened.value?.kind !== 'charge') return undefined
  const { charge } = opened.value
  return data.value?.charges.find(({ id }) => id === charge.id) ?? charge
})

/** Where the list was scrolled to, for when the panel took over the page. */
let listScroll = 0

async function open(next: Opened) {
  if (!opened.value) listScroll = window.scrollY
  opened.value = next
  if (!isNarrow.value) return
  await nextTick()
  window.scrollTo(0, 0)
}

async function close() {
  opened.value = undefined
  if (!isNarrow.value) return
  await nextTick()
  window.scrollTo(0, listScroll)
}

function showMonthOf(date: Date) {
  const first = startOfMonth(date)
  if (first.getTime() !== month.value.getTime()) month.value = first
}

function showTab(next: Tab) {
  tab.value = next
  // Balances are for right now, so the other tabs start there after it
  if (next === 'balances') showMonthOf(studioNow())
  query.value = ''
  kind.value = 'all'
  opened.value = undefined
}

function showAccount(studentId: string) {
  showTab('balances')
  void open({ kind: 'account', studentId })
}

function showPayment(payment: Payment) {
  showTab('payments')
  showMonthOf(parseApiTime(payment.received_at))
  void open({ kind: 'payment', payment })
}

function showCharge(charge: Charge) {
  showTab('charges')
  showMonthOf(parseApiDate(charge.charge_date))
  void open({ kind: 'charge', charge })
}

// ---------------------------------------------------------------------------
// Changes
// ---------------------------------------------------------------------------

type Dialog =
  | { kind: 'payment' | 'charge'; accounts: Account[] }
  | { kind: 'billing'; account: Account; billing?: Billing }

const dialog = shallowRef<Dialog>()

/** Follows a payment that moved to another month. */
function onPaymentChanged(payment: Payment) {
  opened.value = { kind: 'payment', payment }
  if (!isSearching.value) showMonthOf(parseApiTime(payment.received_at))
  void load()
}

function onPendingSettled(payment: Payment) {
  if (openedPayment.value?.id === payment.id) onPaymentChanged(payment)
  else void load()
}

function onChargeChanged(charge: Charge) {
  opened.value = { kind: 'charge', charge }
  void load()
}

function onDeleted() {
  void close()
  void load()
}

function onPaymentRecorded(payment: Payment) {
  dialog.value = undefined
  if (tab.value === 'payments') showPayment(payment)
  void load()
}

function onChargeAdded(charge: Charge) {
  dialog.value = undefined
  if (tab.value === 'charges') showCharge(charge)
  void load()
}

function onBillingSaved() {
  dialog.value = undefined
  void load()
}
</script>

<template>
  <div class="page" :class="{ split: opened && !isNarrow }">
    <!-- Hidden instead of removed, so it's the same when the panel closes -->
    <main v-show="!opened || !isNarrow">
      <div class="header">
        <PageHeader title="Billings" :subtitle="subtitle" />
        <div class="buttons">
          <button
            type="button"
            class="button button-outline"
            :disabled="!existing.length"
            @click="dialog = { kind: 'charge', accounts: existing }"
          >
            Add charge
          </button>
          <button
            type="button"
            class="button button-primary"
            :disabled="!existing.length"
            @click="dialog = { kind: 'payment', accounts: existing }"
          >
            <IconPlus :size="16" :stroke="1.75" />
            Record payment
          </button>
        </div>
      </div>

      <BillingsToolbar
        v-model:month="month"
        v-model:query="query"
        v-model:kind="kind"
        :tab="tab"
        :today="now"
        :searching="isSearching"
        @show-tab="showTab"
      />

      <div v-if="failed" class="box" role="alert">
        <p>Your billings couldn't be loaded.</p>
        <button type="button" class="button" @click="load">Try again</button>
      </div>
      <template v-else-if="data">
        <p v-if="tab === 'balances' && !accounts.length" class="box">
          Balances show up here once you add a student.
        </p>
        <BalancesTab
          v-else-if="tab === 'balances'"
          :accounts="accounts"
          :now="data.now"
          :selected-id="openedAccount?.studentId"
          :narrow="isList"
          @open="open({ kind: 'account', studentId: $event })"
          @record-payment="dialog = { kind: 'payment', accounts: [$event] }"
          @set-up-billing="dialog = { kind: 'billing', account: $event }"
        />
        <template v-else>
          <PendingCard
            v-if="tab === 'payments' && !isSearching && data.pending.length"
            :payments="data.pending"
            :now="data.now"
            :account-of="accountOf"
            @saved="onPendingSettled"
          />
          <PaymentsTab
            v-if="tab === 'payments' && isLoaded"
            :payments="data.payments"
            :account-of="accountOf"
            :now="data.now"
            :query="query"
            :when="when"
            :selected-id="openedPayment?.id"
            :narrow="isList"
            @open="open({ kind: 'payment', payment: $event })"
          />
          <ChargesTab
            v-else-if="isLoaded"
            :charges="data.charges"
            :lessons="data.lessons"
            :account-of="accountOf"
            :now="data.now"
            :query="query"
            :kind="kind"
            :when="when"
            :selected-id="openedCharge?.id"
            :narrow="isList"
            @open="open({ kind: 'charge', charge: $event })"
          />
        </template>
      </template>
    </main>

    <div v-if="opened && data" class="side">
      <AccountPanel
        v-if="openedAccount"
        :account="openedAccount"
        :now="data.now"
        @close="close"
        @record-payment="dialog = { kind: 'payment', accounts: [openedAccount] }"
        @add-charge="dialog = { kind: 'charge', accounts: [openedAccount] }"
        @edit-billing="
          dialog = { kind: 'billing', account: openedAccount, billing: $event }
        "
        @open-payment="showPayment"
        @open-charge="showCharge"
        @open-student="$emit('openStudent', openedAccount.studentId)"
      />
      <PaymentPanel
        v-else-if="openedPayment"
        :key="openedPayment.id"
        :payment="openedPayment"
        :account="accountOf(openedPayment.student_id)"
        :now="data.now"
        @close="close"
        @open-account="showAccount(openedPayment.student_id)"
        @saved="onPaymentChanged"
        @deleted="onDeleted"
      />
      <ChargePanel
        v-else-if="openedCharge"
        :key="openedCharge.id"
        :charge="openedCharge"
        :lesson="data.lessons.get(openedCharge.source_id)"
        :account="accountOf(openedCharge.student_id)"
        :now="data.now"
        @close="close"
        @open-account="showAccount(openedCharge.student_id)"
        @open-lesson="$emit('openLesson', $event)"
        @saved="onChargeChanged"
        @deleted="onDeleted"
      />
    </div>

    <PaymentDialog
      v-if="dialog?.kind === 'payment'"
      :accounts="dialog.accounts"
      @close="dialog = undefined"
      @saved="onPaymentRecorded"
    />
    <AddChargeDialog
      v-else-if="dialog?.kind === 'charge'"
      :accounts="dialog.accounts"
      @close="dialog = undefined"
      @saved="onChargeAdded"
    />
    <BillingDialog
      v-else-if="dialog?.kind === 'billing'"
      :student-id="dialog.account.studentId"
      :student-name="dialog.account.name"
      :billing="dialog.billing"
      @close="dialog = undefined"
      @saved="onBillingSaved"
    />
  </div>
</template>

<style scoped>
.page {
  min-width: 0;
}

main {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 12px;
  min-width: 0;
  padding: 20px;
}

.header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.buttons {
  display: flex;
  gap: 8px;
}

.box {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 32px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  text-align: center;
}

.split {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
}

.split .side {
  position: sticky;
  top: 0;
  height: 100dvh;
  overflow-y: auto;
  border-left: 1px solid var(--border);
}

@media (max-width: 767px) {
  main {
    padding: 18px 12px 24px;
  }

  .buttons {
    flex-direction: row-reverse;
    width: 100%;
  }

  .buttons .button {
    flex: 1;
    justify-content: center;
  }
}
</style>
