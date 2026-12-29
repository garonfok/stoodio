<script setup lang="ts">
import { IconTrash } from '@tabler/icons-vue'
import { describeStanding, type Account } from './accounts'
import DetailPanel from './DetailPanel.vue'

/** One payment or charge. */
defineProps<{
  account: Account
  kind: 'Payment' | 'Charge'
  cents: number
  /** For money that doesn't count. */
  struck?: boolean
}>()
defineEmits<{ close: []; delete: []; openAccount: [] }>()
</script>

<template>
  <DetailPanel
    :account="account"
    :name="`${kind} details`"
    :label="kind"
    :cents="cents"
    :struck="struck"
    @close="$emit('close')"
  >
    <div class="actions">
      <slot name="actions" />
      <button
        type="button"
        class="icon-button"
        :aria-label="`Delete ${kind.toLowerCase()}`"
        :title="`Delete ${kind.toLowerCase()}`"
        @click="$emit('delete')"
      >
        <IconTrash :size="16" :stroke="1.75" />
      </button>
    </div>
    <ul>
      <slot />
    </ul>
    <div>
      <p>{{ account.name }} {{ describeStanding(account.balance.balance_cents) }}.</p>
      <button type="button" class="link" @click="$emit('openAccount')">See account</button>
    </div>
  </DetailPanel>
</template>

<style scoped>
.actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.icon-button {
  flex: none;
  margin-left: auto;
}

ul {
  display: grid;
  gap: 10px;
  padding: 14px 0;
  border-top: 1px solid var(--border);
  border-bottom: 1px solid var(--border);
  line-height: 1.45;
}

ul :slotted(li) {
  display: flex;
  gap: 10px;
  overflow-wrap: anywhere;
}

ul :slotted(li > svg) {
  flex: none;
  margin-top: 1px;
  color: var(--text-muted);
}

ul :slotted(strong) {
  color: var(--text-strong);
  font-weight: 500;
}

@media (max-width: 767px) {
  .icon-button {
    width: 44px;
    height: 44px;
  }

  .link {
    min-height: 44px;
  }
}
</style>
