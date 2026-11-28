import { onUnmounted, ref, type Ref } from 'vue'
import { useIntervalFn } from '@vueuse/core'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { Account } from '@/types'
import {
  getUpstreamBillingProbeSettings,
  getUpstreamBillingRates,
  probeUpstreamBilling,
  probeUpstreamBillingBatch,
  type UpstreamBillingProbeSnapshot,
  type UpstreamBillingRatesResponse
} from './api'

export interface UpstreamBillingProbePageContext {
  page: number
  pageSize: number
  total: number
  sortBy: string
  sortOrder: string
  filters: Record<string, string>
}

export interface UpstreamBillingProbeControllerOptions {
  getAccounts: () => Account[]
  setAccounts: (accounts: Account[]) => void
  getPageContext: () => UpstreamBillingProbePageContext
  canRefreshRates: () => boolean
  syncListDerivedParams: () => void
  reloadWithoutTodayStats: () => Promise<void>
  syncAccountRefs: (account: Account) => void
  patchAccountInList: (account: Account) => void
  showError: (message: string) => void
  showSuccess: (message: string) => void
  translate: (key: string, params?: Record<string, unknown>) => string
}

export function areUpstreamBillingAccountIDsInSameOrder(left: number[], right: number[]): boolean {
  return left.length === right.length && left.every((id, index) => id === right[index])
}

export function useUpstreamBillingProbeController(options: UpstreamBillingProbeControllerOptions) {
  const probingAccountIDs = ref(new Set<number>())
  const globallyEnabled = ref<boolean | undefined>(undefined)
  const now = ref(Date.now())
  const refreshingRates = ref(false)
  let ratesETag: string | null = null
  let rateAbortController: AbortController | null = null

  const resetRateCache = () => {
    ratesETag = null
  }

  const loadGlobalState = async () => {
    try {
      const settings = await getUpstreamBillingProbeSettings()
      globallyEnabled.value = settings.enabled
    } catch (error) {
      console.error('Failed to load upstream billing probe settings:', error)
    }
  }

  const pageContextKey = (context: UpstreamBillingProbePageContext) => JSON.stringify(context)

  const applyRateSnapshots = async (result: UpstreamBillingRatesResponse) => {
    const context = options.getPageContext()
    const nextIDs = result.items.map(item => item.account_id)
    const currentIDs = options.getAccounts().map(account => account.id)

    // A compact rate response cannot reconstruct rows that crossed a page boundary.
    if (result.total !== context.total || !areUpstreamBillingAccountIDsInSameOrder(nextIDs, currentIDs)) {
      try {
        await options.reloadWithoutTodayStats()
      } catch (error) {
        console.error('Failed to reconcile upstream billing sort:', error)
      }
      return
    }

    const itemsByID = new Map(result.items.map(item => [item.account_id, item]))
    let changed = false
    const nextAccounts = options.getAccounts().map(account => {
      const item = itemsByID.get(account.id)
      if (!item) return account
      const nextSnapshot = item.snapshot ?? null
      const previousSnapshot = account.extra?.upstream_billing_probe ?? null
      if (JSON.stringify(previousSnapshot) === JSON.stringify(nextSnapshot)) return account

      const nextExtra = { ...(account.extra ?? {}) }
      if (nextSnapshot) nextExtra.upstream_billing_probe = nextSnapshot
      else delete nextExtra.upstream_billing_probe
      const nextAccount = {
        ...account,
        ...(typeof nextSnapshot?.synced_rate_multiplier === 'number'
          ? { rate_multiplier: nextSnapshot.synced_rate_multiplier }
          : {}),
        extra: nextExtra
      }
      options.syncAccountRefs(nextAccount)
      changed = true
      return nextAccount
    })

    if (changed) {
      options.setAccounts(nextAccounts)
      now.value = Date.now()
    }
  }

  const refreshRates = async (force = false) => {
    if (refreshingRates.value || !options.canRefreshRates()) return
    const controller = new AbortController()
    rateAbortController = controller
    refreshingRates.value = true
    try {
      options.syncListDerivedParams()
      const context = options.getPageContext()
      const requestContextKey = pageContextKey(context)
      const result = await getUpstreamBillingRates(
        context.page,
        context.pageSize,
        context.filters,
        { etag: force ? null : ratesETag, signal: controller.signal }
      )
      if (pageContextKey(options.getPageContext()) !== requestContextKey) return
      if (result.etag) ratesETag = result.etag
      if (!result.notModified && result.data) await applyRateSnapshots(result.data)
    } catch (error) {
      const refreshError = error as { name?: string; code?: string }
      if (refreshError.name !== 'AbortError' && refreshError.name !== 'CanceledError' && refreshError.code !== 'ERR_CANCELED') {
        console.error('Failed to refresh upstream billing rates:', error)
      }
    } finally {
      if (rateAbortController === controller) rateAbortController = null
      refreshingRates.value = false
    }
  }

  const refreshSortedList = async (force = false) => {
    if (!force && options.getPageContext().sortBy !== 'upstream_billing_rate') return
    await refreshRates(force)
  }

  const patchSnapshot = (accountID: number, snapshot: UpstreamBillingProbeSnapshot) => {
    const account = options.getAccounts().find(item => item.id === accountID)
    if (!account) return
    now.value = Date.now()
    options.patchAccountInList({
      ...account,
      ...(typeof snapshot.synced_rate_multiplier === 'number'
        ? { rate_multiplier: snapshot.synced_rate_multiplier }
        : {}),
      extra: { ...account.extra, upstream_billing_probe: snapshot }
    })
  }

  const refreshAfterProbe = async () => refreshSortedList(true)

  const probeAccount = async (account: Account) => {
    if (probingAccountIDs.value.has(account.id)) return
    probingAccountIDs.value.add(account.id)
    try {
      const result = await probeUpstreamBilling(account.id)
      if (result.snapshot) {
        patchSnapshot(account.id, result.snapshot)
        await refreshAfterProbe()
      }
    } catch (error) {
      console.error('Failed to probe upstream billing:', error)
      options.showError(extractApiErrorMessage(error, options.translate('admin.accounts.upstreamBilling.probeFailed')))
    } finally {
      probingAccountIDs.value.delete(account.id)
    }
  }

  const probeBatch = async (accountIDs: number[]) => {
    if (accountIDs.length === 0) {
      options.showError(options.translate('admin.accounts.upstreamBilling.noEligibleAccounts'))
      return
    }
    if (accountIDs.length > 20) {
      options.showError(options.translate('admin.accounts.upstreamBilling.batchLimit'))
      return
    }
    accountIDs.forEach(id => probingAccountIDs.value.add(id))
    try {
      const results = await probeUpstreamBillingBatch(accountIDs)
      let patched = false
      results.forEach(result => {
        if (result.snapshot) {
          patchSnapshot(result.account_id, result.snapshot)
          patched = true
        }
      })
      if (patched) await refreshAfterProbe()
      const failed = results.filter(result => result.error).length
      if (failed > 0) {
        options.showError(options.translate('admin.accounts.upstreamBilling.batchPartial', { success: results.length - failed, failed }))
      } else {
        options.showSuccess(options.translate('admin.accounts.upstreamBilling.batchCompleted', { count: results.length }))
      }
    } catch (error) {
      console.error('Failed to probe upstream billing in batch:', error)
      options.showError(extractApiErrorMessage(error, options.translate('admin.accounts.upstreamBilling.probeFailed')))
    } finally {
      accountIDs.forEach(id => probingAccountIDs.value.delete(id))
    }
  }

  useIntervalFn(() => { now.value = Date.now() }, 60_000)
  useIntervalFn(() => { void refreshRates() }, 5 * 60_000, { immediate: false })
  onUnmounted(() => rateAbortController?.abort())

  return {
    probingAccountIDs: probingAccountIDs as Ref<Set<number>>,
    globallyEnabled,
    now,
    loadGlobalState,
    resetRateCache,
    refreshRates,
    refreshSortedList,
    probeAccount,
    probeBatch
  }
}
