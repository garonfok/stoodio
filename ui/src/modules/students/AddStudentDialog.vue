<script lang="ts">
export interface AddedStudent {
  id: string
  /** What couldn't be saved, if anything. The student was. */
  problem?: string
}
</script>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconX } from '@tabler/icons-vue'
import FormDialog from '../../components/FormDialog.vue'
import { addDays, formatLongWeekday, parseDateInput } from '../../lib/dates'
import { studioNow } from '../../lib/timeZone'
import { saveBilling, toBillingInput } from '../payments/billing'
import BillingFields from '../payments/BillingFields.vue'
import { addLesson } from '../schedules/addLesson'
import { toAddress, toAddressInput } from '../schedules/address'
import AddressFields from '../schedules/AddressFields.vue'
import LessonTimeFields from '../schedules/LessonTimeFields.vue'
import { useLessonTime } from '../schedules/useLessonTime'
import { useSettings } from '../settings/useSettings'
import { addParent, createStudent } from './api'
import ContactFields from './ContactFields.vue'
import { toContact, toContactInput, toStudentFields, toStudentInput } from './forms'
import StudentFields from './StudentFields.vue'

const emit = defineEmits<{ close: []; saved: [added: AddedStudent] }>()

const settings = useSettings()

const student = ref(toStudentInput())

const hasParent = ref(true)
const parents = ref([{ key: 0, contact: toContactInput() }])
const addAnother = () =>
  parents.value.push({
    key: parents.value.at(-1)!.key + 1,
    contact: toContactInput(),
  })

const hasLesson = ref(true)
const nextWeek = addDays(studioNow(), 7)
nextWeek.setHours(16)
const { date, time, duration, dateError, timeError, readStart } = useLessonTime(
  nextWeek,
  settings.default_duration_mins,
)
const weekly = ref(true)
const online = ref(false)
const link = ref('')
const address = ref(toAddressInput(settings.studio_address))

const weeklyLabel = computed(() => {
  const day = parseDateInput(date.value)
  return day ? `Every week, on ${formatLongWeekday(day)}s` : 'Every week'
})

const hasBilling = ref(true)
const billing = ref(toBillingInput(undefined, settings.default_rate_cents))

let added: AddedStudent

async function save() {
  const startsAt = hasLesson.value ? readStart() : undefined
  if (startsAt === null) return false

  const { id } = await createStudent(toStudentFields(student.value))

  // The student is saved now, so a problem with the rest doesn't stop here. Their
  // page shows what's missing, and it can be added there
  const problems: string[] = []
  const attempt = async (what: string, action: () => Promise<unknown>) => {
    try {
      await action()
    } catch (error) {
      problems.push(`${what} (${(error as Error).message})`)
    }
  }
  if (hasParent.value) {
    // One at a time, because the first is the primary contact
    for (const { contact } of parents.value) {
      await attempt(contact.firstName, () => addParent(id, toContact(contact)))
    }
  }
  if (startsAt) {
    await attempt('the first lesson', () =>
      addLesson({
        studentId: id,
        startsAt,
        duration: duration.value,
        weekly: weekly.value,
        online: online.value,
        link: online.value ? link.value.trim() || null : null,
        address: online.value ? null : toAddress(address.value),
      }),
    )
  }
  if (hasBilling.value) await attempt('billing', () => saveBilling(id, billing.value))

  added = { id, problem: problems.join(', ') || undefined }
}
</script>

<template>
  <FormDialog
    title="Add student"
    submit-label="Add student"
    wide
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="emit('saved', added)"
  >
    <p class="intro">Untick anything you don't have yet. You can add it later.</p>

    <div class="columns">
      <div class="column">
        <section>
          <h3>Student</h3>
          <StudentFields v-model="student" />
        </section>

        <section>
          <h3>
            <label class="checkbox"><input v-model="hasParent" type="checkbox" />Parent</label>
          </h3>
          <template v-if="hasParent">
            <template v-for="(parent, index) in parents" :key="parent.key">
              <ContactFields v-model="parent.contact" must-be-reachable>
                <template v-if="parents.length > 1" #end>
                  <button
                    type="button"
                    class="icon-button drop"
                    :aria-label="`Remove ${parent.contact.firstName || 'this parent'}`"
                    @click="parents.splice(index, 1)"
                  >
                    <IconX :size="16" :stroke="1.75" />
                  </button>
                </template>
              </ContactFields>
            </template>
            <button type="button" class="link add" @click="addAnother">
              Add another parent
            </button>
          </template>
        </section>
      </div>

      <div class="column">
        <section>
          <h3>
            <label class="checkbox"
              ><input v-model="hasLesson" type="checkbox" />First lesson</label
            >
          </h3>
          <template v-if="hasLesson">
            <LessonTimeFields
              v-model:date="date"
              v-model:time="time"
              v-model:duration="duration"
              :date-error="dateError"
              :time-error="timeError"
            />
            <fieldset>
              <legend>Occurs</legend>
              <div class="options">
                <label class="radio">
                  <input v-model="weekly" type="radio" :value="false" />
                  Just once
                </label>
                <label class="radio">
                  <input v-model="weekly" type="radio" :value="true" />
                  {{ weeklyLabel }}
                </label>
              </div>
            </fieldset>
            <fieldset>
              <legend>Where</legend>
              <div class="options">
                <label class="radio">
                  <input v-model="online" type="radio" :value="false" />
                  In person
                </label>
                <label class="radio">
                  <input v-model="online" type="radio" :value="true" />
                  Online
                </label>
              </div>
            </fieldset>
            <label v-if="online" class="field">
              Lesson link
              <input v-model="link" type="url" placeholder="https://" />
            </label>
            <AddressFields v-else v-model="address" />
          </template>
        </section>

        <section>
          <h3>
            <label class="checkbox"
              ><input v-model="hasBilling" type="checkbox" />Billing</label
            >
          </h3>
          <BillingFields v-if="hasBilling" v-model="billing" />
        </section>
      </div>
    </div>
  </FormDialog>
</template>

<style scoped>
.intro {
  margin-top: -10px;
  color: var(--text-muted);
}

.columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  align-items: start;
  gap: 28px;
}

.column {
  display: grid;
  gap: 22px;
  min-width: 0;
}

section {
  display: grid;
  gap: 12px;
  min-width: 0;
}

h3 {
  display: flex;
  align-items: center;
  min-height: 20px;
}

.options {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 20px;
}

.add {
  justify-self: start;
  text-decoration-line: underline;
}

.drop {
  margin: 0 -6px 2px -6px;
}

@media (max-width: 767px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
    gap: 22px;
  }

  .checkbox,
  .add {
    min-height: 44px;
  }

  .drop {
    width: 44px;
    height: 44px;
    margin-bottom: 0;
  }
}
</style>
