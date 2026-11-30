import { computed } from 'vue'
import AccountProbeFormFields from './AccountProbeFormFields.vue'
import AccountRateHeader from './AccountRateHeader.vue'
import AccountRateSyncIndicator from './AccountRateSyncIndicator.vue'
import UpstreamFinanceRateCell from '@/custom/modules/upstream-finance/UpstreamBillingRateCell.vue'
import type { CustomAccountCellExtension, CustomAccountFormExtension, CustomAccountPageExtension, CustomAccountSortExtension } from '@/custom/registry'
import { probeUpstreamBilling } from './api'
import { useUpstreamBillingProbeController, type UpstreamBillingProbeControllerOptions } from './controller'

export type UpstreamBillingFormMode = 'create' | 'edit' | 'bulk'

export interface UpstreamBillingFormValues {
  autoProbeEnabled: boolean
  syncRateEnabled: boolean
  groupSyncEnabled?: boolean
  bulkEnabled: boolean
  bulkMode: 'enabled' | 'disabled'
}

export function upstreamBillingGroupSyncModel(values: Record<string, unknown>) {
  return computed({
    get: () => (values['upstream-billing-probe'] as UpstreamBillingFormValues).groupSyncEnabled === true,
    set: (enabled: boolean) => {
      const probe = values['upstream-billing-probe'] as UpstreamBillingFormValues
      probe.groupSyncEnabled = enabled
      if (enabled) probe.autoProbeEnabled = true
    },
  })
}

export function createUpstreamBillingFormValues(mode: UpstreamBillingFormMode): UpstreamBillingFormValues {
  return {
    autoProbeEnabled: mode === 'create',
    syncRateEnabled: false,
    groupSyncEnabled: false,
    bulkEnabled: false,
    bulkMode: 'enabled'
  }
}

export function normalizeUpstreamBillingAccountPayload(
  payload: Record<string, unknown>,
  values: UpstreamBillingFormValues,
  mode: UpstreamBillingFormMode = 'edit'
): Record<string, unknown> {
  const normalized = { ...payload }
  if (mode === 'bulk') {
    if (values.bulkEnabled) normalized.upstream_billing_probe_enabled = values.bulkMode === 'enabled'
    return normalized
  }

  if (mode === 'create' && payload.type !== 'apikey') return normalized
  const enabled = values.syncRateEnabled || values.groupSyncEnabled === true || values.autoProbeEnabled
  normalized.upstream_billing_probe_enabled = enabled
  if (values.groupSyncEnabled !== undefined) normalized.upstream_billing_group_sync_enabled = values.groupSyncEnabled
  if (mode === 'edit') {
    normalized.upstream_billing_rate_sync_enabled = enabled && values.syncRateEnabled
    if (normalized.upstream_billing_rate_sync_enabled) delete normalized.rate_multiplier
  }
  return normalized
}

export const customAccountFormExtensions: readonly CustomAccountFormExtension[] = [
  {
    id: 'upstream-billing-probe',
    component: AccountProbeFormFields,
    createValues: createUpstreamBillingFormValues,
    loadValues: (account) => {
      const extra = account.extra ?? {}
      const autoProbeEnabled = extra.upstream_billing_probe_enabled === true
      return {
        autoProbeEnabled,
        syncRateEnabled: autoProbeEnabled && extra.upstream_billing_rate_sync_enabled === true,
        groupSyncEnabled: autoProbeEnabled && extra.upstream_billing_group_sync_enabled === true,
        bulkEnabled: false,
        bulkMode: 'enabled'
      } satisfies UpstreamBillingFormValues
    },
    hasChanges: (mode, values) => mode === 'bulk' && (values as UpstreamBillingFormValues)?.bulkEnabled === true,
    managesField: (field, mode, values) =>
      field === 'rate_multiplier' &&
      mode === 'edit' &&
      (values as UpstreamBillingFormValues)?.syncRateEnabled === true,
    afterCreate: async (account, payload) => {
      if (payload.type !== 'apikey' || payload.upstream_billing_probe_enabled !== true) return
      try {
        await probeUpstreamBilling(account.id)
      } catch {
        return { warningKey: 'admin.accounts.upstreamBilling.probeFailed' }
      }
    },
    normalizeExtra: (account, _mode, extra) => {
      if (account.type !== 'apikey') return extra
      const normalized = { ...extra }
      delete normalized.upstream_billing_probe_enabled
      delete normalized.upstream_billing_rate_sync_enabled
      delete normalized.upstream_billing_group_sync_enabled
      return normalized
    },
    normalizePayload: (payload, mode, values) => normalizeUpstreamBillingAccountPayload(
      payload,
      values as UpstreamBillingFormValues,
      mode
    )
  }
]

export const customAccountCellExtensions: readonly CustomAccountCellExtension[] = [
  { id: 'upstream-billing-probe', slot: 'upstream-rate', key: 'upstream_billing_rate', component: UpstreamFinanceRateCell, events: ['probe'] }
]

export const customAccountSortExtensions: readonly CustomAccountSortExtension[] = [
  { key: 'upstream_billing_rate', labelKey: 'admin.accounts.columns.upstreamBillingRate', sortable: true }
]

export const upstreamBillingRateHeader = AccountRateHeader
export const upstreamBillingRateSyncIndicator = AccountRateSyncIndicator

export function createUpstreamBillingAccountPageExtension(
  options: UpstreamBillingProbeControllerOptions
): CustomAccountPageExtension {
  const controller = useUpstreamBillingProbeController(options)
  return {
    id: 'upstream-billing-probe',
    lifecycle: {
      onListLoad: controller.loadGlobalState,
      onListLoaded: () => { controller.now.value = Date.now() },
      onReset: controller.resetRateCache,
      onManualRefresh: controller.loadGlobalState,
      onMinute: () => { controller.now.value = Date.now() }
    },
    cellProps: (slot, row) => slot !== 'upstream-rate' ? {} : {
      account: row,
      globalProbeEnabled: controller.globallyEnabled.value,
      now: controller.now.value,
      probing: controller.probingAccountIDs.value.has(row.id)
    },
    cellEvents: { probe: row => controller.probeAccount(row) },
    bulkActions: [{
      id: 'upstream-billing-probe',
      labelKey: 'admin.accounts.bulkActions.probeUpstreamBilling',
      run: selectedIds => controller.probeBatch(selectedIds)
    }]
  }
}

export function normalizeCustomAccountPayload(
  payload: Record<string, unknown>,
  mode: UpstreamBillingFormMode,
  values: Record<string, unknown>
): Record<string, unknown> {
  return customAccountFormExtensions.reduce(
    (normalized, extension) => extension.normalizePayload(normalized, mode, values[extension.id]),
    payload
  )
}
