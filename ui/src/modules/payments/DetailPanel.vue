<script setup lang="ts">
import { IconX } from '@tabler/icons-vue'
import { formatCents } from '../../lib/format'
import type { Account } from './accounts'

/** What's inside depends on what was opened: an account, a payment or a charge. */
defineProps<{
  account: Account
  /** For screen readers. */
  name: string
  /** What the amount is. */
  label: string
  cents: number
  /** For money that doesn't count. */
  struck?: boolean
}>()
defineEmits<{ close: [] }>()
</script>

<template>
  <aside :aria-label="name" @keydown.esc="$emit('close')">
    <header>
      <div>
        <div class="title">
          <h2>{{ account.name }}</h2>
          <span v-if="account.student && !account.student.is_active" class="reason">
            Inactive
          </span>
        </div>
        <p class="muted">{{ account.student?.instrument }}</p>
      </div>
      <button
        type="button"
        class="icon-button"
        :aria-label="`Close ${name.toLowerCase()}`"
        @click="$emit('close')"
      >
        <IconX :size="16" :stroke="1.75" />
      </button>
    </header>
    <div>
      <p class="label">{{ label }}</p>
      <p class="amount" :class="{ struck }">{{ formatCents(cents) }}</p>
      <slot name="below-amount" />
    </div>
    <slot />
  </aside>
</template>

<style scoped>
aside {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 16px;
  min-width: 0;
  padding: 20px 16px;
}

header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 8px;
}

h2 {
  font-size: 16px;
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.muted {
  margin-top: 2px;
  color: var(--text-muted);
}

.icon-button {
  flex: none;
  margin: -3px -6px 0 0;
}

.label {
  color: var(--text-muted);
  font-size: 12px;
}

.amount {
  color: var(--text-strong);
  font-size: 24px;
  font-weight: 600;
  line-height: 1.3;
  font-variant-numeric: tabular-nums;
}

.struck {
  text-decoration: line-through;
}

@media (max-width: 767px) {
  aside {
    padding-top: 18px;
  }

  h2 {
    font-size: 20px;
  }

  .icon-button {
    width: 44px;
    height: 44px;
    margin: -6px -10px 0 0;
  }
}
</style>
