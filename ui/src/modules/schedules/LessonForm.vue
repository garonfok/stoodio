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
import FormDialog from '../../components/FormDialog.vue'
import { toApiTime } from '../../lib/timeZone'
import { useSettings } from '../settings/useSettings'
import { fullName, type Student } from '../students/api'
import { addLesson } from './addLesson'
import { addressRest, addressTitle, shortLink, toAddress, toAddressInput } from './address'
import AddressFields from './AddressFields.vue'
import { listStudentLessons, updateLesson, type Lesson, type LessonChanges } from './api'
import { findPrevious, hasStarted, locationOf, startOf } from './lessons'
import LessonTimeFields from './LessonTimeFields.vue'
import { useLessonTime } from './useLessonTime'

const props = defineProps<{
  /** Who the lesson can be with. If there's only one, there's nothing to choose. */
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

const settings = useSettings()

// The lesson can change while this is open, but the form shouldn't
const editing = props.lesson
const initialStart = editing ? startOf(editing) : (props.startsAt ?? props.now)

const studentId = ref(
  editing?.student_id ?? props.studentId ?? activeStudents.value[0]?.id ?? '',
)
const { date, time, duration, dateError, timeError, readStart } = useLessonTime(
  initialStart,
  editing?.duration_mins ?? settings.default_duration_mins,
  !!editing,
)
const online = ref(editing?.lesson_format === 'online')
const includeFuture = ref(false)

const studentName = computed(() => {
  const student = props.students.find(({ id }) => id === studentId.value)
  return student ? fullName(student) : 'Deleted student'
})

/** Whether it's already decided who the lesson is with. */
const isFixed = !!editing || props.students.length === 1
const title = computed(() => {
  const action = editing ? 'Edit lesson' : 'Add lesson'
  return isFixed ? `${action} with ${studentName.value}` : action
})

// ---------------------------------------------------------------------------
// Link and address. The student's last one is suggested, and can be replaced. The
// first time, it's the studio's address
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
const suggestedAddress = computed(() => {
  const lesson = editing?.address ? editing : previousIn('in_person')
  if (lesson?.address) {
    return {
      address: lesson.address,
      source: describe(lesson),
      reuse: 'Use previous address',
    }
  }
  // Their last address may still be loading
  if (!history.value || !settings.studio_address) return undefined
  return {
    address: settings.studio_address,
    source: "Your studio's address",
    reuse: 'Use studio address',
  }
})

const isChecking = computed(
  () => !history.value && !(online.value ? previousLink.value : suggestedAddress.value),
)

const suggestsLink = computed(() => !!previousLink.value && !typesLink.value)
const suggestsAddress = computed(() => !!suggestedAddress.value && !typesAddress.value)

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
  suggestsAddress.value ? suggestedAddress.value!.address : toAddress(address.value)

// ---------------------------------------------------------------------------
// Saving
// ---------------------------------------------------------------------------

const add = (startsAt: Date) =>
  addLesson({
    studentId: studentId.value,
    startsAt,
    duration: duration.value,
    weekly: includeFuture.value,
    link: online.value ? chosenLink() : null,
    address: online.value ? null : chosenAddress(),
    online: online.value,
  })

async function edit(lesson: Lesson, start: Date) {
  const changes: LessonChanges = {}
  if (start.getTime() !== initialStart.getTime()) {
    changes.scheduled_date = toApiTime(start)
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
    :title="title"
    :submit-label="editing ? 'Save' : 'Add lesson'"
    required-note
    :submit="save"
    @close="$emit('close')"
    @saved="$emit('saved', result)"
  >
    <label v-if="!isFixed" class="field">
      <span class="required">Student</span>
      <select v-model="studentId" required data-autofocus>
        <option v-for="student in activeStudents" :key="student.id" :value="student.id">
          {{ fullName(student) }}
        </option>
      </select>
    </label>

    <LessonTimeFields
      v-model:date="date"
      v-model:time="time"
      v-model:duration="duration"
      :date-error="dateError"
      :time-error="timeError"
    />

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
            {{ addressTitle(suggestedAddress!.address) }}
            <br />
            <span class="muted">{{ addressRest(suggestedAddress!.address) }}</span>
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
        <p v-if="suggestedAddress!.source" class="source">{{ suggestedAddress!.source }}</p>
      </div>
      <div v-else class="address replaceable" role="group" aria-label="Address">
        <p>Address</p>
        <button
          v-if="suggestedAddress"
          type="button"
          class="reuse"
          @click="typesAddress = false"
        >
          {{ suggestedAddress.reuse }}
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
