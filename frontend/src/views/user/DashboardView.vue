<template>
  <AppLayout>
    <div class="min-w-0 space-y-6" data-glass-content>
      <UserDashboardStats
        v-if="stats"
        :stats="stats"
        :balance="user?.balance || 0"
        :is-simple="authStore.isSimpleMode"
        :platform-quotas="platformQuotas"
      />
      <div v-else-if="loadingStats" class="flex items-center justify-center py-8">
        <LoadingSpinner />
      </div>
      <div v-if="statsFailed" class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-gray-200 p-4 dark:border-gray-700">
        <span role="alert" class="text-sm text-gray-700 dark:text-gray-300">{{ t('common.loadFailed') }}</span>
        <button type="button" class="btn btn-secondary" @click="loadStats">{{ t('common.tryAgain') }}</button>
      </div>
      <UserDashboardCharts
        v-model:startDate="startDate"
        v-model:endDate="endDate"
        v-model:granularity="granularity"
        :loading-trend="loadingTrend"
        :loading-models="loadingModels"
        :trend="trendData"
        :models="modelStats"
        @dateRangeChange="loadCharts"
        @granularityChange="loadTrendOnly"
        @refresh="refreshAll"
      />
      <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div class="lg:col-span-2">
          <UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" />
        </div>
        <div class="lg:col-span-1"><UserDashboardQuickActions /></div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { getMyPlatformQuotas } from '@/api/user'
import { formatDateLocalInput } from '@/utils/format'

const { t } = useI18n()
const authStore = useAuthStore()
const user = computed(() => authStore.user)
const stats = ref<UserStatsType | null>(null)
const loadingStats = ref(true)
const statsFailed = ref(false)
const loadingUsage = ref(true)
const loadingTrend = ref(true)
const loadingModels = ref(true)
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)

function lastSevenDays() {
  const end = new Date()
  const start = new Date(end)
  start.setDate(start.getDate() - 6)
  return { start_date: formatDateLocalInput(start), end_date: formatDateLocalInput(end) }
}

const initialRange = lastSevenDays()
const startDate = ref(initialRange.start_date)
const endDate = ref(initialRange.end_date)
const granularity = ref('day')
let trendRequest = 0
let modelsRequest = 0

async function loadStats() {
  loadingStats.value = true
  statsFailed.value = false
  try {
    stats.value = await usageAPI.getDashboardStats()
  } catch (error) {
    statsFailed.value = true
    console.error('Failed to load dashboard stats:', error)
  } finally {
    loadingStats.value = false
  }
}

async function loadTrendOnly() {
  const request = ++trendRequest
  loadingTrend.value = true
  try {
    const result = await usageAPI.getDashboardTrend({
      start_date: startDate.value,
      end_date: endDate.value,
      granularity: granularity.value === 'hour' ? 'hour' : 'day'
    })
    if (request === trendRequest) trendData.value = result.trend ?? []
  } catch (error) {
    if (request === trendRequest) console.error('Failed to load dashboard trend:', error)
  } finally {
    if (request === trendRequest) loadingTrend.value = false
  }
}

async function loadModels() {
  const request = ++modelsRequest
  loadingModels.value = true
  try {
    const result = await usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value })
    if (request === modelsRequest) modelStats.value = result.models ?? []
  } catch (error) {
    if (request === modelsRequest) console.error('Failed to load dashboard models:', error)
  } finally {
    if (request === modelsRequest) loadingModels.value = false
  }
}

function loadCharts() {
  void loadTrendOnly()
  void loadModels()
}

async function loadRecent() {
  loadingUsage.value = true
  try {
    const result = await usageAPI.query({ ...lastSevenDays(), page: 1, page_size: 5 })
    recentUsage.value = result.items
  } catch (error) {
    console.error('Failed to load recent usage:', error)
  } finally {
    loadingUsage.value = false
  }
}

async function loadPlatformQuotas() {
  try {
    const data = await getMyPlatformQuotas()
    platformQuotas.value = data.platform_quotas ?? []
  } catch (error) {
    console.warn('Failed to load platform quotas:', error)
    platformQuotas.value = []
  }
}

function refreshAll() {
  void loadStats()
  loadCharts()
  void loadRecent()
  void loadPlatformQuotas()
  void authStore.refreshUser().catch(error => console.warn('Failed to refresh dashboard user:', error))
}

onMounted(refreshAll)
</script>
