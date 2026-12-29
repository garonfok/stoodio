<script lang="ts">
export interface Sort<T extends string> {
  column: T
  descending: boolean
}

export interface Heading<T extends string> {
  label: string
  /** Leave it out if the table can't be sorted by it. */
  column?: T
  /** Whether the first click sorts it from high to low. */
  descendsFirst?: boolean
  /** Only screen readers get to know what's in the column. */
  hidden?: boolean
}
</script>
<script setup lang="ts" generic="T extends string">
import { IconArrowDown, IconArrowUp, IconSelector } from '@tabler/icons-vue'

defineProps<{ headings: readonly Heading<T>[] }>()
const sort = defineModel<Sort<T>>()

function sortBy({ column, descendsFirst }: Heading<T>) {
  if (!column) return
  const isSame = sort.value?.column === column
  sort.value = {
    column,
    descending: isSame ? !sort.value?.descending : !!descendsFirst,
  }
}

function sortOf(column?: T) {
  if (!column) return undefined
  if (sort.value?.column !== column) return 'none'
  return sort.value.descending ? 'descending' : 'ascending'
}
const ICONS = { none: IconSelector, ascending: IconArrowUp, descending: IconArrowDown }
</script>

<template>
  <thead>
    <tr>
      <th
        v-for="heading in headings"
        :key="heading.label"
        scope="col"
        :aria-sort="sortOf(heading.column)"
      >
        <button v-if="heading.column" type="button" @click="sortBy(heading)">
          {{ heading.label }}
          <component :is="ICONS[sortOf(heading.column)!]" :size="13" :stroke="1.75" />
        </button>
        <span v-else :class="{ 'visually-hidden': heading.hidden }">
          {{ heading.label }}
        </span>
      </th>
    </tr>
  </thead>
</template>

<style scoped>
th {
  position: relative;
}

button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
  white-space: nowrap;
}

[aria-sort='ascending'] button,
[aria-sort='descending'] button {
  color: var(--text-strong);
}

@media (hover: hover) {
  button:hover {
    color: var(--text-strong);
  }
}
</style>
