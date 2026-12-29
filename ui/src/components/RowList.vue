<script lang="ts">
export interface Row {
  id: string
  title: string
  detail: string
  /** On the right, like an amount. */
  value: string
  /** Below the value. */
  note?: string
  /** For a value that doesn't need attention. */
  muted?: boolean
  struck?: boolean
}
</script>
<script setup lang="ts">
import { IconChevronRight } from '@tabler/icons-vue'

/** Rows that open something, where there's no room for a table. */
defineProps<{ rows: Row[] }>()
defineEmits<{ open: [id: string] }>()
</script>

<template>
  <ul>
    <li v-for="row in rows" :key="row.id">
      <button type="button" @click="$emit('open', row.id)">
        <span class="text">
          <strong>{{ row.title }}</strong>
          <span class="muted">{{ row.detail }}</span>
        </span>
        <span class="right">
          <span class="value" :class="{ muted: row.muted, struck: row.struck }">
            {{ row.value }}
          </span>
          <span v-if="row.note" class="note">{{ row.note }}</span>
        </span>
        <IconChevronRight :size="16" :stroke="1.75" class="muted" />
      </button>
    </li>
  </ul>
</template>

<style scoped>
ul {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

li + li {
  border-top: 1px solid var(--border);
}

button {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 60px;
  padding: 10px 10px 10px 14px;
  text-align: left;
}

button:focus-visible {
  outline-offset: -2px;
}

.text {
  display: grid;
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
}

strong {
  color: var(--text-strong);
  font-size: 14px;
  font-weight: 600;
}

.right {
  display: grid;
  flex: none;
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.value {
  color: var(--text-strong);
  font-weight: 500;
}

.muted,
.note {
  color: var(--text-muted);
}

.note {
  font-size: 12px;
}

.struck {
  text-decoration: line-through;
}

svg {
  flex: none;
}

@media (hover: hover) {
  button:hover {
    background: var(--bg-raised);
  }
}
</style>
