<template>
  <BaseDialog :show="true" :title="t(`${ns}.title`)" width="wide" @close="close">
    <div class="space-y-4">
      <div>
        <p class="text-sm text-gray-600 dark:text-gray-300">{{ t(`${ns}.scope.${scope}`, { count: targets.length }) }}</p>
        <div class="mt-3 flex flex-wrap items-center justify-between gap-2 text-sm" role="status">
          <span class="font-medium tabular-nums text-gray-900 dark:text-gray-100">{{ t(`${ns}.progress`, { done: counts.finished, total: targets.length }) }}</span>
        </div>
        <progress
          class="mt-2 block h-2 w-full appearance-none overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600 [&::-moz-progress-bar]:rounded-full [&::-moz-progress-bar]:bg-primary-500 [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:rounded-full [&::-webkit-progress-value]:bg-primary-500"
          :value="counts.finished"
          :max="targets.length"
          :aria-label="t(`${ns}.progress`, { done: counts.finished, total: targets.length })"
        />
        <p v-if="sessionExpired" class="mt-2 text-sm text-red-700 dark:text-red-300" role="alert">
          {{ t(`${ns}.sessionExpired`) }}
        </p>
      </div>
      <div class="flex flex-wrap gap-2" role="group" :aria-label="t(`${ns}.filterLabel`)">
        <button
          v-for="filter in visibleFilters"
          :key="filter"
          type="button"
          class="rounded-lg border px-2.5 py-1.5 text-xs font-medium focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
          :class="resultFilter === filter
            ? 'border-primary-600 bg-primary-600 text-white'
            : 'border-gray-300 text-gray-700 hover:border-primary-500 dark:border-dark-500 dark:text-gray-200'"
          :aria-pressed="resultFilter === filter"
          @click="chooseFilter(filter)"
        >
          {{ t(`${ns}.filterCount`, { label: filterLabel(filter), count: counts[filter] }) }}
        </button>
      </div>
      <ul
        v-memo="[visibleRows, locale]"
        class="max-h-72 divide-y divide-gray-100 overflow-y-auto rounded-xl border border-gray-200 dark:divide-dark-600 dark:border-dark-600"
      >
        <li v-for="row in visibleRows" :key="row.id" class="px-3 py-2.5 sm:px-4">
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0">
              <p class="break-words text-sm font-medium text-gray-900 dark:text-gray-100">{{ row.name || `#${row.id}` }}</p>
              <p class="break-words text-xs text-gray-500 dark:text-gray-400">
                <template v-if="row.name">#{{ row.id }}</template><template v-if="row.platform"> · {{ row.platform }}</template><template v-if="row.model"> · {{ row.model }}</template>
              </p>
            </div>
            <span class="shrink-0 rounded-full px-2 py-0.5 text-xs font-medium" :class="statusStyle[row.status]">
              {{ row.result?.status === 'failed' ? failureLabel(row.result.code) : t(`${ns}.status.${row.status}`) }}
            </span>
          </div>
          <p v-if="row.result?.status === 'failed' && (row.result.message || showModelStage(row.result))" class="mt-1 break-words text-sm text-gray-600 dark:text-gray-300">
            <span v-if="showModelStage(row.result)">
              {{ t(`${ns}.modelStage`) }}<template v-if="row.result.message"> · </template>
            </span>
            {{ row.result.message }}
          </p>
        </li>
        <li v-if="visibleRows.length === 0" class="p-6 text-center text-sm text-gray-500 dark:text-gray-400">
          {{ t(`${ns}.noResults`) }}
        </li>
      </ul>
      <div v-if="resultPageCount > 1" class="flex flex-wrap items-center justify-end gap-2 text-sm text-gray-600 dark:text-gray-300">
        <span>{{ t(`${ns}.resultPage`, { page: currentResultPage, total: resultPageCount }) }}</span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="currentResultPage === 1" @click="resultPage = currentResultPage - 1">
          {{ t(`${ns}.previousPage`) }}
        </button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="currentResultPage === resultPageCount" @click="resultPage = currentResultPage + 1">
          {{ t(`${ns}.nextPage`) }}
        </button>
      </div>
    </div>
    <template #footer>
      <div class="flex flex-wrap justify-end gap-2">
        <button type="button" class="btn btn-secondary" @click="close">{{ t('common.close') }}</button>
        <button v-if="running" type="button" class="btn btn-warning" @click="stop">{{ t(`${ns}.stop`) }}</button>
        <button v-else type="button" class="btn btn-primary" @click="start">
          {{ t(`${ns}.${retryCount ? 'retry' : 'runAgain'}`, { count: retryCount }) }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { accountTestErrorCodes, runBatchTests, type AccountTestErrorCode, type AccountTestResult, type AccountTestScope, type AccountTestTarget } from './batchTest'
import { createBatchResults, type ResultFilter, type ResultStatus } from './batchResults'

const props = defineProps<{ targets: readonly AccountTestTarget[]; scope: AccountTestScope }>()
const emit = defineEmits<{ close: [refreshAccounts: boolean] }>()
const { t, locale } = useI18n()
const ns = 'admin.accounts.batchTest'
const results = createBatchResults(props.targets)
const { counts } = results
const running = ref(false)
const sessionExpired = ref(false)
const resultFilter = ref<ResultFilter>('all')
const resultPage = ref(1)
const RESULT_PAGE_SIZE = 50
let run: AbortController | undefined
let refreshAccounts = false
const statusStyle: Record<ResultStatus, string> = {
  pending: 'bg-gray-100 text-gray-600 dark:bg-dark-600 dark:text-gray-300',
  reading: 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-200',
  ready: 'bg-gray-100 text-gray-600 dark:bg-dark-600 dark:text-gray-300',
  running: 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-200',
  success: 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-200',
  failed: 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-200',
  skipped: 'bg-gray-100 text-gray-600 dark:bg-dark-600 dark:text-gray-300'
}
const retryCount = computed(() => counts.value.failed + counts.value.skipped)
const visibleFilters = computed<ResultFilter[]>(() => [
  'all', 'success', 'failed', ...(['skipped', ...accountTestErrorCodes] as const)
    .filter(code => counts.value[code] || resultFilter.value === code)
])
const resultPageCount = computed(() => Math.max(1, Math.ceil(counts.value[resultFilter.value] / RESULT_PAGE_SIZE)))
const currentResultPage = computed(() => Math.min(resultPage.value, resultPageCount.value))
const visibleRows = computed(() => results.page(resultFilter.value, currentResultPage.value, RESULT_PAGE_SIZE))

function chooseFilter(filter: ResultFilter) {
  resultFilter.value = filter
  resultPage.value = 1
}

function failureLabel(code: AccountTestErrorCode) {
  return t(`${ns}.category.${code}`)
}

function showModelStage(result: Extract<AccountTestResult, { status: 'failed' }>) {
  return result.phase === 'models' && !['noModels', 'noTestModel', 'modelLookupFailed'].includes(result.code)
}

function filterLabel(filter: ResultFilter) {
  if (filter === 'all' || filter === 'success' || filter === 'failed' || filter === 'skipped') return t(`${ns}.filter.${filter}`)
  return failureLabel(filter)
}

async function start() {
  if (running.value) return
  const batch = new AbortController()
  run = batch
  const queue = results.begin(retryCount.value > 0)
  chooseFilter('all')
  sessionExpired.value = false
  running.value = true

  await runBatchTests(queue, batch.signal, {
    reading: results.markReading,
    modelReady: results.markReady,
    testing(id, model) {
      results.markTesting(id, model)
      refreshAccounts = true
    },
    finished(target, result) {
      results.markFinished(target, result)
      if (result.status === 'failed' && result.code === 'sessionExpired') {
        sessionExpired.value = true
        stop()
      }
    }
  })
  if (run === batch) {
    run = undefined
    running.value = false
  }
}

function stop() {
  run?.abort()
  run = undefined
  running.value = false
  results.stop()
}

function cancelRequests() {
  run?.abort()
}

function close() {
  cancelRequests()
  emit('close', refreshAccounts)
}

onMounted(start)
onBeforeUnmount(cancelRequests)
</script>
