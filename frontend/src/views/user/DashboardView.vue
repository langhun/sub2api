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
      <div v-else-if="loadingStats" class="space-y-4" role="status" :aria-label="t('common.loading')">
        <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
          <div v-for="i in 4" :key="'row1-' + i" class="card p-4">
            <div class="flex items-start gap-3">
              <div class="skeleton h-10 w-10 shrink-0 rounded-xl"></div>
              <div class="min-w-0 flex-1 space-y-2">
                <div class="skeleton h-3.5 w-16"></div>
                <div class="skeleton h-6 w-24"></div>
                <div class="skeleton h-3 w-28"></div>
              </div>
            </div>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
          <div v-for="i in 4" :key="'row2-' + i" class="card p-4">
            <div class="flex items-start gap-3">
              <div class="skeleton h-10 w-10 shrink-0 rounded-xl"></div>
              <div class="min-w-0 flex-1 space-y-2">
                <div class="skeleton h-3.5 w-16"></div>
                <div class="skeleton h-6 w-24"></div>
                <div class="skeleton h-3 w-28"></div>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div v-if="statsFailed" class="card flex flex-wrap items-center justify-between gap-3 border-red-200/80 bg-red-50/80 p-4 dark:border-red-900/50 dark:bg-red-900/20">
        <span role="alert" class="text-sm font-medium text-red-700 dark:text-red-300">{{ t('common.loadFailed') }}</span>
        <button type="button" class="btn btn-secondary btn-sm" @click="loadStats">{{ t('common.tryAgain') }}</button>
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
