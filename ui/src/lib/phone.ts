/** (213) 555-0101 for a US number. Other numbers stay as they are. */
export function formatPhone(number: string) {
  const match = /^\+1(\d{3})(\d{3})(\d{4})$/.exec(number)
  return match ? `(${match[1]}) ${match[2]}-${match[3]}` : number
}

/**
 * +12135550101, which is what the API needs, or null if it isn't a phone number.
 * One without a country code is a US number.
 */
export function parsePhone(text: string) {
  const number = text.replace(/[\s().-]/g, '')
  if (/^\+[1-9]\d{6,14}$/.test(number)) return number
  const match = /^1?([2-9]\d{9})$/.exec(number)
  return match ? `+1${match[1]}` : null
}
