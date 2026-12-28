<script setup lang="ts">
import { computed } from 'vue'
import { IconChevronLeft, IconChevronRight } from '@tabler/icons-vue'
import { formatMonth } from '../lib/dates'

const props = defineProps<{ yearOnly?: boolean }>()
/** The first day of the month that's showing. */
const month = defineModel<Date>({ required: true })

const MONTHS = Array.from({ length: 12 }, (_, i) => formatMonth(new Date(2026, i)))

const years = computed(() => {
  const year = month.value.getFullYear()
  return Array.from({ length: 11 }, (_, i) => year - 5 + i)
})

const show = (year: number, monthIndex: number) =>
  (month.value = new Date(year, monthIndex))

const step = (direction: 1 | -1) =>
  show(
    month.value.getFullYear(),
    month.value.getMonth() + direction * (props.yearOnly ? 12 : 1),
  )

const valueOf = (event: Event) => Number((event.target as HTMLSelectElement).value)
</script>

<template>
  <div class="switcher">
    <button
      type="button"
      class="icon-button"
      :aria-label="yearOnly ? 'Earlier year' : 'Earlier month'"
      @click="step(-1)"
    >
      <IconChevronLeft :size="16" :stroke="1.75" />
    </button>
    <div>
      <select
        v-if="!yearOnly"
        aria-label="Month"
        :value="month.getMonth()"
        @change="show(month.getFullYear(), valueOf($event))"
      >
        <option v-for="(name, i) in MONTHS" :key="name" :value="i">{{ name }}</option>
      </select>
      <select
        aria-label="Year"
        :value="month.getFullYear()"
        @change="show(valueOf($event), month.getMonth())"
      >
        <option v-for="year in years" :key="year" :value="year">{{ year }}</option>
      </select>
    </div>
    <button
      type="button"
      class="icon-button"
      :aria-label="yearOnly ? 'Later year' : 'Later month'"
      @click="step(1)"
    >
      <IconChevronRight :size="16" :stroke="1.75" />
    </button>
  </div>
</template>

<style scoped>
.switcher {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}

/* .switcher wins over the styles for selects in a .field */
.switcher select {
  width: auto;
  height: 28px;
  padding: 0 4px;
  border: 0;
  border-radius: var(--radius-sm);
  background: var(--bg-raised);
  color: var(--text-strong);
  font: inherit;
  font-weight: 600;
}

@media (max-width: 767px) {
  .switcher select,
  .icon-button {
    min-width: 44px;
    height: 44px;
  }

  .switcher select {
    font-size: 16px;
  }
}
</style>
