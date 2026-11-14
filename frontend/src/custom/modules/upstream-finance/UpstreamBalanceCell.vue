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
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { AccountListItem } from '@/types'
import { getUpstreamBalance, type UpstreamBalanceResponse } from './api'

const props = defineProps<{ account: AccountListItem }>()
const { t } = useI18n()
const loading = ref(false)
const result = ref<UpstreamBalanceResponse | null>(null)

const eligible = computed(() => props.account.type === 'apikey' && !props.account.parent_account_id)
const displayValue = computed(() => {
  if (loading.value && !result.value) return t('admin.accounts.upstreamFinance.loading')
  if (!result.value) return t('admin.accounts.upstreamFinance.notLoaded')
  if (result.value.status !== 'ok' || result.value.amount == null) {
    return result.value.status === 'unavailable'
      ? t('admin.accounts.upstreamFinance.unavailable')
      : t('admin.accounts.upstreamFinance.failed')
  }
  const symbol = result.value.currency_symbol || ''
  const amount = result.value.amount.toLocaleString(undefined, { maximumFractionDigits: 6 })
  return `${symbol}${amount}`
})
const statusClass = computed(() => {
  if (!result.value) return 'text-gray-400 dark:text-gray-500'
  if (result.value.status === 'ok') return 'text-emerald-600 dark:text-emerald-400'
  if (result.value.status === 'unavailable') return 'text-amber-600 dark:text-amber-400'
  return 'text-red-600 dark:text-red-400'
})
const tooltip = computed(() => {
  if (!result.value) return t('admin.accounts.upstreamFinance.notLoaded')
  const source = result.value.source || result.value.upstream
  const multiplier = result.value.multiplier_status === 'not_exposed'
    ? t('admin.accounts.upstreamFinance.multiplierUnavailable')
    : `${result.value.multiplier ?? '-'}x`
  return `${t('admin.accounts.upstreamFinance.source')}: ${source}; ${t('admin.accounts.upstreamFinance.multiplier')}: ${multiplier}${result.value.message ? `; ${result.value.message}` : ''}`
})

async function load(force = false) {
  if (!eligible.value || (loading.value && !force)) return
  loading.value = true
  try {
    result.value = await getUpstreamBalance(props.account.id, force)
  } catch (error) {
    result.value = {
      account_id: props.account.id,
      upstream: 'unknown',
      status: 'failed',
      updated_at: new Date().toISOString(),
      multiplier_status: 'not_exposed',
      message: error instanceof Error ? error.message : t('admin.accounts.upstreamFinance.failed')
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => { void load() })
</script>
