<script setup lang="ts">
import { computed } from 'vue'
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-vue'
import SearchField from '../../components/SearchField.vue'
import SegmentedControl from '../../components/SegmentedControl.vue'
import SelectMenu from '../../components/SelectMenu.vue'
import { formatMonthYear, startOfMonth } from '../../lib/dates'
import DateJump from '../schedules/DateJump.vue'
import type { ChargeKind } from './api'
import { KINDS } from './entries'
import type { Tab } from './useBillings'

defineProps<{ tab: Tab; today: Date; searching: boolean }>()
const emit = defineEmits<{ showTab: [tab: Tab] }>()

/** The first day of the month that's showing. */
const month = defineModel<Date>('month', { required: true })
const query = defineModel<string>('query', { required: true })
const kind = defineModel<ChargeKind | 'all'>('kind', { required: true })

const TABS = [
  { value: 'balances', label: 'Balances' },
  { value: 'payments', label: 'Payments' },
  { value: 'charges', label: 'Charges' },
] as const

/** What a search looks at. */
const HINTS = {
  payments: 'Student, method or reference',
  charges: 'Student or what it was for',
}

const KIND_OPTIONS = [
  { value: 'all', label: 'All charges' },
  ...Object.entries(KINDS).map(([value, label]) => ({
    value: value as ChargeKind,
    label,
  })),
] as { value: ChargeKind | 'all'; label: string }[]

const period = computed(() => ({
  range: 'month' as const,
  from: month.value,
  to: startOfMonth(month.value, 1),
}))

/** A search looks through every month, so choosing one ends the search. */
function goTo(day: Date) {
  query.value = ''
  month.value = startOfMonth(day)
}
</script>

<template>
  <div class="toolbar">
    <SegmentedControl
      class="tabs"
      label="Show"
      :options="TABS"
      :model-value="tab"
      @update:model-value="emit('showTab', $event)"
    />
    <template v-if="tab !== 'balances'">
      <div class="month">
        <button
          type="button"
          class="button step"
          aria-label="Previous month"
          :disabled="searching"
          @click="goTo(startOfMonth(month, -1))"
        >
          <IconChevronLeft :size="16" :stroke="1.75" />
        </button>
        <button
          type="button"
          class="button step next"
          aria-label="Next month"
          :disabled="searching"
          @click="goTo(startOfMonth(month, 1))"
        >
          <IconChevronRight :size="16" :stroke="1.75" />
        </button>
        <DateJump
          :label="searching ? 'Any month' : formatMonthYear(month)"
          :period="period"
          :today="today"
          @jump="goTo"
        />
      </div>
      <div class="filters">
        <SelectMenu
          v-if="tab === 'charges'"
          v-model="kind"
          label="Kind of charge"
          :options="KIND_OPTIONS"
        />
        <SearchField
          v-model="query"
          class="search"
          :label="`Search ${tab}`"
          :placeholder="HINTS[tab]"
        />
      </div>
    </template>
  </div>
</template>

<style scoped>
.toolbar,
.month,
.filters {
  display: flex;
  align-items: center;
  gap: 4px;
}

.toolbar {
  flex-wrap: wrap;
  gap: 8px 12px;
}

.step {
  justify-content: center;
  width: 28px;
  padding: 0;
}

.filters {
  flex: 1 1 200px;
  justify-content: flex-end;
  gap: 8px;
}

.search {
  flex: 0 1 270px;
}

@media (max-width: 767px) {
  .tabs,
  .month,
  .filters {
    flex: 1 1 100%;
  }

  .step {
    width: 44px;
  }

  /* The month goes between the arrows */
  .month {
    justify-content: space-between;
  }

  .next {
    order: 1;
  }

  .filters {
    flex-wrap: wrap;
  }

  .filters > :deep(*) {
    flex: 1 1 100%;
  }

  /* The kind of charge */
  .filters > :deep(.button) {
    justify-content: space-between;
    order: 1;
  }
}
</style>
