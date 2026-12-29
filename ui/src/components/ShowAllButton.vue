<script setup lang="ts">
defineProps<{
  /** How many there are in all. */
  count: number
}>()
const showAll = defineModel<boolean>({ required: true })
</script>

<template>
  <button type="button" :aria-expanded="showAll" @click="showAll = !showAll">
    {{ showAll ? 'Show fewer' : `Show all ${count}` }}
  </button>
</template>

<style scoped>
button {
  width: 100%;
  padding: 8px 14px;
  border-top: 1px solid var(--border);
  color: var(--text-strong);
  text-align: left;
  text-decoration: underline;
  text-decoration-color: #7a7a7a;
  text-underline-offset: 3px;
}

button:focus-visible {
  outline-offset: -2px;
}

@media (max-width: 767px) {
  button {
    min-height: 44px;
  }
}
</style>
