<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { IconX } from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'
import type { LessonSummary, WeekSummary } from './metrics'

const props = defineProps<{ weeks: WeekSummary[] }>()
defineEmits<{ close: [] }>()

const SERIES: { key: keyof LessonSummary; label: string; color: string }[] = [
  { key: 'total', label: 'Total', color: 'var(--series-total)' },
  { key: 'completed', label: 'Completed', color: 'var(--series-completed)' },
  { key: 'cancelled', label: 'Cancelled', color: 'var(--series-cancelled)' },
  { key: 'noShow', label: 'No-shows', color: 'var(--series-no-show)' },
]

const hidden = reactive(new Set<string>())
const hovered = ref<number | null>(null)

const visible = computed(() => SERIES.filter(({ key }) => !hidden.has(key)))

function toggle(key: string) {
  if (!hidden.delete(key)) hidden.add(key)
}

// Round steps, so the axis reads 0, 5, 10 and not 0, 4.6, 9.2. It ignores which
// series are hidden, so toggling one doesn't move the others
const ticks = computed(() => {
  const max = Math.max(5, ...props.weeks.map((week) => week.total))
  const step = [1, 2, 5, 10, 20, 25, 50, 100].find((s) => max / s <= 5) ?? 200
  return Array.from({ length: Math.ceil(max / step) + 1 }, (_, i) => i * step)
})

// Positions are percentages of the plot, so the chart stretches to fit
const x = (index: number) => (index / (props.weeks.length - 1)) * 100
const y = (value: number) => 100 - (value / ticks.value.at(-1)!) * 100

const points = (key: keyof LessonSummary) =>
  props.weeks.map((week, i) => `${x(i)},${y(week[key])}`).join(' ')

const day = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' })

const weekLabel = (index: number) =>
  index === props.weeks.length - 1
    ? 'This week'
    : day.format(props.weeks[index]!.weekStart)

const axisLabels = computed(() => {
  const last = props.weeks.length - 1
  return [0, Math.floor(last / 2), last].map((i) => ({ i, label: weekLabel(i) }))
})

function onPointerMove(event: PointerEvent) {
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const ratio = (event.clientX - box.left) / box.width
  const last = props.weeks.length - 1
  hovered.value = Math.min(last, Math.max(0, Math.round(ratio * last)))
}

function moveBy(step: number) {
  const last = props.weeks.length - 1
  const from = hovered.value ?? (step > 0 ? -1 : last + 1)
  hovered.value = Math.min(last, Math.max(0, from + step))
}
</script>

<template>
  <aside class="panel" aria-label="Trends">
    <div class="panel-header">
      <h2>Last {{ weeks.length }} weeks</h2>
      <button
        type="button"
        class="icon-button"
        aria-label="Close trends"
        @click="$emit('close')"
      >
        <IconX :size="16" :stroke="1.75" />
      </button>
    </div>

    <PanelCard title="Lesson trends" class="card">
      <template #header>
        <div class="chips">
          <button
            v-for="series in SERIES"
            :key="series.key"
            type="button"
            class="chip"
            :aria-pressed="!hidden.has(series.key)"
            @click="toggle(series.key)"
          >
            <span class="dot" :style="{ background: series.color }" />
            {{ series.label }}
          </button>
        </div>
      </template>

      <div class="chart">
        <div class="y-axis" aria-hidden="true">
          <span v-for="tick in ticks" :key="tick" :style="{ top: `${y(tick)}%` }">
            {{ tick }}
          </span>
        </div>

        <div
          class="plot"
          tabindex="0"
          role="group"
          aria-label="Lessons per week. Use the arrow keys to read each week."
          @pointermove="onPointerMove"
          @pointerleave="hovered = null"
          @blur="hovered = null"
          @keydown.left.prevent="moveBy(-1)"
          @keydown.right.prevent="moveBy(1)"
          @keydown.esc="hovered = null"
        >
          <div
            v-for="tick in ticks"
            :key="tick"
            class="gridline"
            :style="{ top: `${y(tick)}%` }"
          />
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
            <polyline
              v-for="series in visible"
              :key="series.key"
              :points="points(series.key)"
              :stroke="series.color"
            />
          </svg>

          <template v-if="hovered !== null && weeks[hovered]">
            <div class="crosshair" :style="{ left: `${x(hovered)}%` }" />
            <span
              v-for="series in visible"
              :key="series.key"
              class="marker"
              :style="{
                left: `${x(hovered)}%`,
                top: `${y(weeks[hovered]![series.key])}%`,
                background: series.color,
              }"
            />
            <div
              class="readout"
              :class="{ flipped: hovered > weeks.length / 2 }"
              :style="{ left: `${x(hovered)}%` }"
              aria-live="polite"
            >
              <p>
                {{ hovered === weeks.length - 1 ? 'This week' : `Week of ${weekLabel(hovered)}` }}
              </p>
              <ul>
                <li v-for="series in visible" :key="series.key">
                  <span class="key" :style="{ background: series.color }" />
                  <strong>{{ weeks[hovered]![series.key] }}</strong>
                  {{ series.label }}
                </li>
              </ul>
            </div>
          </template>
        </div>

        <div class="x-axis" aria-hidden="true">
          <span v-for="{ i, label } in axisLabels" :key="i" :style="{ left: `${x(i)}%` }">
            {{ label }}
          </span>
        </div>
      </div>

      <div class="visually-hidden">
        <table>
          <caption>Lessons per week</caption>
          <thead>
            <tr>
              <th scope="col">Week</th>
              <th v-for="series in SERIES" :key="series.key" scope="col">
                {{ series.label }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(week, i) in weeks" :key="i">
              <th scope="row">{{ weekLabel(i) }}</th>
              <td v-for="series in SERIES" :key="series.key">{{ week[series.key] }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </PanelCard>
  </aside>
</template>

<style scoped>
.panel {
  padding: 8px 16px 16px;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 28px;
  margin-bottom: 16px;
}

.card {
  --card-bg: var(--bg-raised);

  position: relative;
}

.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 8px;
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;
  padding: 0 5px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--bg-control);
  color: var(--text-strong);
  font-size: 12px;
}

.chip[aria-pressed='false'] {
  border-color: var(--border);
  background: none;
  color: var(--text-muted);
}

.chip[aria-pressed='false'] .dot {
  opacity: 0.35;
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.chart {
  display: grid;
  grid-template-columns: 24px minmax(0, 1fr);
  padding: 28px 24px 12px 12px;
  color: var(--text-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.y-axis,
.x-axis {
  position: relative;
}

.y-axis span {
  position: absolute;
  right: 8px;
  transform: translateY(-50%);
}

.x-axis {
  grid-column: 2;
  height: 28px;
}

.x-axis span {
  position: absolute;
  bottom: 0;
  transform: translateX(-50%);
  white-space: nowrap;
}

.x-axis span:first-child {
  transform: translateX(-8px);
}

.x-axis span:last-child {
  transform: translateX(calc(-100% + 12px));
}

.plot {
  position: relative;
  height: 160px;
  border-radius: 2px;
  touch-action: pan-y;
}

.gridline {
  position: absolute;
  left: 0;
  right: 0;
  border-top: 1px dashed #323232;
}

.plot svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  overflow: visible;
}

polyline {
  fill: none;
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
  vector-effect: non-scaling-stroke;
}

.crosshair {
  position: absolute;
  top: 0;
  bottom: 0;
  border-left: 1px solid var(--border-strong);
}

.marker {
  position: absolute;
  width: 12px;
  height: 12px;
  margin: -6px 0 0 -6px;
  border: 2px solid var(--bg);
  border-radius: 50%;
}

.readout {
  position: absolute;
  top: 0;
  z-index: 1;
  margin-left: 12px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-raised);
  box-shadow: 0 8px 24px rgb(0 0 0 / 40%);
  color: var(--text);
  white-space: nowrap;
  pointer-events: none;
}

.readout.flipped {
  margin-left: -12px;
  transform: translateX(-100%);
}

.readout p {
  margin-bottom: 4px;
  color: var(--text-muted);
}

.readout li {
  display: flex;
  align-items: center;
  gap: 6px;
}

.readout strong {
  min-width: 14px;
  color: var(--text-strong);
  font-weight: 600;
}

.key {
  width: 10px;
  height: 2px;
  border-radius: 1px;
}
</style>
