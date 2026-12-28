<script setup lang="ts" generic="T extends string">
import { computed } from 'vue'
import { Menu } from '@mantine-vue/core'
import { IconSelector } from '@tabler/icons-vue'

const props = defineProps<{
  label: string
  options: readonly { value: T; label: string }[]
}>()
const model = defineModel<T>({ required: true })

const selected = computed(
  () => props.options.find((option) => option.value === model.value)?.label,
)
</script>

<template>
  <Menu position="bottom-start" :offset="4">
    <Menu.Target>
      <button type="button" class="button" :aria-label="`${label}: ${selected}`">
        <slot name="icon" />
        <span class="selected">{{ selected }}</span>
        <IconSelector :size="14" :stroke="1.75" class="arrows" />
      </button>
    </Menu.Target>
    <Menu.Dropdown>
      <Menu.RadioGroup
        :model-value="model"
        @update:model-value="model = $event as T"
      >
        <Menu.RadioItem
          v-for="option in options"
          :key="option.value"
          :value="option.value"
          close-menu-on-click
        >
          {{ option.label }}
        </Menu.RadioItem>
      </Menu.RadioGroup>
    </Menu.Dropdown>
  </Menu>
</template>

<style scoped>
.selected {
  overflow: hidden;
  text-overflow: ellipsis;
}

.arrows {
  flex: none;
  color: var(--text-muted);
}
</style>
