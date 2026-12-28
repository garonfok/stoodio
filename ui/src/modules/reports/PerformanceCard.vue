<script setup lang="ts">
import { computed } from 'vue'
import { Tooltip } from '@mantine-vue/core'
import { IconArrowDown, IconArrowUp, IconInfoCircle } from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'
import { percentChange, type LessonSummary } from './metrics'

const props = defineProps<{ current: LessonSummary; previous: LessonSummary }>()

const STATS: { key: keyof LessonSummary; label: string; info?: string }[] = [
  { key: 'completed', label: 'Completed' },
  {
    key: 'cancelled',
    label: 'Cancelled',
    info: 'Cancelled by you or by the student',
  },
  { key: 'noShow', label: 'No-shows' },
]

const stats = computed(() =>
  STATS.map((stat) => ({
    ...stat,
    value: props.current[stat.key],
    change: percentChange(props.current[stat.key], props.previous[stat.key]),
  })),
)
</script>

<template>
  <PanelCard title="Performance">
    <dl class="stats">
      <div v-for="stat in stats" :key="stat.key" class="stat">
        <dt>
          {{ stat.label }}
          <Tooltip v-if="stat.info" :label="stat.info">
            <button type="button" class="info" :aria-label="`About ${stat.label}`">
              <IconInfoCircle :size="13" :stroke="1.75" />
            </button>
          </Tooltip>
        </dt>
        <dd class="value">{{ stat.value }}</dd>
        <dd class="comparison">
          <template v-if="stat.change === null">
            <span class="change">New</span>
            none last period
          </template>
          <template v-else>
            <span class="change">
              <IconArrowUp v-if="stat.change > 0" :size="12" aria-hidden="true" />
              <IconArrowDown v-if="stat.change < 0" :size="12" aria-hidden="true" />
              {{ stat.change > 0 ? '+' : '' }}{{ stat.change }}%
            </span>
            from last period
          </template>
        </dd>
      </div>
    </dl>
  </PanelCard>
</template>

<style scoped>
.stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.stat {
  padding: 12px 10px 12px 12px;
}

.stat + .stat {
  border-left: 1px solid var(--border);
}

dt {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  white-space: nowrap;
}

.info {
  display: flex;
  border-radius: 50%;
  color: var(--text-muted);
}

.value {
  margin-top: 4px;
  color: var(--text-strong);
  font-size: 20px;
  font-weight: 600;
  line-height: 1.3;
}

.comparison {
  display: grid;
  justify-items: start;
  gap: 6px;
  margin-top: 8px;
  color: var(--text-muted);
  font-size: 11px;
  white-space: nowrap;
}

.change {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  height: 20px;
  padding: 0 6px;
  border-radius: 5px;
  background: var(--bg-control);
  color: var(--text-strong);
  font-size: 12px;
  font-weight: 500;
}
</style>
