import { computed, shallowRef, watch, type Ref } from 'vue'
import type { AccountListItem } from '@/types'
import { getUpstreamBalance, type UpstreamBalanceResponse } from './api'

interface Entry {
  result: Ref<UpstreamBalanceResponse | null>
  loading: Ref<boolean>
  failed: Ref<boolean>
  provider: Ref<string | null>
  pending?: Promise<void>
  loadedAt: number
}
// Page-session memory only. Both cells observe the same refresh; never persist
// upstream finance responses in browser storage.
const entries = new Map<string, Entry>()
const ttl = 120_000

export function useUpstreamFinance(account: () => AccountListItem) {
  const eligible = computed(() => account().type === 'apikey' && !account().parent_account_id)
  const entry = shallowRef<Entry | null>(null)

  async function load(force = false) {
    const target = entry.value
    if (!eligible.value || !target) return
    if (target.pending) return target.pending
    if (!force && target.loadedAt && Date.now() - target.loadedAt < ttl) return
    const id = account().id
    target.loading.value = true
    target.pending = (async () => {
      try {
        const result = await getUpstreamBalance(id, force)
        target.result.value = result
        if (result.upstream === 'newapi' && result.newapi_rate) target.provider.value = 'newapi'
        else if (result.upstream === 'sub2api' && result.status !== 'failed') target.provider.value = 'sub2api'
        target.failed.value = result.status === 'failed' && !result.newapi_rate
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

  watch(() => [account().id, account().updated_at, eligible.value] as const, () => {
    if (!eligible.value) { entry.value = null; return }
    const key = `${account().id}:${account().updated_at}`
    let target = entries.get(key)
    if (!target) {
      if (entries.size >= 256) entries.delete(entries.keys().next().value!)
      target = { result: shallowRef(null), loading: shallowRef(false), failed: shallowRef(false), provider: shallowRef(null), loadedAt: 0 }
      entries.set(key, target)
    }
    entry.value = target
    void load()
  }, { immediate: true })

  return {
    eligible,
    result: computed(() => entry.value?.result.value ?? null),
    loading: computed(() => entry.value?.loading.value ?? false),
    failed: computed(() => entry.value?.failed.value ?? false),
    provider: computed(() => entry.value?.provider.value ?? null),
    load
  }
}
