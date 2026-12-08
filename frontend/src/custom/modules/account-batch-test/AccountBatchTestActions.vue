<template>
  <button
    v-if="selectedIds.length"
    type="button"
    class="btn btn-secondary btn-sm whitespace-nowrap"
    :disabled="sampling"
    @click="openSelected"
  >
    <Icon name="play" size="sm" class="shrink-0" />
    {{ t('admin.accounts.batchTest.action') }}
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
      :disabled="sampling"
    />
    <button type="submit" class="btn btn-secondary btn-sm whitespace-nowrap" :disabled="sampling">
      {{ t(sampling ? 'common.loading' : 'admin.accounts.batchTest.sampleAction') }}
    </button>
  </form>
  <BatchTestDialog
    v-if="session"
    :targets="session.targets"
    :scope="session.scope"
    @close="close"
  />
</template>

<script setup lang="ts">
import { defineAsyncComponent, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import type { AccountTestFilters, AccountTestTarget } from './batchTest'

const MAX_SAMPLE_SIZE = 1000
const BatchTestDialog = defineAsyncComponent(() => import('./BatchTestDialog.vue'))
const props = defineProps<{
  selectedIds: readonly number[]
  visibleAccounts: readonly AccountTestTarget[]
  ungroupedFilters?: AccountTestFilters
}>()
const emit = defineEmits<{ 'open-change': [open: boolean]; tested: [] }>()
const { t } = useI18n()
const app = useAppStore()
const session = shallowRef<{ targets: AccountTestTarget[]; scope: 'selected' | 'sample' }>()
const sampleSize = ref<number | string>(50)
const sampling = ref(false)
let sampleRequest: AbortController | undefined

function open(targets: AccountTestTarget[], scope: 'selected' | 'sample') {
  session.value = { targets, scope }
  emit('open-change', true)
}

function openSelected() {
  const visible = new Map(props.visibleAccounts.map(account => [account.id, account]))
  const targets = Array.from(new Set(props.selectedIds), id => {
    const account = visible.get(id)
    return { id, name: account?.name ?? '', platform: account?.platform }
  })
  if (targets.length > 0) open(targets, 'selected')
}

async function openSample() {
  if (!props.ungroupedFilters || sampling.value) return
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
    open(targets, 'sample')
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
onBeforeUnmount(clearSampleRequest)
</script>
