<script setup lang="ts">
defineProps<{ title: string; tag?: string; note?: string }>()
</script>

<template>
  <section class="card" :aria-label="title">
    <div class="header">
      <div class="title">
        <h2>{{ title }}</h2>
        <span v-if="tag" class="tag">{{ tag }}</span>
        <span v-if="note" class="note">{{ note }}</span>
        <div v-if="$slots.actions" class="actions"><slot name="actions" /></div>
      </div>
      <slot name="header" />
    </div>
    <div class="body">
      <slot />
    </div>
  </section>
</template>

<style scoped>
.card {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--card-bg, var(--bg-sidebar));
}

.header {
  padding: 10px 14px 12px;
}

.title {
  display: flex;
  align-items: baseline;
  gap: 12px;
}

.tag {
  color: var(--now-text);
  font-size: 12px;
  font-weight: 500;
}

.note {
  margin-left: auto;
  color: var(--text-muted);
  font-size: 12px;
}

.actions {
  display: flex;
  align-items: baseline;
  gap: 14px;
  margin-left: auto;
}

.body {
  border-top: 1px solid var(--border);
  background: var(--bg);
}
</style>
