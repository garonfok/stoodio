<script setup lang="ts" generic="T extends string">
defineProps<{
  label: string
  options: readonly { value: T; label: string }[]
}>()
const model = defineModel<T>({ required: true })
</script>

<template>
  <div class="segments" role="group" :aria-label="label">
    <button
      v-for="option in options"
      :key="option.value"
      type="button"
      :aria-pressed="option.value === model"
      @click="model = option.value"
    >
      {{ option.label }}
    </button>
  </div>
</template>

<style scoped>
.segments {
  display: flex;
  gap: 2px;
  padding: 3px;
  border-radius: var(--radius-sm);
  background: var(--bg-control);
}

button {
  flex: 1;
  height: 22px;
  padding: 0 10px;
  border-radius: 3px;
  color: var(--text-muted);
  font-weight: 500;
}

button[aria-pressed='true'] {
  background: #3a3a3a;
  color: var(--text-strong);
}

@media (hover: hover) {
  button:hover {
    color: var(--text-strong);
  }
}

@media (max-width: 767px) {
  button {
    height: 38px;
  }
}
</style>
