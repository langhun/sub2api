import { computed, ref, shallowReactive } from 'vue'
import { accountTestErrorCodes, type AccountTestErrorCode, type AccountTestResult, type AccountTestTarget } from './batchTest'

export type ResultFilter = 'all' | 'success' | 'failed' | 'skipped' | AccountTestErrorCode
export type ResultStatus = 'pending' | 'reading' | 'ready' | 'running' | 'success' | 'failed' | 'skipped'
type ResultRow = AccountTestTarget & { status: ResultStatus; model?: string; result?: AccountTestResult }

export function createBatchResults(targets: readonly AccountTestTarget[]) {
  const active = shallowReactive(new Map<number, { status: 'reading' | 'ready' | 'running'; model?: string }>())
  const outcomes = shallowReactive(new Map<number, AccountTestResult>())
  const indexedFilters = ['success', 'failed', ...accountTestErrorCodes] as const
  const indexed = Object.fromEntries(indexedFilters.map(filter => [filter, shallowReactive<AccountTestTarget[]>([])])) as
    Record<typeof indexedFilters[number], AccountTestTarget[]>
  const stopped = ref(false)
  const skipped = computed(() => stopped.value ? targets.filter(target => !outcomes.has(target.id)) : [])
  const counts = computed(() => {
    const filters = Object.fromEntries(indexedFilters.map(filter => [filter, indexed[filter].length])) as
      Record<typeof indexedFilters[number], number>
    return { ...filters, all: targets.length, finished: outcomes.size, skipped: skipped.value.length }
  })

  function begin(retry: boolean) {
    const queue = retry ? targets.filter(target => outcomes.get(target.id)?.status !== 'success') : targets
    active.clear()
    if (retry) {
      for (const target of indexed.failed) outcomes.delete(target.id)
    } else {
      outcomes.clear()
      indexed.success.length = 0
    }
    indexed.failed.length = 0
    for (const code of accountTestErrorCodes) indexed[code].length = 0
    stopped.value = false
    return queue
  }

  function stop() {
    stopped.value = true
  }

  function markReading(id: number) {
    active.set(id, { status: 'reading' })
  }

  function markReady(id: number, model: string) {
    active.set(id, { status: 'ready', model })
  }

  function markTesting(id: number, model: string) {
    active.set(id, { status: 'running', model })
  }

  function markFinished(target: AccountTestTarget, result: AccountTestResult) {
    if (stopped.value || !active.delete(target.id)) return
    outcomes.set(target.id, result)
    indexed[result.status].push(target)
    if (result.status === 'failed') indexed[result.code].push(target)
  }

  function page(filter: ResultFilter, pageNumber: number, pageSize: number): ResultRow[] {
    const source = filter === 'all' ? targets : filter === 'skipped' ? skipped.value : indexed[filter]
    const start = (pageNumber - 1) * pageSize
    const rows: ResultRow[] = []
    // Track the visible indices so results appended to a later page do not invalidate this view.
    for (let index = start; index < start + pageSize; index++) {
      const target = source[index]
      if (!target) break
      const result = outcomes.get(target.id)
      const current = active.get(target.id)
      const status = result?.status ?? (stopped.value ? 'skipped' : current?.status ?? 'pending')
      rows.push({ ...target, status, model: result?.model || current?.model, result })
    }
    return rows
  }

  return { counts, begin, stop, markReading, markReady, markTesting, markFinished, page }
}
