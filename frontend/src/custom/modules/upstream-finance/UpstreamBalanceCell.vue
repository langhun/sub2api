<template>
  <div v-if="eligible" class="flex min-w-[8rem] items-center gap-1.5">
    <div class="min-w-0" :title="tooltip">
      <span
        class="block truncate text-sm font-mono"
        :class="statusClass"
        :title="tooltip"
        data-testid="upstream-balance-value"
      >
        {{ displayValue }}
      </span>
      <span v-if="result?.refresh_failed || stale" class="block text-[10px] text-amber-700 dark:text-amber-400" data-testid="balance-age">
        {{ t(prefix + (result?.refresh_failed ? 'lastGood' : 'stale')) }}
      </span>
      <time v-if="lastRead" :datetime="result?.updated_at" class="block truncate text-[10px] text-gray-500 dark:text-gray-400">
        {{ t(prefix + 'updatedAt', { time: lastRead.toLocaleString(undefined, { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' }) }) }}
      </time>
    </div>
    <button
      type="button"
      class="inline-flex h-6 w-6 flex-shrink-0 items-center justify-center rounded text-blue-600 transition-colors hover:bg-blue-50 disabled:cursor-not-allowed disabled:opacity-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
      :disabled="loading"
      :aria-label="t('admin.accounts.upstreamFinance.refresh')"
      :title="t('admin.accounts.upstreamFinance.refresh')"
      data-testid="upstream-balance-refresh"
      @click="load(true)"
    >
      <Icon name="refresh" size="xs" :class="{ 'animate-spin': loading }" />
    </button>
  </div>
  <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { AccountListItem } from '@/types'
import { useFinanceClock, useUpstreamFinance } from './useUpstreamFinance'

const props = defineProps<{ account: AccountListItem }>()
const { t } = useI18n()
const { eligible, result, loading, failed, load } = useUpstreamFinance(() => props.account)
const prefix = 'admin.accounts.upstreamFinance.'
function format(amount: number) {
  const value = result.value
  const number = amount.toLocaleString(undefined, { maximumFractionDigits: 8 })
  if (value?.display_type === 'TOKENS') return `${number} ${t(prefix + 'quotaUnits')}`
  return `${value?.currency_symbol || ''}${number}`
}
const keyLimit = computed(() => {
  if (result.value?.key_unlimited) return t(prefix + 'keyUnlimited')
  if (result.value?.key_quota != null) return t(prefix + 'keyQuota', { amount: format(result.value.key_quota) })
  return ''
})
const clock = useFinanceClock()
const stale = computed(() => !!lastRead.value && clock.value - lastRead.value.getTime() >= 300_000
  && (result.value?.amount != null || !!keyLimit.value || result.value?.source === 'subscription'))
const reasonKeys: Record<string, string> = {
  access_denied: 'denied', rate_limited: 'limited', endpoint_unavailable: 'unsupported',
  invalid_response: 'invalid', wallet_not_exposed: 'walletPermission'
}
const explanation = computed(() => {
  const key = reasonKeys[result.value?.reason ?? '']
  return key ? t(prefix + key) : ''
})
const plan = computed(() => {
  const data = result.value
  if (data?.source !== 'subscription') return ''
  if (data.subscription_unlimited) return t(prefix + 'unlimitedPlan')
  if (data.subscription_remaining == null) return t(prefix + 'planOnly')
  return t(prefix + 'subscription', { amount: format(data.subscription_remaining) })
})
const displayValue = computed(() => {
  if (failed.value) return explanation.value || t(prefix + 'failed')
  if ((loading.value && !result.value) || result.value?.status === 'pending') return t(prefix + 'loading')
  if (!result.value) return t('admin.accounts.upstreamFinance.notLoaded')
  if (result.value.status !== 'ok' || result.value.amount == null) {
    if (plan.value) return plan.value
    if (keyLimit.value) return keyLimit.value
    if (explanation.value) return explanation.value
    return result.value.status === 'unavailable'
      ? t('admin.accounts.upstreamFinance.unavailable')
      : t('admin.accounts.upstreamFinance.failed')
  }
  return format(result.value.amount)
})
const statusClass = computed(() => {
  if (failed.value) return 'text-red-600 dark:text-red-400'
  if (!result.value || result.value.status === 'pending') return 'text-gray-400 dark:text-gray-500'
  if (result.value.refresh_failed || stale.value) return 'text-amber-600 dark:text-amber-400'
  if (result.value.status === 'ok') return 'text-emerald-600 dark:text-emerald-400'
  if (result.value.status === 'unavailable') return 'text-amber-600 dark:text-amber-400'
  return 'text-red-600 dark:text-red-400'
})
const lastRead = computed(() => {
  const date = new Date(result.value?.updated_at ?? '')
  return date.getUTCFullYear() > 1 ? date : null
})
const tooltip = computed(() => {
  if (failed.value) return explanation.value || t(prefix + 'failed')
  if (!result.value) return t('admin.accounts.upstreamFinance.notLoaded')
  const value = result.value
  if (value.status === 'pending') return t(prefix + 'loading')
  return [
    value.status === 'ok' ? t(prefix + 'wallet') : t(prefix + 'walletUnavailable'),
    value.source ? t(prefix + 'source') + ' · ' + (value.upstream === 'newapi' ? 'New API /api/usage/token/' : 'Sub2API /v1/usage') : '',
    value.refresh_failed ? t(prefix + 'refreshFailed') : '',
    stale.value ? t(prefix + 'staleHint') : '',
    plan.value,
    lastRead.value ? t(prefix + 'updatedAt', { time: lastRead.value.toLocaleString() }) : '',
    keyLimit.value,
    explanation.value || (value.upstream === 'newapi' && value.status === 'unavailable' ? t(prefix + 'walletPermission') : value.message)
  ].filter(Boolean).join('\n')
})
</script>
