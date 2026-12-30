<script setup lang="ts">
defineProps<{ message: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div role="alert">
    <p>{{ message }}</p>
    <button type="button" class="button" @click="$emit('retry')">Try again</button>
  </div>
</template>

<style scoped>
div {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 48px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}
</style>
