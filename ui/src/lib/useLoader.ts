import { ref, shallowRef } from 'vue'
import { useAutoRefresh } from './useAutoRefresh'

/**
 * Loads a page's data, then keeps it up to date. See useAutoRefresh. If the page
 * can show different things, isCurrent says whether the data is for the right one.
 */
export function useLoader<T>(
  fetchData: () => Promise<T>,
  isCurrent: (data: T) => boolean = () => true,
) {
  const data = shallowRef<T>()
  const failed = ref(false)
  const saving = ref(false)
  const actionError = ref('')
  let latest = 0

  async function load() {
    const request = ++latest
    try {
      const result = await fetchData()
      // A newer request may have finished first
      if (request !== latest) return
      data.value = result
      failed.value = false
    } catch (error) {
      console.error(error)
      // If only a refresh failed, keep showing what's already there
      if (request === latest) failed.value = !data.value || !isCurrent(data.value)
    }
  }

  /** Makes a change and then reloads, because one change can affect a lot. */
  async function change(action: () => Promise<unknown>) {
    saving.value = true
    actionError.value = ''
    try {
      await action()
    } catch (error) {
      actionError.value = `That didn't work: ${(error as Error).message}`
    }
    await load()
    saving.value = false
  }

  useAutoRefresh(load)

  return { data, failed, saving, actionError, load, change }
}
