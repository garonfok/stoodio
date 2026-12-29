import { getJson, sendJson } from '../../lib/http'
import type { Address } from '../schedules/api'

export interface Settings {
  /** Like America/Los_Angeles. */
  timezone: string
  default_duration_mins: number
  /** Per lesson. */
  default_rate_cents: number | null
  studio_address: Address | null
}

export const getSettings = () => getJson<Settings>('/settings')

/** Only send what changed. Null clears the rate or the address. */
export const updateSettings = (changes: Partial<Settings>) =>
  sendJson<Settings>('PATCH', '/settings', changes)
