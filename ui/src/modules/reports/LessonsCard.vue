<script setup lang="ts">
import { computed, ref } from 'vue'
import PanelCard from '../../components/PanelCard.vue'
import type { LessonSummary } from './metrics'

const props = defineProps<{ summary: LessonSummary }>()

const STATUSES: { key: keyof LessonSummary; label: string; color: string }[] = [
  { key: 'completed', label: 'Completed', color: '#f2f2f2' },
  { key: 'scheduled', label: 'Scheduled', color: '#9a9a9a' },
  { key: 'cancelled', label: 'Cancelled', color: '#6b6b6b' },
  { key: 'noShow', label: 'No-shows', color: '#474747' },
]

const SIZE = 132
const STROKE = 15
const RADIUS = (SIZE - STROKE) / 2
const LENGTH = 2 * Math.PI * RADIUS
const GAP = 3

const highlighted = ref<string | null>(null)

const slices = computed(() => {
  const { total } = props.summary
  const shown = STATUSES.filter(({ key }) => props.summary[key] > 0)
  const gap = shown.length > 1 ? GAP : 0
  let offset = 0

  return STATUSES.map((status) => {
    const count = props.summary[status.key]
    const share = total ? count / total : 0
    const start = offset
    offset += share * LENGTH
    return {
      ...status,
      count,
      percent: Math.round(share * 100),
      // At least 1px, so one no-show among many lessons is still visible
      length: count ? Math.max(share * LENGTH - gap, 1) : 0,
      start,
    }
  })
})
</script>

<template>
  <PanelCard title="Lessons">
    <div class="content">
      <div class="donut">
        <svg :width="SIZE" :height="SIZE" aria-hidden="true">
          <g fill="none" :stroke-width="STROKE" :transform="`rotate(-90 ${SIZE / 2} ${SIZE / 2})`">
            <circle
              v-if="!summary.total"
              :cx="SIZE / 2"
              :cy="SIZE / 2"
              :r="RADIUS"
              stroke="var(--bg-control)"
            />
            <template v-for="slice in slices" :key="slice.key">
              <circle
                v-if="slice.length"
                class="slice"
                :class="{ dimmed: highlighted && highlighted !== slice.key }"
                :cx="SIZE / 2"
                :cy="SIZE / 2"
                :r="RADIUS"
                :stroke="slice.color"
                :stroke-dasharray="`${slice.length} ${LENGTH - slice.length}`"
                :stroke-dashoffset="-slice.start"
                @mouseenter="highlighted = slice.key"
                @mouseleave="highlighted = null"
              />
            </template>
          </g>
        </svg>
        <p class="total">
          <strong>{{ summary.total }}</strong>
          Total lessons
        </p>
      </div>

      <ul class="legend">
        <li
          v-for="slice in slices"
          :key="slice.key"
          :class="{ dimmed: highlighted && highlighted !== slice.key }"
          @mouseenter="highlighted = slice.key"
          @mouseleave="highlighted = null"
        >
          <span class="swatch" :style="{ background: slice.color }" />
          {{ slice.label }}
          <strong>{{ slice.count }}</strong>
          <span class="percent">{{ slice.percent }}%</span>
        </li>
      </ul>
    </div>
  </PanelCard>
</template>

<style scoped>
.content {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 24px 40px;
  padding: 20px;
}

.donut {
  position: relative;
}

.donut svg {
  display: block;
}

.total {
  position: absolute;
  inset: 0;
  display: grid;
  align-content: center;
  justify-items: center;
  color: var(--text-muted);
  font-size: 11px;
  pointer-events: none;
}

.total strong {
  color: var(--text-strong);
  font-size: 22px;
  font-weight: 600;
  line-height: 1.3;
}

.legend {
  width: 200px;
}

.legend li {
  display: grid;
  grid-template-columns: 8px 1fr auto 36px;
  align-items: center;
  gap: 8px;
  height: 28px;
}

.legend strong {
  color: var(--text-strong);
  font-weight: 600;
}

.swatch {
  width: 8px;
  height: 8px;
  border-radius: 2px;
}

.percent {
  color: var(--text-muted);
  text-align: right;
}

.legend strong,
.percent {
  font-variant-numeric: tabular-nums;
}

.slice,
.legend li {
  transition: opacity 120ms ease;
}

.dimmed {
  opacity: 0.35;
}
</style>
