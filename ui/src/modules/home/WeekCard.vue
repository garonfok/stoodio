<script setup lang="ts">
import { computed } from 'vue'
import PanelCard from '../../components/PanelCard.vue'
import type { LessonCounts } from '../schedules/lessons'

const props = defineProps<{ label: string; counts: LessonCounts }>()

const left = computed(() => props.counts.total - props.counts.done)
</script>

<template>
  <PanelCard title="This week" :note="label">
    <div class="week">
      <p v-if="!counts.total && !counts.cancelled">No lessons this week.</p>
      <template v-else>
        <p class="progress">
          <strong>{{ counts.done }} of {{ counts.total }}</strong>
          lessons done
        </p>
        <div class="pips" aria-hidden="true">
          <span v-for="i in counts.done" :key="`done-${i}`" class="done" />
          <span v-for="i in left" :key="`left-${i}`" />
          <span v-for="i in counts.cancelled" :key="`cancelled-${i}`" class="cancelled" />
        </div>
        <p class="rest">
          <span>{{ left }} to go</span>
          <span>{{ counts.cancelled || 'None' }} cancelled</span>
        </p>
      </template>
    </div>
  </PanelCard>
</template>

<style scoped>
.week {
  display: grid;
  gap: 12px;
  padding: 14px;
}

.progress {
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.progress strong {
  color: var(--text-strong);
  font-size: 24px;
  font-weight: 600;
  line-height: 1.3;
  font-variant-numeric: tabular-nums;
}

.pips {
  display: flex;
  gap: 3px;
}

.pips span {
  flex: 1;
  height: 8px;
  border: 1px solid var(--border-strong);
  border-radius: 2px;
  background: var(--border-strong);
}

.pips .done {
  border-color: var(--text-strong);
  background: var(--text-strong);
}

.pips .cancelled {
  border-color: #7a7a7a;
  background: none;
}

.rest {
  display: flex;
  justify-content: space-between;
  color: var(--text-muted);
  font-size: 12px;
}
</style>
