<script setup lang="ts">
import type { AddressInput } from './address'

const address = defineModel<AddressInput>({ required: true })
</script>

<template>
  <label class="field">
    Place name
    <input v-model="address.name" placeholder="Main studio" />
  </label>
  <div class="row street">
    <label class="field">
      <span class="required">Street address</span>
      <input v-model="address.line_1" required />
    </label>
    <label class="field">
      Apt or suite
      <input v-model="address.line_2" />
    </label>
  </div>
  <div class="row city">
    <label class="field">
      <span class="required">City</span>
      <input v-model="address.locality" required />
    </label>
    <label class="field">
      <span class="required">State</span>
      <input
        v-model="address.administrative_area"
        required
        pattern="[A-Za-z]{2}"
        title="Two letters, like CA"
        maxlength="2"
        placeholder="CA"
      />
    </label>
    <label class="field">
      ZIP
      <input v-model="address.postal_code" inputmode="numeric" />
    </label>
  </div>
</template>

<style scoped>
.row {
  display: grid;
  gap: 12px;
}

.street {
  grid-template-columns: 2fr 1fr;
}

.city {
  grid-template-columns: 2fr 64px 1fr;
}
</style>
