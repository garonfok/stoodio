<script setup lang="ts">
defineProps<{ title: string }>()
</script>

<template>
  <section class="card" :aria-label="title">
    <div class="header">
      <h2>{{ title }}</h2>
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
  padding: 10px 10px 12px;
}

.body {
  border-top: 1px solid var(--border);
  background: var(--bg);
}
</style>
