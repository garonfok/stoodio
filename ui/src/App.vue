<script setup lang="ts">
import { ref } from 'vue'
import { AppShell, NavLink, Title } from '@mantine-vue/core'
import {
  IconHome,
  IconCalendar,
  IconUsers,
  IconSettings,
  IconPigMoney,
} from '@tabler/icons-vue'

const opened = ref(false)
const active = ref('Billings')

const data = [
  { link: '', label: 'Home', icon: IconHome },
  { link: '', label: 'Lessons', icon: IconCalendar },
  { link: '', label: 'Students', icon: IconUsers },
  { link: '', label: 'Billings', icon: IconPigMoney },
  { link: '', label: 'Settings', icon: IconSettings },
]
</script>

<template>
  <AppShell
    padding="md"
    :navbar="{
      width: 300,
      breakpoint: 'sm',
      collapsed: { mobile: !opened },
    }"
  >
    <AppShell.Navbar class="nav">
      <Title :order="4" class="navTitle"><a>Stoodio</a></Title>
      <NavLink
        v-for="item in data"
        :key="item.label"
        :href="item.link"
        :label="item.label"
        :active="item.label === active"
        @click.prevent="active = item.label"
      >
        <template #leftSection>
          <component :is="item.icon" :size="20" :stroke="1.5" />
        </template>
      </NavLink>
    </AppShell.Navbar>

    <AppShell.Main style="background-color: var(--accent-bg)">Main</AppShell.Main>
  </AppShell>
</template>
