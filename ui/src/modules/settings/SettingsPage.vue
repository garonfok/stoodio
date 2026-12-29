<script setup lang="ts">
import { computed } from 'vue'
import PageHeader from '../../components/PageHeader.vue'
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
          </label>
        </div>
        <label class="field">
          <span class="required">Time zone</span>
          <select v-model="lesson.zone" required>
            <option v-for="(label, zone) in zones" :key="zone" :value="zone">
              {{ label }}
            </option>
          </select>
        </label>
      </SettingsCard>

      <SettingsCard title="Studio address" :is-changed="isAddressChanged" :save="saveAddress">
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
