<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconCalendarMonth, IconChartLine, IconUsers } from '@tabler/icons-vue'
import PageHeader from '../../components/PageHeader.vue'
import SelectMenu from '../../components/SelectMenu.vue'
import LessonsCard from './LessonsCard.vue'
import { PERIODS } from './periods'
import PerformanceCard from './PerformanceCard.vue'
import TrendsPanel from './TrendsPanel.vue'
import { useDashboard } from './useDashboard'

const {
  period,
  studentId,
  studentOptions,
  status,
  load,
  current,
  previous,
  weeks,
} = useDashboard()
const trendsOpened = ref(true)
// Without data the chart would show zero lessons
const showTrends = computed(() => trendsOpened.value && status.value !== 'error')

load()
</script>

<template>
  <div class="page" :class="{ 'with-trends': showTrends }">
    <main class="main">
      <PageHeader title="Home" subtitle="See how lessons are going across your studio" />

      <div class="toolbar">
        <SelectMenu v-model="studentId" label="Student" :options="studentOptions">
          <template #icon><IconUsers :size="15" :stroke="1.75" /></template>
        </SelectMenu>
        <SelectMenu v-model="period" label="Period" :options="PERIODS">
          <template #icon><IconCalendarMonth :size="15" :stroke="1.75" /></template>
        </SelectMenu>
        <button
          v-if="!trendsOpened"
          type="button"
          class="button show-trends"
          @click="trendsOpened = true"
        >
          <IconChartLine :size="15" :stroke="1.75" />
          Trends
        </button>
      </div>

      <div v-if="status === 'error'" class="error" role="alert">
        <p>Your lessons couldn't be loaded.</p>
        <button type="button" class="button" @click="load">Try again</button>
      </div>
      <div
        v-else
        class="cards"
        :class="{ loading: status === 'loading' }"
        :aria-busy="status === 'loading'"
      >
        <PerformanceCard :current="current" :previous="previous" />
        <LessonsCard :summary="current" />
      </div>
    </main>

    <TrendsPanel
      v-if="showTrends"
      class="trends"
      :class="{ loading: status === 'loading' }"
      :weeks="weeks"
      @close="trendsOpened = false"
    />
  </div>
</template>

<style scoped>
.page {
  min-width: 0;
}

.main {
  min-width: 0;
  padding: 20px;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 18px 0 12px;
}

.show-trends {
  margin-left: auto;
}

.cards {
  display: grid;
  gap: 12px;
}

.cards,
.trends {
  transition: opacity 150ms ease;
}

.loading {
  opacity: 0.4;
}

.error {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 48px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
}

.trends {
  border-top: 1px solid var(--border);
}

@media (min-width: 1000px) {
  .with-trends {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 380px;
  }

  .trends {
    position: sticky;
    top: 0;
    height: 100dvh;
    overflow-y: auto;
    border-top: 0;
    border-left: 1px solid var(--border);
  }
}
</style>
