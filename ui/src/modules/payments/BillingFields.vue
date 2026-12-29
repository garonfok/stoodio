<script setup lang="ts">
import PhoneField from '../../components/PhoneField.vue'
import type { Method, PaymentMethod } from './api'
import { METHODS, toMethodInput, type BillingInput } from './billing'

const props = defineProps<{
  /** Ones that are already saved, to fill in when they're picked. */
  methods?: PaymentMethod[]
}>()
const billing = defineModel<BillingInput>({ required: true })

function onMethodChange(event: Event) {
  const method = (event.target as HTMLSelectElement).value as Method | ''
  const saved = props.methods?.find((candidate) => candidate.method === method)
  billing.value = { rate: billing.value.rate, ...toMethodInput(method, saved) }
}
</script>

<template>
  <div class="row">
    <label class="field">
      <span class="required">Rate per lesson ($)</span>
      <input
        v-model.number="billing.rate"
        type="number"
        inputmode="decimal"
        min="0"
        step="0.01"
        required
      />
    </label>
    <label class="field">
      Usually pays by
      <select :value="billing.method" @change="onMethodChange">
        <option value="">Not set</option>
        <option v-for="(label, method) in METHODS" :key="method" :value="method">
          {{ label }}
        </option>
      </select>
    </label>
  </div>

  <template v-if="billing.method === 'zelle'">
    <label class="field">
      <span class="required">Name on Zelle</span>
      <input v-model="billing.zelleName" required />
    </label>
    <div class="row zelle">
      <label class="field">
        <span class="required">Found by</span>
        <select v-model="billing.zelleBy" @change="billing.account = ''">
          <option value="phone">Phone</option>
          <option value="email">Email</option>
          <option value="tag">Tag</option>
        </select>
      </label>
      <PhoneField
        v-if="billing.zelleBy === 'phone'"
        v-model="billing.account"
        label="Phone"
        required
      />
      <label v-else class="field">
        <span class="required">{{ billing.zelleBy === 'email' ? 'Email' : 'Tag' }}</span>
        <input
          v-model="billing.account"
          :type="billing.zelleBy === 'email' ? 'email' : 'text'"
          required
        />
      </label>
    </div>
  </template>

  <label v-else-if="billing.method === 'paypal' || billing.method === 'venmo'" class="field">
    <span class="required">
      {{ billing.method === 'paypal' ? 'PayPal handle' : 'Venmo username' }}
    </span>
    <input v-model="billing.account" required />
  </label>
</template>

<style scoped>
.row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.zelle {
  grid-template-columns: 1fr 2fr;
}
</style>
