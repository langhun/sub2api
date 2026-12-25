<template>
  <AppLayout>
    <div class="min-w-0 space-y-6" data-glass-content>
      <!-- Header with Day Switcher -->
      <div class="flex flex-wrap items-center justify-end gap-2.5">
        <div class="inline-flex items-center rounded-xl border border-gray-200/80 bg-gray-100/80 p-1 dark:border-dark-700 dark:bg-dark-900/70">
          <button
            v-for="d in DAYS_OPTIONS"
            :key="d"
            type="button"
            class="rounded-lg px-3 py-1.5 text-xs font-medium transition-all"
            :class="days === d
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
              : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
            @click="days = d"
          >
            {{ d }}{{ t('payment.admin.daySuffix') }}
          </button>
        </div>
        <button @click="loadDashboard" :disabled="loading" class="btn btn-secondary btn-sm" :title="t('common.refresh')">
          <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
        </button>
      </div>

      <!-- Dashboard Content -->
      <div v-if="loading && !stats" class="space-y-5" role="status" :aria-label="t('common.loading')">
        <div class="grid grid-cols-2 gap-3.5 lg:grid-cols-4">
          <div v-for="i in 4" :key="i" class="card p-4">
            <div class="flex items-start gap-3">
              <div class="skeleton h-10 w-10 shrink-0 rounded-xl"></div>
              <div class="min-w-0 flex-1 space-y-2">
                <div class="skeleton h-3.5 w-16"></div>
                <div class="skeleton h-6 w-24"></div>
              </div>
            </div>
          </div>
        </div>
        <div class="card p-5"><div class="skeleton h-56 w-full rounded-xl"></div></div>
      </div>
      <template v-else-if="stats">
        <OrderStatsCards :stats="stats" />
        <DailyRevenueChart :data="stats.daily_series || []" :loading="loading" />
        <div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
          <div class="card p-5">
            <h3 class="mb-4 text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.admin.paymentDistribution') }}</h3>
            <div v-if="!stats.payment_methods?.length" class="flex h-32 items-center justify-center text-sm text-gray-500 dark:text-dark-400">{{ t('payment.admin.noData') }}</div>
            <div v-else class="space-y-3">
              <div v-for="method in stats.payment_methods" :key="method.type" class="rounded-xl bg-gray-50/75 px-3.5 py-2.5 dark:bg-dark-900/40">
                <div class="flex items-center justify-between gap-3">
                  <div class="flex min-w-0 items-center gap-2.5">
                    <span :class="['inline-block h-2.5 w-2.5 shrink-0 rounded-full', methodColor(method.type)]"></span>
                    <span class="truncate text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('payment.methods.' + method.type, method.type) }}</span>
                  </div>
                  <div class="flex shrink-0 items-baseline gap-2 text-right">
                    <div class="space-y-0.5">
                      <span v-for="[currency, amount] in sortedAmounts(method.amount)" :key="currency" class="block text-sm font-semibold tabular-nums text-gray-900 dark:text-white">{{ formatMoney(currency, amount) }}</span>
                    </div>
                    <span class="text-xs tabular-nums text-gray-500 dark:text-dark-400">({{ method.count }})</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
          <div class="card p-5">
            <h3 class="mb-4 text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.admin.topUsers') }}</h3>
            <div v-if="!hasTopUsers(stats.top_users)" class="flex h-32 items-center justify-center text-sm text-gray-500 dark:text-dark-400">{{ t('payment.admin.noData') }}</div>
            <div v-else class="space-y-3">
              <div v-for="[currency, users] in sortedTopUsers(stats.top_users)" :key="currency" class="space-y-1.5">
                <p class="text-xs font-semibold tracking-wide text-gray-500 dark:text-dark-400">{{ currency }}</p>
                <div v-for="(user, idx) in users" :key="user.user_id" class="flex items-center justify-between gap-3 rounded-xl px-3 py-2 transition-colors hover:bg-gray-50 dark:hover:bg-dark-700/60">
                  <div class="flex min-w-0 items-center gap-3">
                    <span :class="['flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-bold tabular-nums', rankClass(idx)]">{{ idx + 1 }}</span>
                    <span class="truncate text-sm text-gray-700 dark:text-gray-200">{{ user.email }}</span>
                  </div>
                  <span class="shrink-0 text-sm font-semibold tabular-nums text-gray-900 dark:text-white">{{ formatMoney(currency, user.amount) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminPaymentAPI } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { CurrencyAmounts, DashboardStats, TopUserPaymentStats } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderStatsCards from '@/components/admin/payment/OrderStatsCards.vue'
import DailyRevenueChart from '@/components/admin/payment/DailyRevenueChart.vue'

const { t } = useI18n()
const appStore = useAppStore()

const DAYS_OPTIONS = [7, 30, 90] as const
const days = ref<number>(30)
const loading = ref(false)
const stats = ref<DashboardStats | null>(null)

function methodColor(type: string): string {
  const c: Record<string, string> = {
    alipay: 'bg-blue-500', wxpay: 'bg-green-500',
    alipay_direct: 'bg-blue-400', wxpay_direct: 'bg-green-400',
    stripe: 'bg-purple-500',
  }
  return c[type] || 'bg-gray-400'
}

function rankClass(idx: number): string {
  if (idx === 0) return 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400'
  if (idx === 1) return 'bg-gray-200 text-gray-600 dark:bg-gray-700 dark:text-gray-300'
  if (idx === 2) return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400'
  return 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-gray-400'
}

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function sortedTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): [string, TopUserPaymentStats[]][] {
  return Object.entries(usersByCurrency).sort(([left], [right]) => left.localeCompare(right))
}

function hasTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): boolean {
  return Object.values(usersByCurrency).some(users => users.length > 0)
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}

async function loadDashboard() {
  loading.value = true
  try {
    const res = await adminPaymentAPI.getDashboard(days.value)
    stats.value = res.data
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

watch(days, () => loadDashboard())
onMounted(() => loadDashboard())
</script>
