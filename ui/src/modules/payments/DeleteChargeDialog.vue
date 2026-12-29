<script setup lang="ts">
import FormDialog from '../../components/FormDialog.vue'
import { formatCents } from '../../lib/format'
import { describeOutcome, type Account } from './accounts'
import { voidCharge, type Charge } from './api'
import { isLesson, nameCharge } from './entries'

const props = defineProps<{ charge: Charge; account: Account }>()
defineEmits<{ close: []; saved: [] }>()

async function save() {
  await voidCharge(props.charge.id)
}
</script>

<template>
  <FormDialog
    title="Delete this charge?"
    submit-label="Delete charge"
    close-label="Keep charge"
    danger
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved')"
  >
    <p class="what">
      {{ account.name }}, {{ formatCents(charge.amount_cents) }}, {{ nameCharge(charge) }}
    </p>
    <p v-if="isLesson(charge)">
      If the lesson didn't happen, cancel it in Lessons instead, which removes its charge.
      To make it free, change the amount to 0.
    </p>
    <p v-else>Only delete a charge that was added by mistake.</p>
    <p class="effect">
      {{ describeOutcome(account, account.balance.balance_cents - charge.amount_cents) }}
      This can't be undone.
    </p>
  </FormDialog>
</template>

<style scoped>
.what {
  margin-top: -10px;
  color: var(--text-muted);
}

.effect {
  color: var(--text-strong);
}
</style>
