<template>
  <AccountRateCell v-if="!isNewAPI" v-bind="props" @probe="$emit('probe')" />
  <div v-if="canLoadRate" class="flex min-w-[7rem] items-center gap-1">
    <span
      v-if="isNewAPI || rate"
      class="text-sm text-amber-700 dark:text-amber-400"
      :title="details"
      data-testid="newapi-rate-value"
    >
      <span v-if="observed" class="font-mono">{{ formatMultiplier(rate!.value!) }}x</span>
      <span v-else>{{ t('admin.accounts.upstreamFinance.rateUnknown') }}</span>
      <span v-if="observed" class="ml-1 text-[10px]">{{ t(prefix + (oldObservation ? 'historical' : 'rateObserved')) }}</span>
      <span v-if="publicValue != null" class="block text-[11px] text-gray-600 dark:text-gray-300" data-testid="newapi-public-rate">
        {{ t(prefix + (oldPrice ? 'publicExpired' : 'publicRate'), { value: publicValue }) }}
      </span>
    </span>
    <button type="button"
      class="inline-flex h-6 min-w-6 shrink-0 items-center justify-center gap-1 rounded px-1 text-xs text-blue-600 hover:bg-blue-50 disabled:opacity-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
      :disabled="loading"
      :aria-label="t('admin.accounts.upstreamFinance.refreshRate')"
      :title="t('admin.accounts.upstreamFinance.refreshRate')"
      data-testid="newapi-rate-refresh"
      @click="loadRate"
    >
      <Icon name="refresh" size="xs" :class="{ 'animate-spin': loading }" />
      <span v-if="!isNewAPI">NewAPI</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AccountRateCell from '@/custom/modules/upstream-billing-probe/AccountRateCell.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatMultiplier } from '@/utils/formatters'
import type { Account } from '@/types'
import { useUpstreamFinance } from './useUpstreamFinance'

const props = defineProps<{ account: Account; now: number; probing?: boolean; globalProbeEnabled?: boolean }>()
defineEmits<{ (event: 'probe'): void }>()
const { t } = useI18n()
const { canLoadRate, rate, rateLoading: loading, provider, loadRate } = useUpstreamFinance(() => props.account)
const observed = computed(() => rate.value?.status === 'observed'
  && typeof rate.value.value === 'number' && Number.isFinite(rate.value.value) && rate.value.value >= 0)
const isNewAPI = computed(() => canLoadRate.value && (provider.value === 'newapi' || observed.value))
const prefix = 'admin.accounts.upstreamFinance.'
const publicValue = computed(() => {
  const value = rate.value?.public_group_rate
  return observed.value && typeof value === 'number' && Number.isFinite(value) && value >= 0 ? formatMultiplier(value) : null
})
const oldObservation = computed(() => props.now - Date.parse(rate.value?.observed_at ?? '') >= 86_400_000)
const oldPrice = computed(() => {
  const read = Date.parse(rate.value?.public_rate_at ?? '')
  return !Number.isFinite(read) || props.now - read >= 300_000
})
const reasonKeys: Record<string, string> = {
  no_consumption: 'rateNoConsumption', rate_not_exposed: 'rateNotExposed',
  access_denied: 'rateAccessDenied', rate_limited: 'rateLimited',
  endpoint_unavailable: 'rateEndpointUnavailable', invalid_response: 'rateInvalidResponse',
  request_failed: 'rateRequestFailed', http_error: 'rateRequestFailed'
}
const details = computed(() => {
  if (!observed.value) return t(prefix + (reasonKeys[rate.value?.reason ?? ''] ?? 'rateNotExposed'))
  const at = rate.value?.observed_at ? new Date(rate.value.observed_at).toLocaleString() : '—'
  return [
    t(prefix + 'rateHistoricalWarning'),
    t(prefix + 'rateSource') + ': NewAPI /api/log/token',
    t(prefix + 'rateGroup') + ': ' + (rate.value?.group || '—'),
    t(prefix + 'rateModel') + ': ' + (rate.value?.model || '—'),
    t(prefix + 'rateObservedAt') + ': ' + at,
    publicValue.value != null ? 'New API /api/pricing · ' + t(prefix + 'publicWarning') : '',
    publicValue.value != null && rate.value?.public_rate_at
      ? t(prefix + 'priceAt', { time: new Date(rate.value.public_rate_at).toLocaleString() }) : '',
    publicValue.value != null
      ? t(prefix + 'ratePublicComparison', { value: publicValue.value })
      : rate.value?.public_rate_reason
        ? t(prefix + 'ratePublicUnavailable')
        : ''
  ].filter(Boolean).join('\n')
})
</script>
