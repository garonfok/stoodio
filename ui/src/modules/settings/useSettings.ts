import { computed, shallowRef } from 'vue'
import { setStudioZone } from '../../lib/timeZone'
import { getSettings, type Settings } from './api'

const current = shallowRef<Settings>()

/** Undefined until they've loaded. Only App needs this: see useSettings. */
export const currentSettings = computed(() => current.value)

export function applySettings(settings: Settings) {
  // First, because pages read dates as soon as they get the settings
  setStudioZone(settings.timezone)
  current.value = settings
}

export async function loadSettings() {
  const settings = await getSettings()
  applySettings(settings)
  return settings
}

/** App waits for the settings before it shows a page, so pages always have them. */
export function useSettings() {
  if (!current.value) throw new Error("the settings haven't loaded yet")
  return current.value
}
