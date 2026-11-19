import { onBeforeUnmount, onMounted, ref } from 'vue'

interface RefreshOptions<Tab> {
  activeTab: () => Tab
  loadDimensions: (signal: AbortSignal, isCurrent: () => boolean) => Promise<void>
  loadMetrics: (signal: AbortSignal, isCurrent: () => boolean) => Promise<void>
  loadTab: (tab: Tab, signal: AbortSignal, isCurrent: () => boolean) => Promise<void>
  refreshIntervalMs: () => number
  onError: (error: unknown, detail: boolean) => void
}

function isCanceled(error: unknown) {
  const e = error as { name?: string; code?: string } | null
  return e?.name === 'AbortError' || e?.name === 'CanceledError' || e?.code === 'ERR_CANCELED'
}

export function useChannelStatusRefresh<Tab>(options: RefreshOptions<Tab>) {
  const loading = ref(false)
  const refreshing = ref(false)
  const tabLoading = ref(false)
  let current: AbortController | undefined
  let detail: { tab: Tab; controller: AbortController; done: Promise<void> } | undefined
  let timer: number | undefined

  function cancelDetail() {
    detail?.controller.abort()
    detail = undefined
    tabLoading.value = false
  }

  function loadTab() {
    const tab = options.activeTab()
    if (detail?.tab === tab) return detail.done
    cancelDetail()
    const controller = new AbortController()
    const isCurrent = () => detail?.controller === controller && options.activeTab() === tab
    tabLoading.value = true
    const done = options.loadTab(tab, controller.signal, isCurrent).then(
      () => {
        if (isCurrent()) tabLoading.value = false
      },
      (error: unknown) => {
        if (!isCurrent()) return
        detail = undefined
        tabLoading.value = false
        if (!isCanceled(error)) options.onError(error, true)
      },
    )
    detail = { tab, controller, done }
    return done
  }

  function scheduleAutoRefresh() {
    window.clearInterval(timer)
    timer = window.setInterval(() => {
      if (!document.hidden && !loading.value && !refreshing.value && !tabLoading.value) {
        void reload()
      }
    }, options.refreshIntervalMs())
  }

  async function reload(silent = true, includeDimensions = true) {
    current?.abort()
    cancelDetail()
    const controller = new AbortController()
    current = controller
    const isCurrent = () => current === controller && !controller.signal.aborted
    refreshing.value = true
    if (!silent) loading.value = true
    try {
      await Promise.all([
        includeDimensions ? options.loadDimensions(controller.signal, isCurrent) : undefined,
        (async () => {
          await options.loadMetrics(controller.signal, isCurrent)
          if (!isCurrent()) return
          scheduleAutoRefresh()
          await loadTab()
        })(),
      ])
    } catch (error) {
      if (isCurrent() && !isCanceled(error)) options.onError(error, false)
    } finally {
      if (isCurrent()) {
        loading.value = false
        refreshing.value = false
      }
    }
  }

  onMounted(() => void reload(false))
  onBeforeUnmount(() => {
    current?.abort()
    cancelDetail()
    window.clearInterval(timer)
  })

  return { loading, refreshing, tabLoading, reload, loadTab }
}
