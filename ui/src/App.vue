<script setup lang="ts">
import { ref } from 'vue'
import { Drawer } from '@mantine-vue/core'
import { IconMenu2 } from '@tabler/icons-vue'
import AppSidebar from './components/AppSidebar.vue'
import PageHeader from './components/PageHeader.vue'
import HomePage from './modules/home/HomePage.vue'
import ReportsPage from './modules/reports/ReportsPage.vue'
import LessonsPage from './modules/schedules/LessonsPage.vue'
import StudentsPage from './modules/students/StudentsPage.vue'

const active = ref('Home')
const opened = ref(false)

/** Changes with every click in the menu, so Students goes back to the list. */
const visit = ref(0)
/** The student to show lessons for, or undefined for all of them. */
const lessonsOf = ref<string>()

function navigate(label: string) {
  active.value = label
  opened.value = false
  visit.value++
  lessonsOf.value = undefined
}

function openLessons(studentId: string) {
  navigate('Lessons')
  lessonsOf.value = studentId
  window.scrollTo(0, 0)
}
</script>

<template>
  <div class="shell">
    <aside class="sidebar">
      <AppSidebar :active="active" @navigate="navigate" />
    </aside>

    <header class="topbar">
      <button
        type="button"
        class="icon-button"
        aria-label="Open menu"
        @click="opened = true"
      >
        <IconMenu2 :size="18" :stroke="1.5" />
      </button>
      <span class="topbar-title">Stoodio</span>
    </header>

    <Drawer
      :opened="opened"
      :with-close-button="false"
      title="Menu"
      :class-names="{ header: 'visually-hidden' }"
      @close="opened = false"
    >
      <AppSidebar :active="active" @navigate="navigate" />
    </Drawer>

    <HomePage v-if="active === 'Home'" />
    <LessonsPage v-else-if="active === 'Lessons'" :initial-student-id="lessonsOf" />
    <StudentsPage
      v-else-if="active === 'Students'"
      :key="visit"
      @open-lessons="openLessons"
    />
    <ReportsPage v-else-if="active === 'Reports'" />
    <main v-else class="placeholder">
      <PageHeader :title="active" subtitle="This page isn't built yet." />
    </main>
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: 184px minmax(0, 1fr);
  min-height: 100dvh;
}

.sidebar {
  position: sticky;
  top: 0;
  height: 100dvh;
  overflow-y: auto;
  background: var(--bg-sidebar);
}

.topbar {
  display: none;
}

.placeholder {
  padding: 20px;
}

@media (max-width: 767px) {
  .shell {
    display: block;
  }

  .sidebar {
    display: none;
  }

  .topbar {
    position: sticky;
    top: 0;
    z-index: 100;
    display: flex;
    align-items: center;
    gap: 8px;
    height: 48px;
    padding: 0 12px;
    border-bottom: 1px solid var(--border);
    background: var(--bg-sidebar);
  }

  .topbar-title {
    color: var(--text-strong);
    font-weight: 600;
  }
}
</style>
