import { formatPhone, parsePhone } from '../../lib/phone'
import {
  addPaymentMethod,
  createBillingProfile,
  getBillingProfile,
  listPaymentMethods,
  updateBillingProfile,
  updatePaymentMethod,
  type BillingProfile,
  type Method,
  type MethodDetails,
  type PaymentMethod,
} from './api'

export const METHODS: Record<Method, string> = {
  cash: 'Cash',
  check: 'Check',
  zelle: 'Zelle',
  paypal: 'PayPal',
  venmo: 'Venmo',
}

/** What a student pays per lesson, and how. */
export interface Billing {
  profile: BillingProfile
  methods: PaymentMethod[]
}

/** Undefined if it isn't set up yet. */
export async function getBilling(studentId: string): Promise<Billing | undefined> {
  const profile = await getBillingProfile(studentId)
  return profile && { profile, methods: await listPaymentMethods(profile.id) }
}

export const preferredMethod = ({ profile, methods }: Billing) =>
  methods.find((method) => method.id === profile.preferred_payment_method_id)

/** Where to find someone on a payment app, like @priya-r on Venmo. */
export function describeAccount({ zelle, paypal_handle, venmo_username }: MethodDetails) {
  const phone = zelle?.phone_number && formatPhone(zelle.phone_number)
  return (
    phone ||
    zelle?.email ||
    zelle?.tag ||
    paypal_handle ||
    (venmo_username && `@${venmo_username}`)
  )
}

/** Venmo, @priya-r */
export const describeMethod = (method: PaymentMethod) =>
  [METHODS[method.method], describeAccount(method)].filter(Boolean).join(', ')

// ---------------------------------------------------------------------------
// The form. See BillingFields
// ---------------------------------------------------------------------------

export type ZelleBy = 'phone' | 'email' | 'tag'

/** Billing as it's typed into a form. */
export interface BillingInput {
  /** In dollars. Empty until it's typed. */
  rate: number | ''
  method: Method | ''
  zelleName: string
  zelleBy: ZelleBy
  /** A Zelle phone, email or tag, a PayPal handle, or a Venmo username. */
  account: string
}

/** What the form shows for a payment method that may already be saved. */
export function toMethodInput(method: Method | '', saved?: PaymentMethod) {
  const { zelle, paypal_handle, venmo_username } = saved ?? {}
  const zelleBy: ZelleBy = zelle?.email ? 'email' : zelle?.tag ? 'tag' : 'phone'
  const phone = zelle?.phone_number ? formatPhone(zelle.phone_number) : ''
  return {
    method,
    zelleName: zelle?.recipient_name ?? '',
    zelleBy,
    account: phone || zelle?.email || zelle?.tag || paypal_handle || venmo_username || '',
  }
}

/** Fills in the default rate if billing isn't set up yet. */
export function toBillingInput(
  billing: Billing | undefined,
  defaultRateCents: number | null,
): BillingInput {
  const preferred = billing && preferredMethod(billing)
  const rateCents = billing?.profile.default_rate_cents ?? defaultRateCents
  return {
    rate: rateCents === null ? '' : rateCents / 100,
    ...toMethodInput(preferred?.method ?? '', preferred),
  }
}

function toDetails(input: BillingInput): MethodDetails {
  const account = input.account.trim()
  switch (input.method) {
    case 'zelle':
      return {
        zelle: {
          recipient_name: input.zelleName.trim(),
          phone_number: input.zelleBy === 'phone' ? parsePhone(account) : null,
          email: input.zelleBy === 'email' ? account : null,
          tag: input.zelleBy === 'tag' ? account : null,
        },
      }
    case 'paypal':
      return { paypal_handle: account }
    case 'venmo':
      return { venmo_username: account.replace(/^@/, '') }
    default:
      return {}
  }
}

/** Sets up billing, or changes it. */
export async function saveBilling(studentId: string, input: BillingInput) {
  const rateCents = Math.round(Number(input.rate) * 100)
  // Always checks what's there, so trying again after an error is safe
  const billing = await getBilling(studentId)
  const profile = billing?.profile ?? (await createBillingProfile(studentId, rateCents))
  const methodId = await saveMethod(profile.id, billing?.methods ?? [], input)
  await updateBillingProfile(profile.id, {
    default_rate_cents: rateCents,
    preferred_payment_method_id: methodId,
  })
}

async function saveMethod(
  profileId: string,
  methods: PaymentMethod[],
  input: BillingInput,
) {
  if (!input.method) return null
  const details = toDetails(input)
  const saved = methods.find(({ method }) => method === input.method)
  if (!saved) return (await addPaymentMethod(profileId, input.method, details)).id
  if (Object.keys(details).length) await updatePaymentMethod(saved.id, details)
  return saved.id
}
