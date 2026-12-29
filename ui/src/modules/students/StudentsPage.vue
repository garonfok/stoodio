<script setup lang="ts">
import { computed, ref } from 'vue'
import { useMediaQuery } from '@mantine-vue/hooks'
import { IconPlus, IconSearch } from '@tabler/icons-vue'
import PageHeader from '../../components/PageHeader.vue'
import SegmentedControl from '../../components/SegmentedControl.vue'
import { plural } from '../../lib/format'
import AddStudentDialog, { type AddedStudent } from './AddStudentDialog.vue'
import { matches } from './search'
import StudentPage from './StudentPage.vue'
import StudentsList from './StudentsList.vue'
import StudentsTable from './StudentsTable.vue'
import { useStudents } from './useStudents'

defineEmits<{ openLessons: [studentId: string] }>()

const { data, failed, load } = useStudents()

const mediaOptions = { getInitialValueInEffect: false }
const isPhone = useMediaQuery('(max-width: 767px)', false, mediaOptions)
/** Too narrow for the table. */
const isNarrow = useMediaQuery('(max-width: 899px)', false, mediaOptions)

const STATUSES = [
  { value: 'active', label: 'Active' },
  { value: 'inactive', label: 'Inactive' },
] as const
type Status = (typeof STATUSES)[number]['value']

const status = ref<Status>('active')
const query = ref('')

const rowsWith = (wanted: Status) =>
  (data.value?.rows ?? []).filter(
    ({ student }) =>
      student.is_active === (wanted === 'active') && matches(student, query.value),
  )
const rows = computed(() => rowsWith(status.value))

const subtitle = computed(() => {
  if (!data.value) return failed.value ? '' : 'Loading…'
  const active = data.value.rows.filter(({ student }) => student.is_active)
  return plural(active.length, 'active student')
})

const noneText = computed(() => {
  const search = query.value.trim()
  return `No ${status.value} students${search ? ` match “${search}”` : ''}.`
})
/** Students with the other status who do match the search. */
const others = computed(() => {
  const other: Status = status.value === 'active' ? 'inactive' : 'active'
  const count = query.value.trim() ? rowsWith(other).length : 0
  return { status: other, count }
})

const isAdding = ref(false)
/** The student whose page is open. */
const opened = ref<AddedStudent>()

function open(student: AddedStudent) {
  isAdding.value = false
  opened.value = student
  window.scrollTo(0, 0)
}

function close() {
  opened.value = undefined
  void load()
}
</script>

<template>
  <StudentPage
    v-if="opened"
    :key="opened.id"
    :student-id="opened.id"
    :notice="
      opened.problem &&
      `The student was added, but this wasn't saved: ${opened.problem}. You can add it here.`
    "
    @close="close"
    @open-lessons="$emit('openLessons', opened.id)"
  />

  <main v-else>
    <div class="header">
      <PageHeader title="Students" :subtitle="subtitle" />
      <button type="button" class="button button-primary" @click="isAdding = true">
        <IconPlus :size="16" :stroke="1.75" />
        {{ isPhone ? 'Add' : 'Add student' }}
      </button>
    </div>

    <div class="toolbar">
      <label class="search field">
        <IconSearch :size="15" :stroke="1.75" />
        <input
          v-model="query"
          type="search"
          aria-label="Search students"
          placeholder="Name, parent or instrument"
        />
      </label>
      <SegmentedControl v-model="status" label="Status" :options="STATUSES" />
    </div>

    <div v-if="failed" class="empty" role="alert">
      <p>Your students couldn't be loaded.</p>
      <button type="button" class="button" @click="load">Try again</button>
    </div>
    <template v-else-if="data">
      <div v-if="!rows.length" class="empty">
        <p>{{ noneText }}</p>
        <button
          v-if="others.count"
          type="button"
          class="button button-outline"
          @click="status = others.status"
        >
          Show {{ others.count }} {{ others.status }}
        </button>
      </div>
      <StudentsList
        v-else-if="isNarrow"
        :rows="rows"
        :now="data.now"
        @open="open({ id: $event })"
      />
      <StudentsTable
        v-else
        :rows="rows"
        :now="data.now"
        :query="query"
        @open="open({ id: $event })"
      />
    </template>

    <AddStudentDialog v-if="isAdding" @close="isAdding = false" @saved="open" />
  </main>
</template>

<style scoped>
main {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 12px;
  min-width: 0;
  padding: 20px;
}

.header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.search {
  position: relative;
  width: 300px;
}

.search svg {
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

.search input::placeholder {
  color: #8f8f8f;
  opacity: 1;
}

.empty {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 32px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  text-align: center;
}

@media (max-width: 767px) {
  main {
    padding: 18px 12px 24px;
  }

  .toolbar > * {
    width: 100%;
  }

  .search input {
    height: 44px;
    padding-left: 36px;
  }
}
</style>
