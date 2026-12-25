import type {
  RegistrationRiskAuditItem,
  RegistrationRiskGroup,
  RegistrationRiskGroupAction,
  RegistrationRiskItem,
} from './admin-api'

export type TranslateFn = (key: string, params?: Record<string, unknown>) => string
export type HasTranslationFn = (key: string) => boolean
export const maxRiskBulkAccounts = 100

export function needsAttention(item: RegistrationRiskItem): boolean {
  return Boolean(item.event_only || hasPolicyAction(item) || item.manual_checkin_blocked)
}

export function hasPolicyAction(item: RegistrationRiskItem): boolean {
  return !item.event_only && ['medium', 'high', 'manual_lock'].includes(item.action)
}

export function rowEmphasisClass(item: RegistrationRiskItem): string {
  if (!needsAttention(item)) return ''
  return item.action === 'high' || item.manual_checkin_blocked
    ? 'border-l-2 border-l-red-400 dark:border-l-red-500'
    : 'border-l-2 border-l-amber-400 dark:border-l-amber-500'
}

export function formatRiskDate(value: string | null | undefined, t: TranslateFn): string {
  if (!value) return t('admin.registrationRisk.noExpiry')
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}

export function signalLabel(signal: string, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.signalLabels.${signal}`
  return te(key) ? t(key) : signal
}

export function evidenceDetail(detail: string, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.evidenceDetails.${detail}`
  return te(key) ? t(key) : detail
}

export function eventSourceLabel(source: string, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.eventSources.${source}`
  return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly')
}

export function eventCountEntries(counts: NonNullable<RegistrationRiskItem['event_counts']>) {
  return [
    {
      key: 'fingerprint_repeats',
      label: 'admin.registrationRisk.eventCounts.fingerprintRepeats',
      shortLabel: 'admin.registrationRisk.eventCountShort.fingerprintRepeats',
      count: counts.fingerprint_repeats,
    },
    {
      key: 'cluster_registrations',
      label: 'admin.registrationRisk.eventCounts.clusterRegistrations',
      shortLabel: 'admin.registrationRisk.eventCountShort.clusterRegistrations',
      count: counts.cluster_registrations,
    },
    {
      key: 'checkin_pair_days',
      label: 'admin.registrationRisk.eventCounts.checkinPairDays',
      shortLabel: 'admin.registrationRisk.eventCountShort.checkinPairDays',
      count: counts.checkin_pair_days,
    },
  ].filter((entry) => entry.count > 0)
}

export function signalEntries(item: RegistrationRiskItem): string[] {
  const entries = item.event_only && item.event_sources?.length
    ? item.event_sources
    : (item.signals?.length ? item.signals : (item.event_sources || []))
  return [...new Set(entries)]
}

export function signalEntryLabel(
  item: RegistrationRiskItem,
  signal: string,
  t: TranslateFn,
  te: HasTranslationFn,
): string {
  if (item.signals?.includes(signal)) return signalLabel(signal, t, te)
  if (item.event_sources?.includes(signal)) return eventSourceLabel(signal, t, te)
  return signalLabel(signal, t, te)
}

export function signalBadgeLabel(
  item: RegistrationRiskItem,
  signal: string,
  t: TranslateFn,
  te: HasTranslationFn,
): string {
  if (!item.signals?.includes(signal)) {
    const key = `admin.registrationRisk.eventSourceShort.${signal}`
    if (te(key)) return t(key)
  }
  return signalEntryLabel(item, signal, t, te)
}

export function policyRestrictionDetail(item: RegistrationRiskItem, t: TranslateFn): string {
  if (item.action === 'medium') return t('admin.registrationRisk.medium')
  if (item.action === 'high') return t('admin.registrationRisk.high')
  if (item.action === 'manual_lock') return t('admin.registrationRisk.manualLock')
  return t('admin.registrationRisk.riskPolicyActionRecord')
}

export function paymentStatusLabel(item: RegistrationRiskItem, t: TranslateFn): string {
  return item.payment_unlocked
    ? t('admin.registrationRisk.paymentUnlocked')
    : t('admin.registrationRisk.paymentLocked')
}

export function relationExplanation(relation: string, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.relationExplanations.${relation}`
  return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly')
}

export function relationShortLabel(relation: string, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.relationShort.${relation}`
  return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly')
}

export function relatedAccountSignalType(signalType: string, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.relatedAccountSignalTypes.${signalType}`
  return te(key) ? t(key) : signalType
}

export function actionLabel(action: string, t: TranslateFn): string {
  if (action === 'observe' || action === 'none') return t('admin.registrationRisk.observe')
  if (action === 'high') return t('admin.registrationRisk.high')
  if (action === 'medium') return t('admin.registrationRisk.medium')
  if (action === 'manual_lock') return t('admin.registrationRisk.manualLock')
  if (action === 'manual_unlock') return t('admin.registrationRisk.manualUnlock')
  return action
}

export function profileStateLabel(item: RegistrationRiskItem, t: TranslateFn): string {
  return item.event_only
    ? t('admin.registrationRisk.eventOnlyProfile')
    : t('admin.registrationRisk.riskProfile')
}

export function reviewStatusLabel(item: RegistrationRiskItem, t: TranslateFn): string {
  if (item.event_only) return t('admin.registrationRisk.eventOnly')
  return actionLabel(item.action, t)
}

export function reviewStatusClass(item: RegistrationRiskItem): string {
  if (item.event_only || item.action === 'none' || item.action === 'observe') {
    return 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-200'
  }
  if (item.action === 'manual_unlock') {
    return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  }
  if (item.action === 'medium') {
    return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  }
  return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
}

export function categoryLabel(category: string, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.evidenceCategory.${category}`
  return te(key) ? t(key) : category
}

export function categoryBadgeClass(category: string): string {
  switch (category) {
    case 'exact':
      return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
    case 'corroborated':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-200'
    case 'association':
      return 'bg-sky-100 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300'
    case 'temporal':
      return 'bg-violet-100 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300'
    default:
      return 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-200'
  }
}

export function groupEvidenceText(
  edge: RegistrationRiskGroup['evidence'][number],
  field: 'observation' | 'caveat',
  t: TranslateFn,
  te: HasTranslationFn,
): string {
  const key = `admin.registrationRisk.evidenceText.${edge.type}.${field}`
  return te(key) ? t(key) : edge[field]
}

export function groupActionLabel(action: RegistrationRiskGroupAction, t: TranslateFn): string {
  switch (action) {
    case 'lock':
      return t('admin.registrationRisk.lock')
    case 'unlock':
      return t('admin.registrationRisk.unlock')
    case 'checkin_block':
      return t('admin.registrationRisk.manualCheckinBlock')
    case 'checkin_unblock':
      return t('admin.registrationRisk.checkinUnblockAction')
  }
}

export function auditActionLabel(entry: RegistrationRiskAuditItem, t: TranslateFn, te: HasTranslationFn): string {
  const key = `admin.registrationRisk.auditActions.${entry.action}`
  return te(key) ? t(key) : entry.action
}

export function auditBadgeClass(action: string): string {
  switch (action) {
    case 'manual_unlock':
    case 'unlock':
    case 'manual_checkin_unblock':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
    case 'medium':
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
    default:
      return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
  }
}
