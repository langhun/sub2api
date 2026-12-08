<template>
  <BaseDialog :show="true" :title="t(`${ns}.title`)" width="wide" @close="close">
    <div class="space-y-4">
      <div>
        <p class="text-sm text-gray-600 dark:text-gray-300">{{ t(`${ns}.scope.${scope}`, { count: targets.length }) }}</p>
        <div class="mt-3 flex flex-wrap items-center justify-between gap-2 text-sm" role="status">
          <span class="font-medium text-gray-900 dark:text-gray-100">{{ t(`${ns}.progress`, { done: counts.finished, total: targets.length }) }}</span>
          <span class="flex flex-wrap gap-x-3 gap-y-1 tabular-nums">
            <span class="text-green-700 dark:text-green-300">{{ t(`${ns}.passed`, { count: counts.success }) }}</span>
            <span class="text-red-700 dark:text-red-300">{{ t(`${ns}.failed`, { count: counts.failed }) }}</span>
            <span v-if="counts.skipped" class="text-gray-600 dark:text-gray-300">{{ t(`${ns}.skipped`, { count: counts.skipped }) }}</span>
          </span>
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
      <div class="flex flex-wrap items-end gap-3 rounded-xl border border-gray-200 p-3 dark:border-dark-600">
        <div class="min-w-0 flex-1 basis-48">
          <label for="account-batch-test-model" class="input-label">{{ t(`${ns}.model`) }}</label>
          <select id="account-batch-test-model" v-model="modelId" class="input w-full" :disabled="running">
            <option value="">{{ t(`${ns}.defaultModel`) }}</option>
            <option v-for="model in commonModels" :key="model.id" :value="model.id">{{ model.display_name || model.id }}</option>
          </select>
        </div>
        <div class="w-24">
          <label for="account-batch-test-concurrency" class="input-label">{{ t(`${ns}.concurrency`) }}</label>
          <input
            id="account-batch-test-concurrency"
            v-model.number="concurrency"
            class="input w-full tabular-nums"
            type="number"
            min="1"
            :max="MAX_CONCURRENCY"
            :disabled="running"
            @blur="concurrency = effectiveConcurrency"
          />
        </div>
        <button
          v-if="!commonModels.length"
          type="button"
          class="btn btn-secondary btn-sm mb-1"
          :disabled="running || modelState === 'loading'"
          @click="findModels"
        >
          {{ t(modelState === 'loading' ? 'common.loading' : `${ns}.loadModels`) }}
        </button>
        <p v-if="modelState === 'empty' || modelState === 'error'" class="basis-full text-sm text-gray-600 dark:text-gray-300" role="status">
          {{ t(`${ns}.${modelState === 'empty' ? 'noCommonModels' : 'modelsFailed'}`) }}
        </p>
      </div>
      <div class="flex flex-wrap gap-2">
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
          {{ t(`${ns}.filter.${filter}`, { count: counts[filter] }) }}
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
                <template v-if="row.name">#{{ row.id }}</template><template v-if="row.platform"> · {{ row.platform }}</template><template v-if="row.result?.status === 'success' && row.result.model"> · {{ row.result.model }}</template>
              </p>
            </div>
            <span class="shrink-0 rounded-full px-2 py-0.5 text-xs font-medium" :class="statusStyle[row.status]">
              {{ t(`${ns}.status.${row.status}`) }}
            </span>
          </div>
          <p v-if="row.result && resultMessage(row.result)" class="mt-1 whitespace-pre-wrap break-words text-sm text-gray-700 dark:text-gray-300">
            {{ resultMessage(row.result) }}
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
          {{ t(`${ns}.${!hasRun ? 'start' : retryCount ? 'retry' : 'runAgain'}`, { count: retryCount }) }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { ClaudeModel } from '@/types'
import { DEFAULT_CONCURRENCY, MAX_CONCURRENCY, loadCommonModels, readAccountTest, runWithConcurrency, type AccountTestResult, type AccountTestTarget } from './batchTest'
import { createBatchResults, type ResultFilter, type ResultStatus } from './batchResults'

const props = defineProps<{ targets: readonly AccountTestTarget[]; scope: 'selected' | 'sample' }>()
const emit = defineEmits<{ close: [refreshAccounts: boolean] }>()
const { t, locale } = useI18n()
const ns = 'admin.accounts.batchTest'
const results = createBatchResults(props.targets)
const { counts } = results
const concurrency = ref<number | string>(DEFAULT_CONCURRENCY)
const effectiveConcurrency = computed(() =>
  Math.min(MAX_CONCURRENCY, Math.max(1, Math.trunc(Number(concurrency.value)) || 1))
)
const commonModels = ref<ClaudeModel[]>([])
const modelId = ref('')
const modelState = ref<'idle' | 'loading' | 'loaded' | 'empty' | 'error'>('idle')
const running = ref(false)
const hasRun = ref(false)
const sessionExpired = ref(false)
const resultFilter = ref<ResultFilter>('all')
const resultPage = ref(1)
const RESULT_PAGE_SIZE = 50
let run: AbortController | undefined
let modelRequest: AbortController | undefined
let refreshAccounts = false
const statusStyle: Record<ResultStatus, string> = {
  pending: 'bg-gray-100 text-gray-600 dark:bg-dark-600 dark:text-gray-300',
  running: 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-200',
  success: 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-200',
  failed: 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-200',
  skipped: 'bg-gray-100 text-gray-600 dark:bg-dark-600 dark:text-gray-300'
}
const retryCount = computed(() => counts.value.failed + counts.value.skipped)
const visibleFilters = computed<ResultFilter[]>(() => [
  'all', 'failed', ...(['401', '429'] as const).filter(code => counts.value[code] || resultFilter.value === code)
])
const resultPageCount = computed(() => Math.max(1, Math.ceil(counts.value[resultFilter.value] / RESULT_PAGE_SIZE)))
const currentResultPage = computed(() => Math.min(resultPage.value, resultPageCount.value))
const visibleRows = computed(() => results.page(resultFilter.value, currentResultPage.value, RESULT_PAGE_SIZE))

function chooseFilter(filter: ResultFilter) {
  resultFilter.value = filter
  resultPage.value = 1
}

function resultMessage(result: AccountTestResult) {
  if (result.status === 'failed' && result.reason === 'sessionExpired') return 'HTTP 401'
  return result.message || (result.status === 'failed' ? t(`${ns}.${result.reason ?? 'requestFailed'}`) : '')
}

async function findModels() {
  const request = new AbortController()
  modelRequest = request
  modelState.value = 'loading'
  try {
    const models = await loadCommonModels(props.targets, request.signal)
    if (request.signal.aborted) return
    commonModels.value = models
    modelState.value = models.length > 0 ? 'loaded' : 'empty'
  } catch {
    if (!request.signal.aborted) modelState.value = 'error'
  } finally {
    if (modelRequest === request) modelRequest = undefined
  }
}

async function start() {
  if (running.value) return
  if (modelRequest) {
    modelRequest.abort()
    modelRequest = undefined
    modelState.value = 'idle'
  }
  const batch = new AbortController()
  run = batch
  const queue = results.begin(hasRun.value && retryCount.value > 0)
  const model = modelId.value
  chooseFilter('all')
  sessionExpired.value = false
  running.value = true
  hasRun.value = true

  await runWithConcurrency(queue, effectiveConcurrency.value, batch.signal, async target => {
    results.markRunning(target.id)
    const request = new AbortController()
    const cancel = () => request.abort()
    batch.signal.addEventListener('abort', cancel, { once: true })
    const timer = setTimeout(cancel, 90_000)
    try {
      const result = await readAccountTest(target.id, model, request.signal)
      if (!batch.signal.aborted) {
        results.markFinished(target, result)
        // Only an account result from the handler can have changed its runtime state.
        if (result.status === 'success' || result.reason === 'requestFailed') refreshAccounts = true
        if (result.status === 'failed' && result.reason === 'sessionExpired') {
          sessionExpired.value = true
          stop()
        }
      }
    } catch {
      if (!batch.signal.aborted) {
        results.markFinished(target, { status: 'failed', code: 'other', reason: request.signal.aborted ? 'timedOut' : 'requestFailed' })
      }
    } finally {
      clearTimeout(timer)
      batch.signal.removeEventListener('abort', cancel)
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
  modelRequest?.abort()
}

function close() {
  cancelRequests()
  emit('close', refreshAccounts)
}

onBeforeUnmount(cancelRequests)
</script>
