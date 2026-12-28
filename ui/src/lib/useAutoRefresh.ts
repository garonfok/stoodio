import { onMounted, onUnmounted } from 'vue'

const REFRESH_MS = 60_000

/** Loads when the page opens, every minute, and when its tab is shown again. */
export function useAutoRefresh(load: () => Promise<void>) {
  const refreshIfVisible = () => {
    if (!document.hidden) void load()
  }
  let timer: number | undefined
  onMounted(() => {
    void load()
    timer = window.setInterval(refreshIfVisible, REFRESH_MS)
    document.addEventListener('visibilitychange', refreshIfVisible)
  })
  onUnmounted(() => {
    window.clearInterval(timer)
    document.removeEventListener('visibilitychange', refreshIfVisible)
  })
}
