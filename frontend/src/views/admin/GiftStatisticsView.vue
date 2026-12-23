<template>
  <AppLayout>
    <div class="space-y-4 text-gray-900 dark:text-gray-100">
      <div class="lg:hidden">
        <h1 class="text-2xl font-bold tracking-tight">{{ tr('title') }}</h1>
        <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ tr('description') }}</p>
      </div>

      <div class="card flex flex-wrap items-end gap-3 p-3 sm:items-center">
        <label class="flex items-center gap-2 text-sm">{{ tr('period') }}
          <select v-model="period" class="input w-auto">
            <option value="all">{{ tr('allHistory') }}</option>
            <option value="30">{{ tr('last30') }}</option>
            <option value="7">{{ tr('last7') }}</option>
            <option value="custom">{{ tr('customRange') }}</option>
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm">{{ tr('source') }}
          <select v-model="source" class="input w-auto">
            <option value="">{{ tr('allSources') }}</option>
            <option v-for="item in sources" :key="item.key" :value="item.key">{{ tr('sources.' + item.key) }}</option>
          </select>
        </label>
        <template v-if="period === 'custom'">
          <label class="text-sm">{{ tr('from') }} <input v-model="customFrom" type="date" class="input w-auto" :max="customTo || undefined" /></label>
          <label class="text-sm">{{ tr('to') }} <input v-model="customTo" type="date" class="input w-auto" :min="customFrom || undefined" /></label>
        </template>
        <div class="ml-auto flex items-center gap-3">
          <span class="text-xs text-gray-500 dark:text-dark-400">{{ tr('reportUnits') }}</span>
          <RouterLink class="btn btn-secondary" to="/admin/users"><Icon name="users" size="sm" />{{ t('admin.users.title') }}</RouterLink>
        </div>
      </div>

      <div v-if="reportError || invalidRange" class="card flex items-center justify-between gap-3 p-4 text-sm text-red-700 dark:text-red-300" role="alert">
        {{ invalidRange ? tr('invalidRange') : reportError }}
        <button v-if="!invalidRange" class="btn btn-secondary btn-sm" type="button" @click="revision++">{{ tr('retry') }}</button>
      </div>
      <div v-if="loading" class="card p-5 text-sm text-gray-500 dark:text-dark-400" role="status">{{ t('common.loading') }}</div>

      <template v-if="report && !invalidRange">
        <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <article v-for="metric in metrics" :key="metric.key" class="card min-w-0 p-4" :class="metric.key === 'granted' && 'border-primary-200 bg-primary-50 dark:border-primary-800 dark:bg-primary-950'">
            <h2 class="text-sm font-medium text-gray-600 dark:text-dark-300">{{ tr(metric.key) }}</h2>
            <p class="mt-2 break-all text-xl font-bold tabular-nums sm:text-2xl">{{ metric.value }}</p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ tr(metric.key + 'Help') }}</p>
          </article>
        </div>

        <div class="grid gap-4 xl:grid-cols-[minmax(16rem,0.72fr)_minmax(0,1.28fr)]">
          <section class="card flex flex-col px-4 py-4">
            <h2 class="font-semibold">{{ tr('bySource') }}</h2>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ tr('bySourceHelp') }}</p>
            <div class="my-2 flex flex-1 flex-col justify-evenly gap-1">
              <button v-for="item in sources" :key="item.key" type="button" :aria-pressed="source === item.key" class="w-full rounded-lg border border-transparent px-2 py-2.5 text-left hover:bg-gray-50 dark:hover:bg-dark-700" :class="source === item.key && '!border-primary-200 bg-primary-50 dark:!border-primary-800 dark:bg-primary-950'" @click="source = source === item.key ? '' : item.key">
                <span class="flex justify-between gap-3 text-sm"><span>{{ tr('sources.' + item.key) }}</span><strong class="tabular-nums">{{ money(report.sources[item.key] ?? '0') }}</strong></span>
                <span aria-hidden="true" class="mt-2 block h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-600"><span class="block h-full rounded-full" :class="item.color" :style="{ width: share(item.key) + '%' }"></span></span>
              </button>
            </div>
            <div class="flex justify-between gap-2 border-t pt-3 text-xs text-gray-500 dark:border-dark-600 dark:text-dark-400">
              <span>{{ tr('luckLoss') }}</span><strong class="tabular-nums">{{ money(report.luck_loss) }}</strong>
            </div>
          </section>

          <section class="card min-w-0 overflow-hidden">
            <div class="flex flex-wrap items-center justify-between gap-3 p-4">
              <div><h2 class="font-semibold">{{ tr('byUser') }}</h2><p class="text-xs text-gray-500 dark:text-dark-400">{{ tr('byUserHelp') }}</p></div>
              <input v-model.trim="search" type="search" maxlength="200" class="input w-full sm:w-52" :placeholder="tr('search')" :aria-label="tr('search')" />
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-left text-sm">
                <caption class="sr-only">{{ tr('byUser') }}</caption>
                <thead class="whitespace-nowrap bg-gray-50 text-xs text-gray-600 dark:bg-dark-700 dark:text-dark-300">
                  <tr><th scope="col" class="px-4 py-3">{{ tr('user') }}</th><th v-for="key in amountKeys" :key="key" scope="col" class="px-3 py-3 text-right">{{ tr(key) }}</th><th scope="col" class="px-4 py-3">{{ t('common.actions') }}</th></tr>
                </thead>
                <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
                  <tr v-for="user in report.users" :key="user.id">
                    <td class="px-4 py-2.5"><span class="block max-w-52 truncate font-medium" :title="userLabel(user)">{{ userLabel(user) }}</span><span class="block text-xs text-gray-500 dark:text-dark-400">ID {{ user.id }}</span></td>
                    <td v-for="key in amountKeys" :key="key" class="whitespace-nowrap px-3 py-2.5 text-right tabular-nums" :class="key === 'net' && 'font-semibold'">{{ money(user[key]) }}</td>
                    <td class="px-4 py-2.5"><button type="button" class="whitespace-nowrap font-medium text-primary-700 hover:underline dark:text-primary-300" @click="openDetail(user)">{{ tr('details') }} ›</button></td>
                  </tr>
                  <tr v-if="report.users.length === 0"><td colspan="5" class="px-4 py-9 text-center text-gray-500 dark:text-dark-400">{{ tr('empty') }}</td></tr>
                </tbody>
              </table>
            </div>
            <Pagination v-if="report.user_count > 0" v-model:page="page" v-model:page-size="pageSize" :total="report.user_count" />
          </section>
        </div>

        <div class="flex flex-wrap items-start justify-between gap-3 rounded-xl border border-primary-100 bg-primary-50 p-3 text-sm dark:border-primary-900 dark:bg-primary-950">
          <div>
            <p>{{ tr('coverageShort', { normal: report.coverage.normal_from ?? '—', luck: report.coverage.luck_from ?? '—', online: report.coverage.online_from ?? '—' }) }}</p>
            <p v-if="report.coverage.unknown_refunds || report.coverage.disputed_orders" class="mt-1 text-amber-800 dark:text-amber-300">{{ tr('coverageGaps', { refunds: report.coverage.unknown_refunds, orders: report.coverage.disputed_orders }) }}</p>
          </div>
          <button type="button" class="font-semibold text-primary-700 hover:underline dark:text-primary-300" @click="coverageOpen = true">{{ tr('coverageButton') }} ›</button>
        </div>
      </template>
    </div>

    <BaseDialog :show="coverageOpen" :title="tr('coverageTitle')" @close="coverageOpen = false">
      <div class="space-y-3 text-sm text-gray-700 dark:text-dark-200">
        <p>{{ tr('coverageCheckin') }}</p><p>{{ tr('coverageOnline') }}</p>
        <p>{{ tr('coverageAdmin', { from: report?.coverage.admin_from ?? tr('noRecordedGifts') }) }}</p><p>{{ tr('coverageRefunds') }}</p>
      </div>
    </BaseDialog>

    <BaseDialog :show="selectedUser !== null" :title="tr('detailTitle')" placement="right" @close="selectedUser = null">
      <div v-if="selectedUser" class="space-y-3">
        <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-700"><strong class="block break-all">{{ userLabel(selectedUser) }}</strong><span class="text-xs text-gray-500 dark:text-dark-400">ID {{ selectedUser.id }} · {{ source ? tr('sources.' + source) : tr('allSources') }}</span></div>
        <p v-if="detailLoading" class="text-sm" role="status">{{ t('common.loading') }}</p>
        <p v-if="detailError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ detailError }}</p>
        <template v-if="detail">
          <dl class="grid grid-cols-3 gap-2">
            <div v-for="key in amountKeys" :key="key" class="rounded-xl bg-primary-50 p-2 dark:bg-primary-950"><dt class="text-xs">{{ tr(key) }}</dt><dd class="break-all font-semibold tabular-nums">{{ money(detail.totals[key]) }}</dd></div>
          </dl>
          <div class="divide-y divide-gray-100 rounded-xl border border-gray-200 dark:divide-dark-700 dark:border-dark-600">
            <div v-for="item in detail.items" :key="item.reference" class="p-3 text-sm">
              <div class="flex justify-between gap-2"><strong>{{ tr('sources.' + item.source) }}</strong><strong class="tabular-nums">{{ money(item.amount, true) }}</strong></div>
              <div class="mt-0.5 flex flex-wrap items-center justify-between gap-1 text-xs text-gray-500 dark:text-dark-400"><span>{{ dateTime(item.occurred_at) }} · {{ item.reference }}</span><span>{{ tr('kinds.' + item.kind) }}</span></div>
              <p v-if="item.principal !== null || item.notes || item.kind === 'recovery'" class="mt-1 break-words text-xs text-gray-500 dark:text-dark-400">
                <span v-if="item.principal !== null">{{ tr('principalShort') }} {{ money(item.principal) }} </span>
                <span v-if="item.kind === 'recovery' && item.original_id !== null">{{ tr('originalReference') }} {{ item.source === 'admin' ? 'A-' : 'P-' }}{{ item.original_id }} </span>
                {{ item.notes }}
              </p>
              <button v-if="!selectedUser.deleted && item.reversible && item.reversible !== '0'" type="button" class="mt-2 text-xs font-semibold text-primary-700 hover:underline dark:text-primary-300" @click="openReversal(item)">{{ tr('reverseTitle') }}</button>
            </div>
            <p v-if="detail.items.length === 0" class="p-6 text-center text-sm text-gray-500 dark:text-dark-400">{{ tr('emptyDetail') }}</p>
          </div>
          <Pagination v-if="detail.count > detailPageSize" v-model:page="detailPage" :page-size="detailPageSize" :total="detail.count" :show-page-size-selector="false" />
          <p v-if="detail.totals.luck_loss !== '0'" class="text-xs text-gray-500 dark:text-dark-400">{{ tr('luckLoss') }} {{ money(detail.totals.luck_loss) }}</p>
        </template>
      </div>
    </BaseDialog>

    <BaseDialog :show="reversal !== null" :title="tr('reverseTitle')" :z-index="60" width="narrow" :show-close-button="!reversing" :close-on-escape="!reversing" @close="reversal = null">
      <form v-if="reversal" id="gift-reversal-form" class="space-y-3" @submit.prevent="submitReversal">
        <p class="text-sm">{{ tr('reverseHelp', { amount: money(reversal.reversible ?? '0') }) }}</p>
        <label class="input-label">{{ tr('reverseAmount') }}<input v-model.trim="reversalAmount" required inputmode="decimal" class="input mt-1" :disabled="reversing" /></label>
        <label class="input-label">{{ tr('reverseReason') }}<input v-model.trim="reversalNotes" required maxlength="200" class="input mt-1" :disabled="reversing" /></label>
      </form>
      <template #footer><button type="button" class="btn btn-secondary" :disabled="reversing" @click="reversal = null">{{ t('common.cancel') }}</button><button type="submit" form="gift-reversal-form" class="btn btn-danger" :disabled="!canReverse || reversing">{{ tr('confirmReverse') }}</button></template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getGiftStatistics, getUserGiftStatistics, reverseRechargeGift, type GiftEvent, type GiftSource, type GiftStatistics, type GiftUser, type UserGiftStatistics } from '@/api/admin/giftStatistics'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatGiftAmount as money, giftAmountDecimal, newGiftRequestKey, parseGiftAmount } from '@/utils/giftAmount'

const { t, locale } = useI18n()
const tr = (key: string, params: Record<string, string | number> = {}) => t('admin.giftStatistics.' + key, params)
const app = useAppStore()
const amountKeys = ['granted', 'recovered', 'net'] as const
const period = ref<'all' | '30' | '7' | 'custom'>('all')
const source = ref<GiftSource | ''>('')
const customFrom = ref('')
const customTo = ref('')
const invalidRange = computed(() => period.value === 'custom' && !!customFrom.value && !!customTo.value && customFrom.value > customTo.value)
const search = ref('')
const query = ref('')
const page = ref(1)
const pageSize = ref(10)
const revision = ref(0)
const report = ref<GiftStatistics | null>(null)
const reportError = ref('')
const loading = ref(false)
const coverageOpen = ref(false)
const selectedUser = ref<GiftUser | null>(null)
const detail = ref<UserGiftStatistics | null>(null)
const detailError = ref('')
const detailLoading = ref(false)
const detailPage = ref(1)
const detailPageSize = 10
const reversal = ref<GiftEvent | null>(null)
const reversalAmount = ref('')
const reversalNotes = ref('')
const reversing = ref(false)
const reversalAttempts = new Map<string, string>()

const allSources: { key: GiftSource; color: string }[] = [
  { key: 'normal', color: 'bg-primary-500' }, { key: 'luck', color: 'bg-violet-500' },
  { key: 'blindbox', color: 'bg-sky-500' }, { key: 'online', color: 'bg-emerald-500' },
  { key: 'admin', color: 'bg-amber-500' },
]
const sources = computed(() => allSources.filter(item => item.key !== 'blindbox' || source.value === 'blindbox' || Number(report.value?.sources.blindbox ?? 0) > 0))
const metrics = computed(() => [
  ...amountKeys.map(key => ({ key, value: report.value ? money(report.value.totals[key]) : '—' })),
  { key: 'users', value: report.value?.totals.users.toLocaleString(locale.value) ?? '—' },
])

function reportDay(daysAgo: number) {
  return new Date(Date.now() + (8 * 60 - daysAgo * 24 * 60) * 60_000).toISOString().slice(0, 10)
}

const periodFilter = computed(() => {
  if (period.value === 'all') return {}
  if (period.value === 'custom') return { from: customFrom.value || undefined, to: customTo.value || undefined }
  return { from: reportDay(Number(period.value) - 1), to: reportDay(0) }
})

watch(search, (value, _, onCleanup) => {
  const timer = setTimeout(() => { query.value = value }, 250)
  onCleanup(() => clearTimeout(timer))
})
watch([periodFilter, source, query, pageSize], () => { page.value = 1; detailPage.value = 1 }, { flush: 'sync' })

watch([periodFilter, source, query, page, pageSize, revision], (_, __, onCleanup) => {
  const params = { ...periodFilter.value, source: source.value || undefined, search: query.value, page: page.value, page_size: pageSize.value }
  if (invalidRange.value) { loading.value = false; return }
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  loading.value = true
  reportError.value = ''
  void getGiftStatistics(params, controller.signal).then(data => {
    if (!controller.signal.aborted) report.value = data
  }).catch(error => {
    if (!controller.signal.aborted) { report.value = null; reportError.value = extractApiErrorMessage(error, t('common.error')) }
  }).finally(() => { if (!controller.signal.aborted) loading.value = false })
}, { immediate: true })

watch([selectedUser, periodFilter, source, detailPage, revision], (_, __, onCleanup) => {
  const user = selectedUser.value
  const params = { ...periodFilter.value, source: source.value || undefined, page: detailPage.value, page_size: detailPageSize }
  if (!user) return
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  detailLoading.value = true
  detailError.value = ''
  void getUserGiftStatistics(user.id, params, controller.signal).then(data => {
    if (!controller.signal.aborted) detail.value = data
  }).catch(error => {
    if (!controller.signal.aborted) { detail.value = null; detailError.value = extractApiErrorMessage(error, t('common.error')) }
  }).finally(() => { if (!controller.signal.aborted) detailLoading.value = false })
})

function share(key: GiftSource) {
  if (!report.value) return 0
  const total = Object.values(report.value.sources).reduce((sum, value) => sum + Number(value), 0)
  return total > 0 ? Number(report.value.sources[key] ?? 0) / total * 100 : 0
}

const userLabel = (user: GiftUser) => user.deleted ? tr('deletedUser') : user.username || user.email || String(user.id)
const dateTime = (value: string) => new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Shanghai' }).format(new Date(value))

function openDetail(user: GiftUser) {
  detail.value = null
  detailPage.value = 1
  selectedUser.value = user
}

const reversalValue = computed(() => parseGiftAmount(reversalAmount.value))
const canReverse = computed(() => {
  const remaining = parseGiftAmount(reversal.value?.reversible ?? '0')
  return reversalValue.value !== null && reversalValue.value > 0n && remaining !== null && reversalValue.value <= remaining && !!reversalNotes.value
})

function openReversal(item: GiftEvent) {
  reversal.value = item
  reversalAmount.value = item.reversible ?? ''
  reversalNotes.value = ''
  reversalAttempts.clear()
}

async function submitReversal() {
  const id = reversal.value?.original_id
  if (!id || reversalValue.value === null || !canReverse.value || reversing.value) return
  const amount = giftAmountDecimal(reversalValue.value)
  const notes = reversalNotes.value
  const intent = JSON.stringify([id, amount, notes])
  const key = reversalAttempts.get(intent) ?? newGiftRequestKey()
  reversalAttempts.set(intent, key)
  reversing.value = true
  try {
    await reverseRechargeGift(id, amount, notes, key)
    reversal.value = null
    revision.value++
    app.showSuccess(t('common.success'))
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    reversing.value = false
  }
}
</script>
