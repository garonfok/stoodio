import { ref } from 'vue'

/** The space between the items, in pixels. */
export const DRAG_GAP = 8

/**
 * Lets the items of a vertical list be dragged into another order. Every item
 * needs data-drag-item, and its grip needs data-drag-grip.
 */
export function useDragOrder(onMove: (from: number, to: number) => void) {
  const drag = ref<{ from: number; to: number; dy: number; step: number }>()

  function start(event: PointerEvent, from: number) {
    const target = event.target as Element
    const isGrip = !!target.closest('[data-drag-grip]')
    // A finger on an item scrolls the page, so touch only drags by the grip.
    // Links and buttons still work as usual
    const canDrag =
      isGrip || (event.pointerType === 'mouse' && !target.closest('a, button'))
    if (event.button !== 0 || !canDrag) return

    const item = event.currentTarget as HTMLElement
    const items = [...item.parentElement!.querySelectorAll('[data-drag-item]')]
    const boxes = items.map((element) => element.getBoundingClientRect())
    const own = boxes[from]
    const startY = event.clientY

    function move({ pointerId, clientY }: PointerEvent) {
      if (pointerId !== event.pointerId) return
      // Otherwise a click would count as a drag
      if (!drag.value && Math.abs(clientY - startY) < 4) return
      const dy = Math.min(
        Math.max(clientY - startY, boxes[0].top - own.top),
        boxes[boxes.length - 1].bottom - own.bottom,
      )
      const middleOf = (index: number) => boxes[index].top + boxes[index].height / 2
      let to = from
      while (to > 0 && own.top + dy < middleOf(to - 1)) to--
      while (to < boxes.length - 1 && own.bottom + dy > middleOf(to + 1)) to++
      drag.value = { from, to, dy, step: own.height + DRAG_GAP }
    }

    function stop({ pointerId, type }: PointerEvent) {
      if (pointerId !== event.pointerId) return
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', stop)
      window.removeEventListener('pointercancel', stop)
      const to = drag.value?.to
      drag.value = undefined
      if (type === 'pointerup' && to !== undefined && to !== from) onMove(from, to)
    }

    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', stop)
    window.addEventListener('pointercancel', stop)
  }

  /** Where an item would be if it were dropped now. */
  function placeOf(index: number) {
    if (!drag.value) return index
    const { from, to } = drag.value
    if (index === from) return to
    if (index > from && index <= to) return index - 1
    if (index < from && index >= to) return index + 1
    return index
  }

  const isDragged = (index: number) => drag.value?.from === index

  function styleOf(index: number) {
    if (!drag.value) return undefined
    const { dy, step } = drag.value
    const y = isDragged(index) ? dy : (placeOf(index) - index) * step
    return { transform: `translateY(${y}px)` }
  }

  return { drag, start, placeOf, isDragged, styleOf }
}
