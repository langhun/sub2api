import { computed, ref, shallowReactive } from 'vue'
import type { AccountTestResult, AccountTestTarget } from './batchTest'

export type ResultFilter = 'all' | 'failed' | '401' | '429'
export type ResultStatus = 'pending' | 'running' | 'success' | 'failed' | 'skipped'
type ResultRow = AccountTestTarget & { status: ResultStatus; result?: AccountTestResult }

export function createBatchResults(targets: readonly AccountTestTarget[]) {
  const runningIds = shallowReactive(new Set<number>())
  const outcomes = shallowReactive(new Map<number, AccountTestResult>())
  const failures = {
    failed: shallowReactive<AccountTestTarget[]>([]),
    '401': shallowReactive<AccountTestTarget[]>([]),
    '429': shallowReactive<AccountTestTarget[]>([])
  }
  const stopped = ref(false)
  const counts = computed(() => ({
    all: targets.length,
    finished: outcomes.size,
    success: outcomes.size - failures.failed.length,
    failed: failures.failed.length,
    skipped: stopped.value ? targets.length - outcomes.size : 0,
    '401': failures['401'].length,
    '429': failures['429'].length
  }))

  function begin(retry: boolean) {
    const queue = retry ? targets.filter(target => outcomes.get(target.id)?.status !== 'success') : targets
    if (retry) {
      for (const target of failures.failed) outcomes.delete(target.id)
    } else {
      outcomes.clear()
    }
    for (const entries of Object.values(failures)) entries.length = 0
    stopped.value = false
    return queue
  }

  function stop() {
    runningIds.clear()
    stopped.value = true
  }

  function markRunning(id: number) {
    runningIds.add(id)
  }

  function markFinished(target: AccountTestTarget, result: AccountTestResult) {
    if (!runningIds.delete(target.id)) return
    outcomes.set(target.id, result)
    if (result.status !== 'failed') return
    failures.failed.push(target)
    if (result.code !== 'other') failures[result.code].push(target)
  }

  function page(filter: ResultFilter, pageNumber: number, pageSize: number): ResultRow[] {
    const source = filter === 'all' ? targets : failures[filter]
    const start = (pageNumber - 1) * pageSize
    const rows: ResultRow[] = []
    // Track only the visible indices so a failure appended on a later page
    // does not invalidate this page.
    for (let index = start; index < start + pageSize; index++) {
      const target = source[index]
      if (!target) break
      const result = outcomes.get(target.id)
      const status = result?.status ?? (runningIds.has(target.id) ? 'running' : stopped.value ? 'skipped' : 'pending')
      rows.push({ ...target, status, result })
    }
    return rows
  }

  return { counts, begin, stop, markRunning, markFinished, page }
}
