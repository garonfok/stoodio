<script setup lang="ts">
import { NavLink } from '@mantine-vue/core'
import {
  IconCalendar,
  IconChartBar,
  IconHome,
  IconPigMoney,
  IconSettings,
  IconUsers,
} from '@tabler/icons-vue'

defineProps<{ active: string }>()
defineEmits<{ navigate: [label: string] }>()

const groups = [
  [
    { link: '', label: 'Home', icon: IconHome },
    { link: '', label: 'Lessons', icon: IconCalendar },
    { link: '', label: 'Students', icon: IconUsers },
    { link: '', label: 'Billings', icon: IconPigMoney },
    { link: '', label: 'Reports', icon: IconChartBar },
  ],
  // At the bottom of the sidebar
  [{ link: '', label: 'Settings', icon: IconSettings }],
]
</script>

<template>
  <nav class="nav" aria-label="Main">
    <div class="brand">
      <span class="brand-mark" aria-hidden="true">S</span>
      Stoodio
    </div>

    <div v-for="(items, i) in groups" :key="i" class="group">
      <NavLink
        v-for="item in items"
        :key="item.label"
        :href="item.link"
        :label="item.label"
        :active="item.label === active"
        :aria-current="item.label === active ? 'page' : undefined"
        @click.prevent="$emit('navigate', item.label)"
      >
        <template #leftSection>
          <component :is="item.icon" :size="15" :stroke="1.75" />
        </template>
      </NavLink>
    </div>
  </nav>
</template>

<style scoped>
.nav {
  display: flex;
  flex-direction: column;
  gap: 14px;
  height: 100%;
  padding: 16px 10px 10px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 8px;
  color: var(--text-strong);
  font-weight: 600;
}

.brand-mark {
  display: grid;
  place-items: center;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--text-strong);
  color: var(--bg-sidebar);
  font-size: 11px;
}

.group {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.group:last-child {
  margin-top: auto;
}
</style>
