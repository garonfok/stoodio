<script setup lang="ts">
import { IconSearch } from '@tabler/icons-vue'

defineProps<{ label: string; placeholder: string }>()
const query = defineModel<string>({ required: true })
</script>

<template>
  <label class="search field">
    <IconSearch :size="15" :stroke="1.75" />
    <input v-model="query" type="search" :aria-label="label" :placeholder="placeholder" />
  </label>
</template>

<style scoped>
.search {
  position: relative;
}

svg {
  position: absolute;
  top: 50%;
  left: 9px;
  color: var(--text-muted);
  pointer-events: none;
  transform: translateY(-50%);
}

.search input {
  height: 28px;
  padding-left: 30px;
}

input::placeholder {
  color: #8f8f8f;
  opacity: 1;
}

@media (max-width: 767px) {
  .search input {
    height: 44px;
    padding-left: 36px;
  }
}
</style>
