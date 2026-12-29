<script setup lang="ts">
defineProps<{ title: string; subtitle?: string }>()
</script>

<template>
  <header>
    <h1>{{ title }}</h1>
    <p v-if="subtitle !== undefined">{{ subtitle }}</p>
  </header>
</template>

<style scoped>
h1 {
  font-size: 20px;
  line-height: 1.2;
  letter-spacing: -0.01em;
}

p {
  margin-top: 6px;
  color: var(--text-muted);
}
</style>
