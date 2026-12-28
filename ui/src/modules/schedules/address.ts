import type { Address } from './api'

/** An address as it's typed into a form. */
export type AddressInput = Record<keyof Address, string>

export const toAddressInput = (address: Address | null): AddressInput => ({
  name: address?.name ?? '',
  line_1: address?.line_1 ?? '',
  line_2: address?.line_2 ?? '',
  locality: address?.locality ?? '',
  administrative_area: address?.administrative_area ?? '',
  postal_code: address?.postal_code ?? '',
})

export const toAddress = (input: AddressInput): Address => ({
  name: input.name.trim() || null,
  line_1: input.line_1.trim(),
  line_2: input.line_2.trim() || null,
  locality: input.locality.trim(),
  administrative_area: input.administrative_area.trim().toUpperCase(),
  postal_code: input.postal_code.trim() || null,
})

/** Main studio, 123 Example Avenue */
export const addressTitle = ({ name, line_1 }: Address) =>
  [name, line_1].filter(Boolean).join(', ')

/** Suite 4, Los Angeles, CA 90012 */
export const addressRest = (address: Address) =>
  [
    address.line_2,
    address.locality,
    [address.administrative_area, address.postal_code].filter(Boolean).join(' '),
  ]
    .filter(Boolean)
    .join(', ')

/** Opens Google Maps. Leaves out the suite, because the pin is for the building. */
export function mapsUrl(address: Address) {
  const query = [
    address.line_1,
    address.locality,
    address.administrative_area,
    address.postal_code,
  ]
  return `https://www.google.com/maps/search/?${new URLSearchParams({
    api: '1',
    query: query.filter(Boolean).join(', '),
  })}`
}

/** meet.example.com/priya-voice, without the https:// or a long query. */
export const shortLink = (link: string) =>
  link.replace(/^https?:\/\//, '').replace(/\?.*/, '')
