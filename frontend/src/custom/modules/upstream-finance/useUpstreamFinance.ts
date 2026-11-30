import { computed, shallowRef, watch, type Ref } from 'vue'
import type { AccountListItem } from '@/types'
import { getUpstreamBalance, getUpstreamBalances, getUpstreamRate, type NewAPIRateObservation, type UpstreamBalanceResponse } from './api'

interface Entry {
  result: Ref<UpstreamBalanceResponse | null>
  loading: Ref<boolean>
  failed: Ref<boolean>
  provider: Ref<string | null>
  rate: Ref<NewAPIRateObservation | null>
  rateLoading: Ref<boolean>
  pending?: Promise<void>
  loadedAt: number
}
// Page-session memory only. Both cells observe the same refresh; never persist
// upstream finance responses in browser storage.
const entries = new Map<string, Entry>()
const ttl = 300_000
const failureTTL = 15_000
const batchSize = 8
interface BalanceRequest {
  id: number
  promise: Promise<UpstreamBalanceResponse>
  resolve: (result: UpstreamBalanceResponse) => void
  reject: (error: unknown) => void
}
const queued = new Map<string, BalanceRequest>()
let draining = false

function queueBalance(key: string, id: number): Promise<UpstreamBalanceResponse> {
  const existing = queued.get(key)
  if (existing) return existing.promise
  if (queued.size === 0 && !draining) queueMicrotask(() => void flushBalanceQueue())
  let resolve!: BalanceRequest['resolve']
  let reject!: BalanceRequest['reject']
  const promise = new Promise<UpstreamBalanceResponse>((onResult, onError) => {
    resolve = onResult
    reject = onError
  })
  const pending = { id, promise, resolve, reject }
  queued.set(key, pending)
  return pending.promise
}

async function flushBalanceQueue() {
  draining = true
  while (queued.size > 0) {
    const batch = [...queued.entries()].slice(0, batchSize)
    try {
      const items = await getUpstreamBalances([...new Set(batch.map(([, request]) => request.id))])
      const results = new Map(items.map(item => [item.account_id, item]))
      for (const [, request] of batch) {
        const result = results.get(request.id)
        if (result) request.resolve(result)
        else request.reject(new Error('Missing balance result'))
      }
    } catch (error) {
      for (const [, request] of batch) request.reject(error)
    } finally {
      for (const [key] of batch) queued.delete(key)
    }
  }
  draining = false
}

export function useUpstreamFinance(account: () => AccountListItem) {
  const eligible = computed(() => account().type === 'apikey' && !account().parent_account_id)
  const entry = shallowRef<Entry | null>(null)
  const canLoadRate = computed(() => {
    const target = entry.value
    return eligible.value && !!target && target.provider.value !== 'sub2api'
      && target.result.value?.upstream !== 'unsupported'
  })

  async function load(force = false) {
    const target = entry.value
    if (!eligible.value || !target) return
    if (target.pending) return target.pending
    if (!force && target.loadedAt && Date.now() - target.loadedAt < (target.failed.value ? failureTTL : ttl)) return
    const { id, updated_at } = account()
    target.loading.value = true
    target.pending = (async () => {
      try {
        const result = await (force ? getUpstreamBalance(id, true) : queueBalance(`${id}:${updated_at}`, id))
        target.result.value = result
        if (result.upstream === 'newapi') target.provider.value = 'newapi'
        else if (result.upstream === 'sub2api' && (result.status === 'ok'
          || (result.status === 'unavailable' && result.source))) target.provider.value = 'sub2api'
        target.failed.value = result.status === 'failed'
      } catch {
        target.result.value = null
        target.failed.value = true
      } finally {
        target.loadedAt = Date.now()
        target.loading.value = false
        target.pending = undefined
      }
    })()
    return target.pending
  }

  async function loadRate() {
    const target = entry.value
    if (!canLoadRate.value || !target || target.rateLoading.value) return
    target.rateLoading.value = true
    try {
      target.rate.value = await getUpstreamRate(account().id)
    } catch {
      target.rate.value = { status: 'unavailable', reason: 'request_failed' }
    } finally {
      target.rateLoading.value = false
    }
  }

  watch(() => [account().id, account().updated_at, eligible.value] as const, () => {
    if (!eligible.value) { entry.value = null; return }
    const key = `${account().id}:${account().updated_at}`
    let target = entries.get(key)
    if (!target) {
      if (entries.size >= 256) entries.delete(entries.keys().next().value!)
      target = {
        result: shallowRef(null), loading: shallowRef(false), failed: shallowRef(false),
        provider: shallowRef(null), rate: shallowRef(null), rateLoading: shallowRef(false), loadedAt: 0
      }
      entries.set(key, target)
    }
    entry.value = target
    void load()
  }, { immediate: true })

  return {
    eligible,
    canLoadRate,
    result: computed(() => entry.value?.result.value ?? null),
    loading: computed(() => entry.value?.loading.value ?? false),
    failed: computed(() => entry.value?.failed.value ?? false),
    provider: computed(() => entry.value?.provider.value ?? null),
    rate: computed(() => entry.value?.rate.value ?? null),
    rateLoading: computed(() => entry.value?.rateLoading.value ?? false),
    load,
    loadRate
  }
}
