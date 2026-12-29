<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  IconAlertCircle,
  IconChevronLeft,
  IconPencil,
  IconTrash,
} from '@tabler/icons-vue'
import NotesForm from '../../components/NotesForm.vue'
import { studioNow } from '../../lib/timeZone'
import AccountCard from '../payments/AccountCard.vue'
import { toAccount } from '../payments/accounts'
import BillingDialog from '../payments/BillingDialog.vue'
import { preferredMethod } from '../payments/billing'
import PaymentDialog from '../payments/PaymentDialog.vue'
import LessonForm from '../schedules/LessonForm.vue'
import { startOf } from '../schedules/lessons'
import PastLessonsCard from '../schedules/PastLessonsCard.vue'
import UpcomingLessonsCard from '../schedules/UpcomingLessonsCard.vue'
import { fullName, setStudentActive, updateStudent, type Parent } from './api'
import ContactLinks from './ContactLinks.vue'
import DeleteStudentDialog from './DeleteStudentDialog.vue'
import EditStudentDialog from './EditStudentDialog.vue'
import MarkInactiveDialog from './MarkInactiveDialog.vue'
import ParentDialog from './ParentDialog.vue'
import ParentsCard from './ParentsCard.vue'
import RemoveParentDialog from './RemoveParentDialog.vue'
import { useStudent } from './useStudent'

const props = defineProps<{
  studentId: string
  /** Something to say about how the student was added. */
  notice?: string
}>()
const emit = defineEmits<{ close: []; openLessons: [] }>()

const { data, failed, saving, actionError, load, change } = useStudent(props.studentId)

const isReachable = computed(() => {
  const student = data.value?.student
  if (!student) return false
  return [student, ...student.parents].some((c) => c.phone_number || c.email)
})

const bookedCount = computed(() => {
  if (!data.value) return 0
  const { lessons, now } = data.value
  return lessons.filter((l) => l.status === 'scheduled' && startOf(l) > now).length
})

type Dialog =
  | 'edit'
  | 'inactive'
  | 'delete'
  | 'lesson'
  | 'billing'
  | 'payment'
  | 'parent'
  | 'removeParent'

const dialog = ref<Dialog>()
/** The parent to edit or remove, or undefined to add one. */
const parent = ref<Parent>()

function openParent(chosen?: Parent) {
  parent.value = chosen
  dialog.value = 'parent'
}

function closeDialog() {
  dialog.value = undefined
}

function onSaved() {
  closeDialog()
  void load()
}

async function saveNotes(notes: string | null) {
  await updateStudent(props.studentId, { notes })
  await load()
}

/** Where to start when adding a lesson. */
function nextHour() {
  const start = studioNow()
  start.setHours(start.getHours() + 1, 0, 0, 0)
  return start
}
</script>

<template>
  <main>
    <button type="button" class="back" @click="emit('close')">
      <IconChevronLeft :size="15" :stroke="1.75" />
      Students
    </button>

    <div v-if="failed" class="load-error" role="alert">
      <p>This student couldn't be loaded.</p>
      <button type="button" class="button" @click="load">Try again</button>
    </div>
    <p v-else-if="!data" role="status">Loading…</p>

    <template v-else>
      <header>
        <div class="who">
          <div class="name">
            <h1>{{ fullName(data.student) }}</h1>
            <span v-if="!data.student.is_active" class="reason">Inactive</span>
          </div>
          <p class="instrument">{{ data.student.instrument }}</p>
          <div class="contact">
            <ContactLinks :contact="data.student" />
            <p v-if="!isReachable" class="missing">
              <IconAlertCircle :size="15" :stroke="1.75" />
              No contact details
            </p>
          </div>
        </div>
        <div class="actions">
          <button type="button" class="button" @click="dialog = 'edit'">
            <IconPencil :size="14" :stroke="1.75" />
            Edit
          </button>
          <button
            v-if="data.student.is_active"
            type="button"
            class="button button-outline"
            @click="dialog = 'inactive'"
          >
            Mark inactive
          </button>
          <button
            v-else
            type="button"
            class="button button-outline"
            :disabled="saving"
            @click="change(() => setStudentActive(studentId, true))"
          >
            Mark active
          </button>
          <button
            type="button"
            class="icon-button"
            aria-label="Delete student"
            title="Delete student"
            @click="dialog = 'delete'"
          >
            <IconTrash :size="16" :stroke="1.75" />
          </button>
        </div>
      </header>

      <p v-if="actionError || notice" class="notice" role="alert">
        {{ actionError || notice }}
      </p>

      <div class="cards">
        <UpcomingLessonsCard
          class="upcoming"
          :lessons="data.lessons"
          :schedules="data.schedules"
          :now="data.now"
          :is-active="data.student.is_active"
          @add="dialog = 'lesson'"
          @open-lessons="emit('openLessons')"
        />
        <PastLessonsCard class="past" :lessons="data.lessons" :now="data.now" />
        <div class="about">
          <ParentsCard
            :student="data.student"
            :change="change"
            @add="openParent()"
            @edit="openParent"
          />
          <section class="notes">
            <NotesForm
              :draft-key="`student-${studentId}`"
              :saved="data.student.notes"
              placeholder="Goals, allergies, or anything to remember"
              :save="saveNotes"
            />
          </section>
          <AccountCard
            :balance="data.balance"
            :charges="data.charges"
            :payments="data.payments"
            :billing="data.billing"
            :now="data.now"
            @record-payment="dialog = 'payment'"
            @edit-billing="dialog = 'billing'"
          />
        </div>
      </div>

      <EditStudentDialog
        v-if="dialog === 'edit'"
        :student="data.student"
        @close="closeDialog"
        @saved="onSaved"
      />
      <MarkInactiveDialog
        v-else-if="dialog === 'inactive'"
        :student="data.student"
        :booked-count="bookedCount"
        :weekly-count="data.schedules.length"
        :balance-cents="data.balance.balance_cents"
        @close="closeDialog"
        @saved="onSaved"
      />
      <DeleteStudentDialog
        v-else-if="dialog === 'delete'"
        :student="data.student"
        :booked-count="bookedCount"
        @close="closeDialog"
        @saved="emit('close')"
      />
      <LessonForm
        v-else-if="dialog === 'lesson'"
        :students="[data.student]"
        :student-id="studentId"
        :now="data.now"
        :starts-at="nextHour()"
        @close="closeDialog"
        @saved="onSaved"
      />
      <BillingDialog
        v-else-if="dialog === 'billing'"
        :student-id="studentId"
        :student-name="fullName(data.student)"
        :billing="data.billing"
        @close="closeDialog"
        @saved="onSaved"
      />
      <PaymentDialog
        v-else-if="dialog === 'payment'"
        :accounts="[
          toAccount(studentId, {
            student: data.student,
            balance: data.balance,
            usualMethod: data.billing && preferredMethod(data.billing),
          }),
        ]"
        @close="closeDialog"
        @saved="onSaved"
      />
      <ParentDialog
        v-else-if="dialog === 'parent'"
        :student="data.student"
        :parent="parent"
        @close="closeDialog"
        @saved="onSaved"
        @remove="dialog = 'removeParent'"
      />
      <RemoveParentDialog
        v-else-if="dialog === 'removeParent' && parent"
        :student="data.student"
        :parent="parent"
        @close="closeDialog"
        @saved="onSaved"
      />
    </template>
  </main>
</template>

<style scoped>
main {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 16px;
  min-width: 0;
  padding: 16px 20px 20px;
}

.back {
  display: inline-flex;
  align-items: center;
  justify-self: start;
  gap: 4px;
  height: 24px;
  margin: 0 0 -8px -4px;
  color: var(--text-muted);
}

header {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

/* The contact details go next to the name, and the instrument below it */
.who {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: 5px 22px;
  min-width: 0;
}

.name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.contact {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 18px;
  grid-area: 1 / 2;
  min-width: 0;
}

.instrument {
  grid-column: 1 / -1;
  color: var(--text-strong);
  font-size: 15px;
  font-weight: 500;
}

h1 {
  font-size: 20px;
  line-height: 1.3;
  letter-spacing: -0.01em;
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  gap: 8px;
}

.missing {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-strong);
}

.missing svg {
  color: var(--required);
}

.notice {
  padding: 8px 14px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  color: var(--text-strong);
}

.load-error {
  display: grid;
  justify-items: center;
  gap: 12px;
  padding: 48px 20px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

.cards,
.about {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 16px;
}

.notes {
  padding: 12px 14px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg-sidebar);
}

/* On a narrow page, a long history goes last */
.past {
  order: 1;
}

@media (min-width: 1100px) {
  .cards {
    grid-template-rows: auto 1fr;
    grid-template-columns: minmax(0, 1fr) 360px;
    align-items: start;
  }

  .upcoming,
  .past {
    grid-column: 1;
  }

  .about {
    grid-row: 1 / span 2;
    grid-column: 2;
  }
}

@media (max-width: 767px) {
  main {
    gap: 12px;
    padding: 4px 12px 24px;
  }

  .back {
    height: 44px;
  }

  .who {
    display: block;
  }

  .actions {
    width: 100%;
  }

  .actions .button {
    flex: 1;
    justify-content: center;
  }

  .actions .icon-button {
    width: 44px;
    height: 44px;
  }

  .missing {
    min-height: 44px;
  }
}
</style>
