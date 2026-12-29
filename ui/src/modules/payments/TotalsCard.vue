<script setup lang="ts">
import { formatCents } from '../../lib/format'

defineProps<{
  label: string
  cents: number
  parts: { label: string; cents: number }[]
}>()
</script>

<template>
  <section aria-label="Totals">
    <div class="total">
      <p class="label">{{ label }}</p>
      <p class="amount">{{ formatCents(cents) }}</p>
    </div>
    <dl v-if="parts.length">
      <div v-for="part in parts" :key="part.label">
        <dt class="label">{{ part.label }}</dt>
        <dd>{{ formatCents(part.cents) }}</dd>
      </div>
    </dl>
  </section>
</template>

<style scoped>
section {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 12px 32px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-sidebar);
  font-variant-numeric: tabular-nums;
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
}

dl {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 32px;
  padding-bottom: 3px;
}

dd {
  color: var(--text-strong);
  font-weight: 500;
}

@media (min-width: 768px) {
  .total:not(:last-child) {
    padding-right: 32px;
    border-right: 1px solid var(--border);
  }
}

@media (max-width: 767px) {
  .total {
    flex: 1 1 100%;
  }

  dl {
    column-gap: 24px;
  }
}
</style>
