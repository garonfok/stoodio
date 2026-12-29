import { computed, ref, watch, type Ref } from 'vue'

const isSame = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)

/** Saved values as they're being edited. */
export function useDraft<T>(readSaved: () => T) {
  const draft = ref(readSaved()) as Ref<T>
  const isChanged = computed(() => !isSame(draft.value, readSaved()))
  const reset = () => (draft.value = readSaved())

  // They can also be changed on another device while this is open
  watch(readSaved, (_, previous) => {
    if (isSame(draft.value, previous)) reset()
  })
  return { draft, isChanged, reset }
}
