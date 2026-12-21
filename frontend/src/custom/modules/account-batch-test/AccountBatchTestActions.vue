<template>
  <button
    v-if="selectedIds.length || visibleAccounts.length"
    type="button"
    class="btn btn-secondary btn-sm whitespace-nowrap"
    :disabled="sampling || opening"
    @click="openBatch"
  >
    <Icon name="play" size="sm" class="shrink-0" />
    {{ t(selectedIds.length ? 'admin.accounts.batchTest.actionSelected' : 'admin.accounts.batchTest.actionPage') }}
  </button>
  <form v-if="ungroupedFilters" class="flex items-center gap-1.5" @submit.prevent="openSample">
    <input
      v-model.number="sampleSize"
      type="number"
      min="1"
      :max="MAX_SAMPLE_SIZE"
      required
      class="input w-20 px-2 py-1 text-sm"
      :aria-label="t('admin.accounts.batchTest.sampleSize')"
      :disabled="sampling || opening"
    />
    <button type="submit" class="btn btn-secondary btn-sm whitespace-nowrap" :disabled="sampling || opening">
      {{ t(sampling ? 'common.loading' : 'admin.accounts.batchTest.sampleAction') }}
    </button>
  </form>
  <component
    v-if="session"
    :is="session.dialog"
    :targets="session.targets"
    :scope="session.scope"
    @close="close"
  />
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, shallowRef, watch, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import type { AccountTestFilters, AccountTestScope, AccountTestTarget } from './batchTest'

const MAX_SAMPLE_SIZE = 1000
const props = defineProps<{
  selectedIds: readonly number[]
  visibleAccounts: readonly AccountTestTarget[]
  ungroupedFilters?: AccountTestFilters
}>()
const emit = defineEmits<{ 'open-change': [open: boolean]; tested: [] }>()
const { t } = useI18n()
const app = useAppStore()
const session = shallowRef<{ dialog: Component; targets: AccountTestTarget[]; scope: AccountTestScope }>()
const sampleSize = ref<number | string>(50)
const sampling = ref(false)
const opening = ref(false)
let sampleRequest: AbortController | undefined
let disposed = false

async function open(targets: AccountTestTarget[], scope: AccountTestScope, signal?: AbortSignal) {
  if (opening.value || session.value) return
  opening.value = true
  try {
    const { default: dialog } = await import('./BatchTestDialog.vue')
    if (disposed || signal?.aborted) return
    session.value = { dialog, targets, scope }
    emit('open-change', true)
  } catch {
    if (!disposed && !signal?.aborted) app.showError(t('admin.accounts.batchTest.dialogFailed'))
  } finally {
    opening.value = false
  }
}

function openBatch() {
  const visible = new Map(props.visibleAccounts.map(account => [account.id, account]))
  const hasSelection = props.selectedIds.length > 0
  const targets = Array.from(hasSelection ? new Set(props.selectedIds) : visible.keys(), id => {
    const account = visible.get(id)
    return { id, name: account?.name ?? '', platform: account?.platform }
  })
  if (targets.length > 0) void open(targets, hasSelection ? 'selected' : 'page')
}

async function openSample() {
  if (!props.ungroupedFilters || sampling.value || opening.value || session.value) return
  const limit = Number(sampleSize.value)
  if (!Number.isInteger(limit) || limit < 1 || limit > MAX_SAMPLE_SIZE) return
  const filters = props.ungroupedFilters
  const request = new AbortController()
  sampleRequest = request
  sampling.value = true
  try {
    const { loadSampleTargets } = await import('./batchTest')
    const targets = await loadSampleTargets(limit, filters, request.signal)
    if (request.signal.aborted) return
    if (targets.length === 0) {
      app.showInfo(t('admin.accounts.batchTest.noTargets'))
      return
    }
    await open(targets, 'sample', request.signal)
  } catch {
    if (!request.signal.aborted) app.showError(t('admin.accounts.batchTest.targetsFailed'))
  } finally {
    if (sampleRequest === request) clearSampleRequest()
  }
}

function clearSampleRequest() {
  sampleRequest?.abort()
  sampleRequest = undefined
  sampling.value = false
}

function close(refreshAccounts: boolean) {
  session.value = undefined
  emit('open-change', false)
  if (refreshAccounts) emit('tested')
}

watch(() => props.ungroupedFilters, clearSampleRequest, { flush: 'sync' })
onBeforeUnmount(() => {
  disposed = true
  clearSampleRequest()
})
</script>
