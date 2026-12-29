<script setup lang="ts">
import { computed, ref } from 'vue'
import PageHeader from '../../components/PageHeader.vue'
import { formatTimeIn, fromWallClock, toWallClock } from '../../lib/timeZone'
import { useAutoRefresh } from '../../lib/useAutoRefresh'
import { toAddress, toAddressInput } from '../schedules/address'
import AddressFields from '../schedules/AddressFields.vue'
import { updateSettings, type Settings } from './api'
import SettingsCard from './SettingsCard.vue'
import { useDraft } from './useDraft'
import { applySettings, useSettings } from './useSettings'

const ZONES: Record<string, string> = {
  'America/New_York': 'Eastern (New York)',
  'America/Chicago': 'Central (Chicago)',
  'America/Denver': 'Mountain (Denver)',
  'America/Phoenix': 'Arizona (Phoenix)',
  'America/Los_Angeles': 'Pacific (Los Angeles)',
  'America/Anchorage': 'Alaska (Anchorage)',
  'Pacific/Honolulu': 'Hawaii (Honolulu)',
}

async function save(changes: Partial<Settings>, reset: () => void) {
  applySettings(await updateSettings(changes))
  reset()
}

// ---------------------------------------------------------------------------
// Lessons
// ---------------------------------------------------------------------------

interface LessonInput {
  /** These are empty while they're being typed. */
  duration: number | ''
  /** In dollars. */
  rate: number | ''
  zone: string
}

const {
  draft: lesson,
  isChanged: isLessonChanged,
  reset: resetLesson,
} = useDraft((): LessonInput => {
  const { default_duration_mins, default_rate_cents, timezone } = useSettings()
  return {
    duration: default_duration_mins,
    rate: default_rate_cents === null ? '' : default_rate_cents / 100,
    zone: timezone,
  }
})

function saveLessons() {
  const { duration, rate, zone } = lesson.value
  return save(
    {
      default_duration_mins: Number(duration),
      default_rate_cents: rate === '' ? null : Math.round(rate * 100),
      timezone: zone,
    },
    resetLesson,
  )
}

/** Includes the saved one, even if it isn't in the United States. */
const zones = computed(() => {
  const { timezone } = useSettings()
  return timezone in ZONES ? ZONES : { ...ZONES, [timezone]: timezone }
})

/** The real time, not the studio's. See timeZone.ts. */
const now = ref(new Date())
useAutoRefresh(async () => {
  now.value = new Date()
})

/** What changing the time zone does to lessons that are already there. */
const shift = computed(() => {
  const { timezone } = useSettings()
  const clock = toWallClock(now.value, timezone)
  clock.setUTCHours(16, 0, 0, 0)
  const example = fromWallClock(clock, timezone)

  const before = formatTimeIn(example, timezone)
  const after = formatTimeIn(example, lesson.value.zone)
  return before === after ? undefined : { before, after }
})

// ---------------------------------------------------------------------------
// Address
// ---------------------------------------------------------------------------

const {
  draft: address,
  isChanged: isAddressChanged,
  reset: resetAddress,
} = useDraft(() => toAddressInput(useSettings().studio_address))

const saveAddress = () =>
  save({ studio_address: toAddress(address.value) }, resetAddress)
</script>

<template>
  <main>
    <PageHeader title="Settings" />

    <div class="cards">
      <SettingsCard title="Lessons" :is-changed="isLessonChanged" :save="saveLessons">
        <div class="row">
          <label class="field">
            <span class="required">Default length</span>
            <span class="length">
              <input
                v-model.number="lesson.duration"
                type="number"
                inputmode="numeric"
                min="1"
                required
              />
              min
            </span>
            <span class="hint">Filled in when you add a lesson.</span>
          </label>
          <label class="field">
            Default rate ($)
            <input
              v-model.number="lesson.rate"
              type="number"
              inputmode="decimal"
              min="0"
              step="0.01"
            />
            <span class="hint">
              Per lesson, filled in for new students. It doesn't change what anyone pays now.
            </span>
          </label>
        </div>
        <label class="field">
          <span class="required">Time zone</span>
          <select v-model="lesson.zone" required>
            <option v-for="(label, zone) in zones" :key="zone" :value="zone">
              {{ label }}
            </option>
          </select>
          <span class="hint">
            Lessons are shown and added in this time zone, even when your phone or computer is
            set to another one. It's {{ formatTimeIn(now, lesson.zone) }} there now.
          </span>
        </label>
        <p v-if="shift" role="status" class="shift">
          Lessons you already have will show at their new time: {{ shift.before }} becomes
          {{ shift.after }}.
        </p>
      </SettingsCard>

      <SettingsCard title="Studio address" :is-changed="isAddressChanged" :save="saveAddress">
        <p>
          Suggested for a student's first in-person lesson. Later ones suggest their last
          address.
        </p>
        <AddressFields v-model="address" />
      </SettingsCard>
    </div>
  </main>
</template>

<style scoped>
main {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 18px;
  min-width: 0;
  padding: 20px;
}

.cards {
  display: grid;
  grid-template-columns: minmax(0, 620px);
  align-items: start;
  gap: 16px;
}

.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: start;
  gap: 12px;
}

.length {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-muted);
}

.hint {
  color: var(--text-muted);
  font-size: 12px;
  line-height: 1.5;
}

.shift {
  margin-top: -6px;
  color: var(--text-strong);
}

@media (min-width: 1024px) {
  .cards {
    grid-template-columns: repeat(2, minmax(0, 620px));
  }
}

@media (max-width: 767px) {
  main {
    padding: 18px 12px 24px;
  }
}
</style>
