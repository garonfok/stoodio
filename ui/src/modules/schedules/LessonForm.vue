<script lang="ts">
export interface SavedLesson {
  studentId: string
  startsAt: Date
  /** Missing if it was saved but couldn't be loaded. */
  lessonId?: number
}
</script>

<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { IconMapPin, IconVideo } from '@tabler/icons-vue'
import DateField from '../../components/DateField.vue'
import FormDialog from '../../components/FormDialog.vue'
import { parseDateInput, toDateInput, toTimeInput } from '../../lib/dates'
import { fullName, type Student } from '../students/api'
import { addressRest, addressTitle, shortLink, toAddress, toAddressInput } from './address'
import AddressFields from './AddressFields.vue'
import {
  createLesson,
  createSchedule,
  listStudentLessons,
  updateLesson,
  type DayOfWeek,
  type Lesson,
  type LessonChanges,
} from './api'
import { findPrevious, hasStarted, locationOf, startOf } from './lessons'

const props = defineProps<{
  students: Student[]
  now: Date
  /** The lesson to edit. Leave it out to add one. */
  lesson?: Lesson
  /** Where to start when adding a lesson. */
  startsAt?: Date
  studentId?: string
}>()
defineEmits<{ close: []; saved: [lesson: SavedLesson] }>()

const activeStudents = computed(() =>
  props.students.filter((student) => student.is_active),
)

// The lesson can change while this is open, but the form shouldn't
const editing = props.lesson
const initialStart = editing ? startOf(editing) : (props.startsAt ?? props.now)

const studentId = ref(
  editing?.student_id ?? props.studentId ?? activeStudents.value[0]?.id ?? '',
)
const date = ref(toDateInput(initialStart))
const time = ref(toTimeInput(initialStart))
const duration = ref(editing?.duration_mins ?? 60)
const online = ref(editing?.lesson_format === 'online')
const includeFuture = ref(false)

const studentName = computed(() => {
  const student = props.students.find(({ id }) => id === studentId.value)
  return student ? fullName(student) : 'Deleted student'
})

// ---------------------------------------------------------------------------
// Link and address. The student's last one is suggested, and can be replaced
// ---------------------------------------------------------------------------

const link = ref('')
const address = ref(toAddressInput(null))
const typesLink = ref(false)
const typesAddress = ref(false)

/** The student's lessons, or undefined until they've loaded. */
const history = shallowRef<Lesson[]>()

watch(
  studentId,
  async (id) => {
    history.value = undefined
    typesLink.value = false
    typesAddress.value = false
    let lessons: Lesson[] = []
    try {
      if (id) lessons = await listStudentLessons(id)
    } catch (error) {
      // Then there's nothing to suggest
      console.error(error)
    }
    if (id !== studentId.value) return
    history.value = lessons
    if (!editing) {
      const last = findPrevious(lessons, props.now, (l) => !!locationOf(l))
      online.value = last?.lesson_format === 'online'
    }
  },
  { immediate: true },
)

const previousIn = (format: Lesson['lesson_format']) =>
  findPrevious(
    history.value ?? [],
    props.now,
    (l) => l.lesson_format === format && !!locationOf(l),
  )

function describe(lesson: Lesson) {
  if (lesson === editing) return ''
  const when = hasStarted(lesson, props.now) ? 'last' : 'next'
  const format = lesson.lesson_format === 'online' ? 'online' : 'in-person'
  return `From ${studentName.value.split(' ')[0]}'s ${when} ${format} lesson`
}

const previousLink = computed(() => {
  const lesson = editing?.online_link ? editing : previousIn('online')
  return lesson?.online_link
    ? { link: lesson.online_link, source: describe(lesson) }
    : undefined
})
const previousAddress = computed(() => {
  const lesson = editing?.address ? editing : previousIn('in_person')
  return lesson?.address
    ? { address: lesson.address, source: describe(lesson) }
    : undefined
})

const isChecking = computed(
  () => !history.value && !(online.value ? previousLink.value : previousAddress.value),
)

const suggestsLink = computed(() => !!previousLink.value && !typesLink.value)
const suggestsAddress = computed(() => !!previousAddress.value && !typesAddress.value)

function changeLink() {
  // The lesson's own link is probably being corrected, not replaced
  if (!link.value) link.value = editing?.online_link ?? ''
  typesLink.value = true
}

function changeAddress() {
  if (!address.value.line_1) address.value = toAddressInput(editing?.address ?? null)
  typesAddress.value = true
}

const chosenLink = () =>
  suggestsLink.value ? previousLink.value!.link : link.value.trim() || null
const chosenAddress = () =>
  suggestsAddress.value ? previousAddress.value!.address : toAddress(address.value)

// ---------------------------------------------------------------------------
// Saving
// ---------------------------------------------------------------------------

const dateError = ref('')
const timeError = ref('')
watch([date, time], () => {
  dateError.value = ''
  timeError.value = ''
})

const DAY_KEYS: DayOfWeek[] = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat']

/** When the lesson starts, or null if the date or time isn't allowed. */
function readStart() {
  const day = parseDateInput(date.value)
  if (!day) {
    dateError.value = 'Enter a date as YYYY/MM/DD, like 2027/01/06.'
    return null
  }
  const [hours, minutes] = time.value.split(':').map(Number)
  day.setHours(hours, minutes)
  const isMoved = !editing || day.getTime() !== initialStart.getTime()
  if (isMoved && day <= new Date()) {
    timeError.value = "Choose a time that hasn't passed. Lessons are added in advance."
    return null
  }
  return day
}

async function add(start: Date) {
  const common = {
    student_id: studentId.value,
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    duration_mins: duration.value,
    lesson_format: online.value ? 'online' : 'in_person',
  } as const
  const newLink = online.value ? chosenLink() : null
  const newAddress = online.value ? null : chosenAddress()

  if (!includeFuture.value) {
    return createLesson({
      ...common,
      scheduled_date: start.toISOString(),
      online_link: newLink,
      address: newAddress,
    })
  }

  const schedule = await createSchedule({
    ...common,
    day_of_week: DAY_KEYS[start.getDay()],
    start_time: time.value,
    starts_on: toDateInput(start).replaceAll('/', '-'),
    default_online_link: newLink,
    default_address: newAddress,
  })
  // It's saved now, so a problem here shouldn't look like it wasn't
  const lessons = await listStudentLessons(studentId.value).catch((): Lesson[] => [])
  // The list is newest first, so the last one is the schedule's first lesson
  return lessons.filter((l) => l.schedule_id === schedule.id).at(-1)
}

async function edit(lesson: Lesson, start: Date) {
  const changes: LessonChanges = {}
  if (start.getTime() !== initialStart.getTime()) {
    changes.scheduled_date = start.toISOString()
  }
  if (duration.value !== lesson.duration_mins) changes.duration_mins = duration.value
  if (online.value !== (lesson.lesson_format === 'online')) {
    changes.lesson_format = online.value ? 'online' : 'in_person'
  }
  if (online.value) {
    const newLink = chosenLink()
    if (newLink && newLink !== lesson.online_link) changes.online_link = newLink
  } else {
    const newAddress = chosenAddress()
    if (JSON.stringify(newAddress) !== JSON.stringify(lesson.address)) {
      changes.address = newAddress
    }
  }

  if (!Object.keys(changes).length) return lesson
  if (includeFuture.value) changes.include_future = true
  return updateLesson(lesson.id, changes)
}

let result: SavedLesson

async function save() {
  const startsAt = readStart()
  if (!startsAt) return false
  const lesson = await (editing ? edit(editing, startsAt) : add(startsAt))
  result = { studentId: studentId.value, startsAt, lessonId: lesson?.id }
}
</script>

<template>
  <FormDialog
    :title="editing ? `Edit lesson with ${studentName}` : 'Add lesson'"
    :submit-label="editing ? 'Save' : 'Add lesson'"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved', result)"
  >
    <label v-if="!editing" class="field">
      <span class="required">Student</span>
      <select v-model="studentId" required data-autofocus>
        <option v-for="student in activeStudents" :key="student.id" :value="student.id">
          {{ fullName(student) }}
        </option>
      </select>
    </label>

    <DateField v-model="date" label="Date" :error="dateError" />

    <div class="halves">
      <label class="field">
        <span class="required">Starts at</span>
        <input v-model="time" type="time" required />
      </label>
      <label class="field">
        <span class="required">Length</span>
        <span class="length">
          <input
            v-model.number="duration"
            type="number"
            inputmode="numeric"
            min="1"
            required
          />
          <span>min</span>
        </span>
      </label>
    </div>
    <p v-if="timeError" class="error" role="alert">{{ timeError }}</p>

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

    <p v-if="isChecking" class="muted" role="status">Checking their last lesson…</p>

    <template v-else-if="online">
      <div v-if="suggestsLink" class="field">
        Lesson link
        <div class="suggestion">
          <IconVideo :size="16" :stroke="1.75" />
          <p>{{ shortLink(previousLink!.link) }}</p>
          <button
            type="button"
            class="button button-outline"
            aria-label="Change link"
            @click="changeLink"
          >
            Change
          </button>
        </div>
        <p v-if="previousLink!.source" class="source">{{ previousLink!.source }}</p>
      </div>
      <div v-else class="replaceable">
        <label class="field">
          Lesson link
          <input v-model="link" type="url" placeholder="https://" />
        </label>
        <button v-if="previousLink" type="button" class="reuse" @click="typesLink = false">
          Use previous link
        </button>
      </div>
    </template>

    <template v-else>
      <div v-if="suggestsAddress" class="field">
        Address
        <div class="suggestion">
          <IconMapPin :size="16" :stroke="1.75" />
          <p>
            {{ addressTitle(previousAddress!.address) }}
            <br />
            <span class="muted">{{ addressRest(previousAddress!.address) }}</span>
          </p>
          <button
            type="button"
            class="button button-outline"
            aria-label="Change address"
            @click="changeAddress"
          >
            Change
          </button>
        </div>
        <p v-if="previousAddress!.source" class="source">{{ previousAddress!.source }}</p>
      </div>
      <div v-else class="address replaceable" role="group" aria-label="Address">
        <p>Address</p>
        <button
          v-if="previousAddress"
          type="button"
          class="reuse"
          @click="typesAddress = false"
        >
          Use previous address
        </button>
        <AddressFields v-model="address" />
      </div>
    </template>

    <div v-if="!editing || editing.schedule_id !== null" class="scope">
      <fieldset>
        <legend>{{ editing ? 'Change' : 'Occurs' }}</legend>
        <label class="radio">
          <input v-model="includeFuture" type="radio" :value="false" />
          {{ editing ? 'Just this lesson' : 'Just once' }}
        </label>
        <label class="radio">
          <input v-model="includeFuture" type="radio" :value="true" />
          {{ editing ? 'This and future lessons' : 'Every week' }}
        </label>
      </fieldset>
    </div>
  </FormDialog>
</template>

<style scoped>
.halves {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.length {
  position: relative;
}

.length input {
  padding-right: 44px;
}

.length span {
  position: absolute;
  top: 50%;
  right: 12px;
  color: var(--text-muted);
  pointer-events: none;
  transform: translateY(-50%);
}

.error {
  margin-top: -8px;
  color: var(--text-strong);
  font-size: 12px;
}

.options {
  display: flex;
  gap: 20px;
}

.muted,
.source {
  color: var(--text-muted);
}

.source {
  font-size: 12px;
}

.suggestion {
  display: grid;
  grid-template-columns: 16px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  padding: 8px 8px 8px 12px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: var(--bg);
  color: var(--text-strong);
  overflow-wrap: anywhere;
}

.suggestion svg {
  color: var(--text-muted);
}

.replaceable {
  position: relative;
}

.address {
  display: grid;
  gap: 12px;
}

.address > p {
  margin-bottom: -6px;
}

.address :deep(.field) {
  font-size: 12px;
}

.reuse {
  position: absolute;
  top: -2px;
  right: 0;
  height: 24px;
  color: var(--text-strong);
  font-size: 12px;
  text-decoration: underline;
  text-decoration-color: #7a7a7a;
  text-underline-offset: 3px;
}

.scope {
  padding-top: 12px;
  border-top: 1px solid var(--border);
}

@media (max-width: 767px) {
  .reuse {
    top: -12px;
    height: 44px;
  }
}
</style>
