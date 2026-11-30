import type { Component } from 'vue'
import type { RouteRecordRaw } from 'vue-router'
import { registerFeatureFlags, type FeatureFlagDefinition } from '@/utils/featureFlags'
import { activityHeaderActions } from './modules/activity/headerActions'
import { activityHistoryTypeKey, isActivityBalanceType } from './modules/activity/ledger'
import { registrationHistoryTypeKey, isRegistrationBalanceType } from './modules/registration-protection/ledger'
import { activityNavigation } from './modules/activity/navigation'
import { activityRoutes } from './modules/activity/routes'
import {
  activityFeatureFlags,
  activitySettingsPanels,
} from './modules/activity/settings'
import { brandHomeRoutes } from './modules/brand-home/routes'
import { brandHomeSettingsPanels } from './modules/brand-home/settings'
import { gameHallNavigation } from './modules/game-hall/navigation'
import { gameHallRoutes } from './modules/game-hall/routes'
import { docsNavigation } from './modules/docs/navigation'
import { docsRoutes } from './modules/docs/routes'
import { supportTicketNavigation } from './modules/support-tickets/navigation'
import { supportTicketFeatureFlag } from './modules/support-tickets/navigation'
import { supportTicketRoutes } from './modules/support-tickets/routes'
import { supportTicketNotificationCenterExtensions } from './modules/support-tickets/notificationCenter'
import {
  gameHallFeatureFlags,
  gameHallSettingsPanels,
} from './modules/game-hall/settings'
import { openAIAccountActions, type CustomAccountAction } from './modules/openai-rt/accountActions'
import SupportContactEntry from './modules/support-contacts/SupportContactEntry.vue'
import { supportContactsSettingsPanels } from './modules/support-contacts/settings'
import { registrationProtectionSettingsPanels } from './modules/registration-protection/settings'
import { registrationProtectionRoutes } from './modules/registration-protection/routes'
import { formatAuditAction } from './modules/audit-log-localization/actionLabels'
import {
  createUpstreamBillingAccountPageExtension,
  customAccountCellExtensions as upstreamBillingAccountCellExtensions,
  customAccountFormExtensions as upstreamBillingAccountFormExtensions,
  customAccountSortExtensions as upstreamBillingAccountSortExtensions,
  upstreamBillingRateHeader,
  upstreamBillingRateSyncIndicator,
} from './modules/upstream-billing-probe/accountExtension'
import { upstreamBillingProbeSettingsPanels } from './modules/upstream-billing-probe/settings'
import { appleThemeSettingsPanels } from './modules/apple-theme/settings'
import { paymentDisplaySettingsPanels } from './modules/payment-display/settings'
import CheckinUserAccessModal from './modules/checkin-user-access/CheckinUserAccessModal.vue'
import { checkinUserAccessActions } from './modules/checkin-user-access/userActions'
import {
  channelMonitorV2SettingsExtensions,
  channelMonitorV2SourceExtensions,
} from './modules/channel-monitor-v2-active-probes/extensions'
import {
  hasCacheSample,
  latencyMetricForDisplay,
} from './modules/channel-monitor-v2-active-probes/metricDisplay'
import { sortChannelRows } from './modules/channel-monitor-v2-display/sortModelRows'
import './payments'
export {
  customPaymentDefinition,
  customPaymentDefinitions,
  customPaymentTypeDefinition,
  customPaymentTypeOptions,
  customProviderKeyOptions,
} from './paymentExtensions'
export { customPublicSettingsDefaults } from './publicSettings'
export { settingsForLogin as customLoginSettings } from './modules/login-captcha/settings'
export { useChannelStatusRefresh } from './modules/channel-monitor-v2-display/useChannelStatusRefresh'
export { canonicalNavigation as customCanonicalNavigation } from './modules/http-surface/navigation'

export interface CustomNavigationItem {
  path: string
  label: string
  labelKey?: string
  icon: unknown
  iconSvg?: string
  hideInSimpleMode?: boolean
  section?: 'self' | 'admin'
  slot?: 'after-batch-image' | 'after-affiliate' | 'after-transfer'
  /**
   * `false` hides the item. `undefined` keeps it visible while settings load.
   */
  featureFlag?: () => boolean | undefined
  onActivate?: () => unknown | Promise<unknown>
}

export interface CustomHeaderAction {
  id: string
  component: Component
}

export interface CustomNotificationCenterExtension {
  id: string
  component: Component
}

export interface CustomChannelMonitorV2Extension {
  id: string
  component: Component
}

export interface CustomAccountActionDefinition extends CustomAccountAction {}

export interface CustomAdminUserAction {
  id: string
  labelKey: string
  icon: 'shield'
  visible: (user: import('@/types').AdminUser) => boolean
}

export interface CustomAdminUserActionModal {
  id: string
  component: Component
}

export interface CustomRechargeSummaryExtension {
  id: string
  component: Component
}

export interface CustomPaymentOrderDetailExtension {
  id: string
  component: Component
}

export interface CustomSupportContactEntry {
  id: string
  component: Component
}

export interface CustomAccountFormExtension {
  id: string
  component: Component
  createValues: (mode: 'create' | 'edit' | 'bulk') => unknown
  loadValues?: (account: import('@/types').Account) => unknown
  hasChanges?: (mode: 'create' | 'edit' | 'bulk', values: unknown) => boolean
  managesField?: (field: string, mode: 'create' | 'edit' | 'bulk', values: unknown) => boolean
  afterCreate?: (account: import('@/types').Account, payload: Record<string, unknown>, values: unknown) => Promise<{ warningKey?: string } | void>
  normalizeExtra?: (account: import('@/types').Account, mode: 'create' | 'edit' | 'bulk', extra: Record<string, unknown>, values: unknown) => Record<string, unknown>
  normalizePayload: (payload: Record<string, unknown>, mode: 'create' | 'edit' | 'bulk', values: unknown) => Record<string, unknown>
}

export interface CustomAccountCellExtension {
  id: string
  slot: string
  key: string
  component: Component
  events?: readonly string[]
}

export interface CustomAccountSortExtension {
  key: string
  labelKey: string
  sortable: boolean
}

export type CustomAccountFormValues = Record<string, unknown>

export interface CustomAccountPageExtension {
  id: string
  lifecycle?: Partial<Record<'onListLoad' | 'onListLoaded' | 'onReset' | 'onManualRefresh' | 'onMinute', () => unknown | Promise<unknown>>>
  cellProps?: (slot: string, row: import('@/types').Account) => Record<string, unknown>
  cellEvents?: Record<string, (row: import('@/types').Account) => unknown | Promise<unknown>>
  bulkActions?: readonly { id: string; labelKey: string; run: (selectedIds: number[]) => unknown | Promise<unknown> }[]
}

export interface CustomAccountPageExtensionRuntime {
  bulkActions: readonly { id: string; labelKey: string }[]
  cellProps: (extensionId: string, slot: string, row: import('@/types').Account) => Record<string, unknown>
  dispatchCellEvent: (extensionId: string, event: string, row: import('@/types').Account) => Promise<void>
  dispatchBulkAction: (actionId: string, selectedIds: number[]) => Promise<void>
  runLifecycle: (lifecycle: 'onListLoad' | 'onListLoaded' | 'onReset' | 'onManualRefresh' | 'onMinute') => Promise<void>
}

export function createAccountPageExtensionRuntime(
  extensions: readonly CustomAccountPageExtension[]
): CustomAccountPageExtensionRuntime {
  const bulkActionRunners = new Map<string, (selectedIds: number[]) => unknown | Promise<unknown>>()
  const extensionById = new Map(extensions.map(extension => [extension.id, extension]))
  const bulkActions = extensions.flatMap(extension => (extension.bulkActions ?? []).map(({ id, labelKey, run }) => {
    bulkActionRunners.set(id, run)
    return { id, labelKey }
  }))

  return {
    bulkActions,
    cellProps: (extensionId, slot, row) => extensionById.get(extensionId)?.cellProps?.(slot, row) ?? {},
    dispatchCellEvent: async (extensionId, event, row) => {
      await extensionById.get(extensionId)?.cellEvents?.[event]?.(row)
    },
    dispatchBulkAction: async (actionId, selectedIds) => {
      await bulkActionRunners.get(actionId)?.(selectedIds)
    },
    runLifecycle: async lifecycle => {
      await Promise.all(extensions.map(extension => extension.lifecycle?.[lifecycle]?.()))
    }
  }
}

const customAccountPageExtensionFactories: readonly { create: (options: unknown) => CustomAccountPageExtension }[] = [
  { create: options => createUpstreamBillingAccountPageExtension(options as Parameters<typeof createUpstreamBillingAccountPageExtension>[0]) }
]

export function createCustomAccountPageExtensionRuntime(options: unknown): CustomAccountPageExtensionRuntime {
  return createAccountPageExtensionRuntime(customAccountPageExtensionFactories.map(factory => factory.create(options)))
}

export const customAccountFormExtensions: readonly CustomAccountFormExtension[] = [...upstreamBillingAccountFormExtensions]
export { upstreamBillingGroupSyncModel } from './modules/upstream-billing-probe/accountExtension'
export const customAccountCellExtensions: readonly CustomAccountCellExtension[] = [...upstreamBillingAccountCellExtensions]
export const customAccountSortExtensions: readonly CustomAccountSortExtension[] = [...upstreamBillingAccountSortExtensions]
export const customAccountRateHeaderExtensions: readonly { id: string; key: string; component: Component }[] = [
  { id: 'upstream-billing-probe', key: 'upstream_billing_rate', component: upstreamBillingRateHeader }
]
export const customAccountRateSyncIndicatorExtensions: readonly { id: string; component: Component }[] = [
  { id: 'upstream-billing-probe', component: upstreamBillingRateSyncIndicator }
]

export function createCustomAccountFormValues(mode: 'create' | 'edit' | 'bulk'): CustomAccountFormValues {
  return Object.fromEntries(customAccountFormExtensions.map((extension) => [extension.id, extension.createValues(mode)]))
}

export function loadCustomAccountFormValues(
  account: import('@/types').Account,
  mode: 'create' | 'edit' | 'bulk',
  values: CustomAccountFormValues
): CustomAccountFormValues {
  for (const extension of customAccountFormExtensions) {
    if (extension.loadValues) values[extension.id] = extension.loadValues(account)
    else values[extension.id] ??= extension.createValues(mode)
  }
  return values
}

export function normalizeCustomAccountFormPayload(
  payload: Record<string, unknown>,
  mode: 'create' | 'edit' | 'bulk',
  values: CustomAccountFormValues,
): Record<string, unknown> {
  return customAccountFormExtensions.reduce(
    (result, extension) => extension.normalizePayload(result, mode, values[extension.id]),
    payload,
  )
}

export function normalizeCustomAccountFormExtra(
  account: import('@/types').Account,
  extra: Record<string, unknown>,
  mode: 'create' | 'edit' | 'bulk',
  values: CustomAccountFormValues
): Record<string, unknown> {
  return customAccountFormExtensions.reduce(
    (result, extension) => extension.normalizeExtra?.(account, mode, result, values[extension.id]) ?? result,
    extra,
  )
}

export async function runCustomAccountFormAfterCreate(
  account: import('@/types').Account,
  payload: Record<string, unknown>,
  values: CustomAccountFormValues
): Promise<{ warningKey?: string }[]> {
  const results = await Promise.all(customAccountFormExtensions.map(extension =>
    extension.afterCreate?.(account, payload, values[extension.id]) ?? Promise.resolve()
  ))
  return results.filter((result): result is { warningKey?: string } => Boolean(result))
}

export function hasCustomAccountFormChanges(mode: 'create' | 'edit' | 'bulk', values: CustomAccountFormValues): boolean {
  return customAccountFormExtensions.some((extension) => extension.hasChanges?.(mode, values[extension.id]) === true)
}

export function isCustomAccountFormFieldManaged(
  field: string,
  mode: 'create' | 'edit' | 'bulk',
  values: CustomAccountFormValues
): boolean {
  return customAccountFormExtensions.some((extension) =>
    extension.managesField?.(field, mode, values[extension.id]) === true
  )
}

export const customSupportContactEntries: readonly CustomSupportContactEntry[] = [
  { id: 'support-contacts', component: SupportContactEntry },
]

export const customAccountActions: readonly CustomAccountActionDefinition[] = [
  ...openAIAccountActions,
]

// Core user management only knows this generic action/modal contract. Each
// downstream capability remains implemented and owned by its Overlay module.
export const customAdminUserActions: readonly CustomAdminUserAction[] = [
  ...checkinUserAccessActions,
]

export const customAdminUserActionModals: readonly CustomAdminUserActionModal[] = [
  { id: 'checkin-user-access', component: CheckinUserAccessModal },
]

// Core checkout and order pages render these components through the fixed
// generic mount points. They do not import feature implementations directly.
export const customRechargeSummaryExtensions: readonly CustomRechargeSummaryExtension[] = [
]

export const customPaymentOrderDetailExtensions: readonly CustomPaymentOrderDetailExtension[] = [
]

export const customLedgerDisplay = {
  isBalanceType: (type: string) => isActivityBalanceType(type) || isRegistrationBalanceType(type),
  historyTypeKey: (type: string) => activityHistoryTypeKey(type) ?? registrationHistoryTypeKey(type),
} as const

// Audit identifiers remain stable backend data. This Overlay only supplies the
// operator-facing label rendered by the fixed upstream audit-log mount point.
export const customAuditLogDisplay = { formatAction: formatAuditAction } as const

// This must stay structural rather than a string index signature. Intersecting
// the latter with the upstream settings form turns every upstream field into
// unknown in Vue's template type checker.
export type CustomSettingsValues = object

export interface CustomSettingsPanel {
  id: string
  placement: 'site' | 'entry-switches' | 'features'
  order: number
  component: Component
  settingKeys: readonly string[]
  createForm: () => CustomSettingsValues
  fromSettings: (settings: CustomSettingsValues) => CustomSettingsValues
  toPayload: (form: CustomSettingsValues) => CustomSettingsValues
  validate: (form: CustomSettingsValues, allForms: Readonly<Record<string, CustomSettingsValues>>) => string
}

export const customRoutes: readonly RouteRecordRaw[] = [
  ...brandHomeRoutes,
  ...docsRoutes,
  ...activityRoutes,
  ...gameHallRoutes,
  ...supportTicketRoutes,
  ...registrationProtectionRoutes,
]

export const customNavigation: readonly CustomNavigationItem[] = [
  ...activityNavigation,
  ...docsNavigation,
  ...gameHallNavigation,
  ...supportTicketNavigation,
]

export const customHeaderActions: readonly CustomHeaderAction[] = [
  ...activityHeaderActions,
]

export const customNotificationCenterExtensions: readonly CustomNotificationCenterExtension[] = [
  ...supportTicketNotificationCenterExtensions,
]

export const customChannelMonitorV2SettingsExtensions: readonly CustomChannelMonitorV2Extension[] = [
  ...channelMonitorV2SettingsExtensions,
]

export const customChannelMonitorV2SourceExtensions: readonly CustomChannelMonitorV2Extension[] = [
  ...channelMonitorV2SourceExtensions,
]

// Generic metric presentation mount. The V2 page owns layout and filtering;
// this Overlay only supplies the active-probe-aware fallback presentation.
export const customChannelMonitorV2MetricDisplay = {
  hasCacheSample,
  latencyMetricForDisplay,
} as const

export const customChannelMonitorV2RowOrdering = {
  sortRows: sortChannelRows,
} as const

export const customSettingsPanels: readonly CustomSettingsPanel[] = [
  ...upstreamBillingProbeSettingsPanels,
  ...brandHomeSettingsPanels,
  ...appleThemeSettingsPanels,
  ...paymentDisplaySettingsPanels,
  ...gameHallSettingsPanels,
  ...activitySettingsPanels,
  ...supportContactsSettingsPanels,
  ...registrationProtectionSettingsPanels,
].sort((left, right) => left.order - right.order)

export const customFeatureFlags: readonly FeatureFlagDefinition[] = [
  ...Object.values(activityFeatureFlags),
  ...Object.values(gameHallFeatureFlags),
  supportTicketFeatureFlag,
]

registerFeatureFlags(customFeatureFlags)
