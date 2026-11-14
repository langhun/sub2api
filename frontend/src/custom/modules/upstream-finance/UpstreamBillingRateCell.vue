<template>
  <div v-if="isNewAPI" class="flex min-w-[7rem] items-center gap-1">
    <span
      class="text-sm text-amber-700 dark:text-amber-400"
      :title="details"
      data-testid="newapi-rate-value"
    >
      <span v-if="observed" class="font-mono">{{ formatMultiplier(rate!.value!) }}x</span>
      <span v-else>{{ t('admin.accounts.upstreamFinance.rateUnknown') }}</span>
      <span v-if="observed" class="ml-1 text-[10px]">{{ t('admin.accounts.upstreamFinance.rateObserved') }}</span>
    </span>
    <button type="button"
      class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded text-blue-600 hover:bg-blue-50 disabled:opacity-50 dark:text-blue-400 dark:hover:bg-blue-900/30"
      :disabled="loading"
      :aria-label="t('admin.accounts.upstreamFinance.refreshRate')"
      :title="t('admin.accounts.upstreamFinance.refreshRate')"
      @click="load(true)"
    >
      <Icon name="refresh" size="xs" :class="{ 'animate-spin': loading }" />
    </button>
  </div>
  <OriginalRateCell v-else v-bind="props" @probe="$emit('probe')" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import OriginalRateCell from '@/components/account/UpstreamBillingRateCell.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatMultiplier } from '@/utils/formatters'
import type { Account } from '@/types'
import { useUpstreamFinance } from './useUpstreamFinance'

const props = defineProps<{ account: Account; now: number; probing?: boolean; globalProbeEnabled?: boolean }>()
defineEmits<{ (event: 'probe'): void }>()
const { t } = useI18n()
const { result, loading, failed, provider, load } = useUpstreamFinance(() => props.account)
const isNewAPI = computed(() => provider.value === 'newapi')
const rate = computed(() => result.value?.newapi_rate)
const observed = computed(() => !failed.value && rate.value?.status === 'observed'
  && typeof rate.value.value === 'number' && Number.isFinite(rate.value.value) && rate.value.value >= 0)
const reasonKeys: Record<string, string> = {
  no_consumption: 'rateNoConsumption', rate_not_exposed: 'rateNotExposed',
  access_denied: 'rateAccessDenied', rate_limited: 'rateLimited',
  endpoint_unavailable: 'rateEndpointUnavailable', invalid_response: 'rateInvalidResponse',
  request_failed: 'rateRequestFailed', http_error: 'rateRequestFailed'
}
const details = computed(() => {
  const prefix = 'admin.accounts.upstreamFinance.'
  if (failed.value) return t(prefix + 'rateRequestFailed')
  if (!observed.value) return t(prefix + (reasonKeys[rate.value?.reason ?? ''] ?? 'rateNotExposed'))
  const at = rate.value?.observed_at ? new Date(rate.value.observed_at).toLocaleString() : '—'
  return [
    t(prefix + 'rateHistoricalWarning'),
    t(prefix + 'rateSource') + ': NewAPI /api/log/token',
    t(prefix + 'rateGroup') + ': ' + (rate.value?.group || '—'),
    t(prefix + 'rateModel') + ': ' + (rate.value?.model || '—'),
    t(prefix + 'rateObservedAt') + ': ' + at
  ].join('\n')
})
</script>
