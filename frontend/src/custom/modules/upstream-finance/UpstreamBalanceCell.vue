<template>
  <div v-if="eligible" class="flex min-w-[8rem] items-center gap-1.5">
    <span
      class="min-w-0 truncate text-sm font-mono"
      :class="statusClass"
      :title="tooltip"
      data-testid="upstream-balance-value"
    >
      {{ displayValue }}
    </span>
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
import { useUpstreamFinance } from './useUpstreamFinance'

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
const displayValue = computed(() => {
  if (failed.value) return t('admin.accounts.upstreamFinance.failed')
  if (loading.value && !result.value) return t('admin.accounts.upstreamFinance.loading')
  if (!result.value) return t('admin.accounts.upstreamFinance.notLoaded')
  if (result.value.status !== 'ok' || result.value.amount == null) {
    if (keyLimit.value) return keyLimit.value
    return result.value.status === 'unavailable'
      ? t('admin.accounts.upstreamFinance.unavailable')
      : t('admin.accounts.upstreamFinance.failed')
  }
  return format(result.value.amount)
})
const statusClass = computed(() => {
  if (failed.value) return 'text-red-600 dark:text-red-400'
  if (!result.value) return 'text-gray-400 dark:text-gray-500'
  if (result.value.status === 'ok') return 'text-emerald-600 dark:text-emerald-400'
  if (result.value.status === 'unavailable') return 'text-amber-600 dark:text-amber-400'
  return 'text-red-600 dark:text-red-400'
})
const tooltip = computed(() => {
  if (failed.value) return result.value?.message || t('admin.accounts.upstreamFinance.failed')
  if (!result.value) return t('admin.accounts.upstreamFinance.notLoaded')
  const value = result.value
  return [
    value.status === 'ok' ? t(prefix + 'wallet') : t(prefix + 'walletUnavailable'),
    keyLimit.value,
    value.upstream === 'newapi' && value.status === 'unavailable' ? t(prefix + 'walletPermission') : value.message
  ].filter(Boolean).join('\n')
})
</script>
