<script setup lang="ts">
import { computed, nextTick, ref, shallowRef } from 'vue'
import { IconGripVertical, IconPencil, IconPlus } from '@tabler/icons-vue'
import PanelCard from '../../components/PanelCard.vue'
import { DRAG_GAP, useDragOrder } from '../../lib/useDragOrder'
import { fullName, setParentOrder, type Parent, type Student } from './api'
import ContactLinks from './ContactLinks.vue'

const props = defineProps<{
  student: Student
  change: (action: () => Promise<unknown>) => Promise<void>
}>()
defineEmits<{ add: []; edit: [parent: Parent] }>()

/** The new order while it's being saved, so a card doesn't jump back. */
const unsaved = shallowRef<Parent[]>()
const parents = computed(() => unsaved.value ?? props.student.parents)
const canMove = computed(() => parents.value.length > 1)

/** Read out by screen readers. */
const announcement = ref('')

const { drag, start, placeOf, isDragged, styleOf } = useDragOrder(moveParent)

async function moveParent(from: number, to: number) {
  const order = [...parents.value]
  const [moved] = order.splice(from, 1)
  order.splice(to, 0, moved)
  unsaved.value = order
  announcement.value = `${fullName(moved)} is now ${to + 1} of ${order.length}${to ? '' : ', and the primary contact'}`

  await props.change(() =>
    setParentOrder(
      props.student.id,
      order.map(({ id }) => id),
    ),
  )
  // Unless it was moved again in the meantime
  if (unsaved.value === order) unsaved.value = undefined
}

const list = ref<HTMLElement>()

async function onKeydown(event: KeyboardEvent, from: number) {
  const step = { ArrowUp: -1, ArrowDown: 1 }[event.key]
  const to = from + (step ?? 0)
  if (!step || to < 0 || to >= parents.value.length) return
  event.preventDefault()
  void moveParent(from, to)
  // Moving an element can take the focus away from it
  await nextTick()
  list.value?.querySelectorAll<HTMLElement>('[data-drag-grip]')[to].focus()
}
</script>

<template>
  <PanelCard title="Parents">
    <template #actions>
      <button type="button" class="button" @click="$emit('add')">
        <IconPlus :size="14" :stroke="1.75" />
        Add parent
      </button>
    </template>

    <p v-if="!parents.length" class="empty">No parents added.</p>
    <ul v-else ref="list" :style="{ gap: `${DRAG_GAP}px` }">
      <li
        v-for="(parent, index) in parents"
        :key="parent.id"
        data-drag-item
        :class="{ movable: canMove, dragging: drag, dragged: isDragged(index) }"
        :style="styleOf(index)"
        @pointerdown="canMove && start($event, index)"
        @dragstart.prevent
      >
        <button
          v-if="canMove"
          type="button"
          class="grip"
          data-drag-grip
          title="Drag to reorder"
          :aria-label="`Move ${fullName(parent)}, ${index + 1} of ${parents.length}. Drag, or press the up or down arrow key`"
          @keydown="onKeydown($event, index)"
        >
          <IconGripVertical :size="16" :stroke="1.75" />
        </button>
        <div class="parent">
          <div class="name">
            <h3>{{ fullName(parent) }}</h3>
            <span v-if="canMove && placeOf(index) === 0" class="reason">
              Primary contact
            </span>
            <button
              type="button"
              class="icon-button"
              :aria-label="`Edit ${fullName(parent)}`"
              @click="$emit('edit', parent)"
            >
              <IconPencil :size="16" :stroke="1.75" />
            </button>
          </div>
          <ContactLinks :contact="parent" />
          <p v-if="!parent.phone_number && !parent.email" class="none">
            No phone or email
          </p>
        </div>
      </li>
    </ul>
    <p class="visually-hidden" role="status">{{ announcement }}</p>
  </PanelCard>
</template>

<style scoped>
.empty {
  padding: 14px;
}

ul {
  display: grid;
  padding: 14px;
}

li {
  position: relative;
  display: flex;
  gap: 6px;
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--bg);
}

.movable {
  cursor: grab;
  user-select: none;
}

.dragging {
  cursor: grabbing;
  transition: transform 0.15s ease;
}

.dragged {
  z-index: 1;
  border-color: var(--text-muted);
  background: var(--bg-control);
  box-shadow: 0 8px 24px rgb(0 0 0 / 50%);
  transition: none;
}

.grip {
  display: grid;
  flex: none;
  place-items: center;
  width: 24px;
  margin: -10px 0 -10px -6px;
  color: var(--text-muted);
  cursor: inherit;
  /* Otherwise a finger on the grip scrolls the page */
  touch-action: none;
}

.parent {
  display: grid;
  flex: 1;
  justify-items: start;
  gap: 4px;
  min-width: 0;
}

.name {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-height: 24px;
}

h3 {
  min-width: 0;
  font-weight: 500;
  overflow-wrap: anywhere;
}

.name .reason {
  padding-block: 1px;
}

.icon-button {
  flex: none;
  margin: -4px -6px -4px auto;
}

.none {
  color: var(--text-muted);
}

@media (max-width: 767px) {
  ul {
    padding: 10px;
  }

  .parent {
    gap: 0;
  }

  .grip {
    width: 44px;
    margin-left: -12px;
  }

  .icon-button {
    width: 44px;
    height: 44px;
    margin: -8px -8px -8px auto;
  }
}
</style>
