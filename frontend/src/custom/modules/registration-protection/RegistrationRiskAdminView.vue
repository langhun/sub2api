<template>
  <AppLayout>
    <div class="min-w-0 space-y-6" data-glass-content>
      <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">{{ t('admin.registrationRisk.title') }}</h1>
          <p class="mt-1 max-w-3xl text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.description') }}</p>
        </div>
        <button type="button" class="btn btn-secondary inline-flex items-center gap-2 self-start" :disabled="loading || loadingMore || saving || dialog.show" @click="load()">
          <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
          {{ t('admin.registrationRisk.refresh') }}
        </button>
      </div>

      <div v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300">
        {{ errorMessage }}
      </div>

      <section ref="manualCheckinSection" class="card space-y-4 p-4">
        <div>
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.registrationRisk.manualCheckinTitle') }}</h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.manualCheckinDescription') }}</p>
        </div>
        <div class="flex flex-col gap-2 sm:flex-row">
          <label class="sr-only" for="manual-risk-user">{{ t('admin.registrationRisk.searchUser') }}</label>
          <input id="manual-risk-user" v-model.trim="searchQuery" class="input min-w-0 flex-1" :placeholder="t('admin.registrationRisk.searchPlaceholder')" @keyup.enter="searchManualUser" />
          <button type="button" class="btn btn-secondary inline-flex items-center justify-center gap-2" :disabled="manualSearching || saving || !searchQuery" @click="searchManualUser">
            <Icon :name="manualSearching ? 'refresh' : 'search'" size="sm" :class="manualSearching ? 'animate-spin' : ''" />
            {{ t('admin.registrationRisk.searchUser') }}
          </button>
        </div>
        <div v-if="manualSearchError" class="text-sm text-red-600 dark:text-red-400">{{ manualSearchError }}</div>
        <div v-if="manualUser" class="space-y-3 border-t border-gray-100 pt-4 dark:border-dark-700">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
            <span class="font-semibold text-gray-900 dark:text-white">#{{ manualUser.user_id }}</span>
            <span class="break-all text-gray-600 dark:text-gray-300">{{ manualUser.email }}</span>
            <span v-if="manualUser.manual_checkin_blocked" class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">{{ t('admin.registrationRisk.manualCheckinBlocked') }}</span>
            <span v-if="manualReviewContext?.event_only" class="rounded bg-amber-100 px-2 py-1 text-xs font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-300">{{ t('admin.registrationRisk.eventOnly') }}</span>
          </div>
          <div v-if="manualReviewContext" class="space-y-2 text-xs text-gray-600 dark:text-gray-300">
            <p><span class="font-medium">{{ t('admin.registrationRisk.signals') }}:</span> {{ manualReviewContext.signals.map(signalLabel).join(', ') || t('admin.registrationRisk.noSignals') }}</p>
            <p><span class="font-medium">{{ t('admin.registrationRisk.evidence') }}:</span> {{ manualReviewContext.evidence?.map(entry => evidenceDetail(entry.detail)).join('；') || t('admin.registrationRisk.noEvidence') }}</p>
            <p v-if="manualReviewContext.event_sources?.length"><span class="font-medium">{{ t('admin.registrationRisk.evidenceSources') }}:</span> {{ manualReviewContext.event_sources.map(eventSourceLabel).join(', ') }}</p>
            <ul v-if="manualReviewContext.event_counts" class="space-y-1"><li v-for="entry in eventCountEntries(manualReviewContext.event_counts)" :key="entry.key">{{ t(entry.label) }}: {{ entry.count }}</li></ul>
            <p v-if="manualReviewContext.last_event_at">{{ t('admin.registrationRisk.lastEvent') }}: {{ formatDate(manualReviewContext.last_event_at) }}</p>
            <p><span class="font-medium">{{ t('admin.registrationRisk.checkinCorrelations') }}:</span> {{ manualReviewContext.checkin_correlations?.map(account => `#${account.user_id} ${account.email || '-'}: ${relationExplanation(account.relation)} (${t('admin.registrationRisk.sharedDays')}: ${account.shared_days})`).join('；') || t('admin.registrationRisk.noCheckinCorrelations') }}</p>
          </div>
          <p v-if="manualUser.manual_checkin_blocked" class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}: {{ manualUser.manual_checkin_reason }}</p>
          <p v-if="manualReviewContext?.event_only" class="text-sm text-amber-700 dark:text-amber-300">{{ t('admin.registrationRisk.manualCheckinReviewHint') }}</p>
          <div>
            <label class="input-label" for="manual-risk-reason">{{ t('admin.registrationRisk.manualCheckinReason') }}</label>
            <textarea id="manual-risk-reason" v-model="manualReason" class="input min-h-20" :placeholder="t('admin.registrationRisk.manualCheckinReasonPlaceholder')" maxlength="500" required />
            <p v-if="manualReasonTouched && !manualReason.trim()" class="mt-1 text-xs text-red-600 dark:text-red-400">{{ t('admin.registrationRisk.reasonRequired') }}</p>
          </div>
          <button type="button" class="btn inline-flex items-center gap-2" :class="manualUser.manual_checkin_blocked ? 'btn-secondary' : 'btn-primary'" :disabled="saving || manualSearching" @click="submitManualCheckin()">
            <Icon :name="manualUser.manual_checkin_blocked ? 'check' : 'lock'" size="sm" />
            {{ manualUser.manual_checkin_blocked ? t('admin.registrationRisk.manualCheckinUnblock') : t('admin.registrationRisk.manualCheckinBlock') }}
          </button>
        </div>
      </section>

      <div class="card overflow-hidden">
        <div v-if="loading" class="flex items-center justify-center px-6 py-16 text-sm text-gray-500 dark:text-gray-400">
          <Icon name="refresh" size="sm" class="mr-2 animate-spin" />
          {{ t('admin.registrationRisk.loading') }}
        </div>
        <div v-else-if="items.length === 0" class="px-6 py-16 text-center text-sm text-gray-500 dark:text-gray-400">
          {{ t('admin.registrationRisk.empty') }}
        </div>
        <template v-else>
          <div class="hidden overflow-x-auto md:block">
            <table class="w-full min-w-[1280px] divide-y divide-gray-100 dark:divide-dark-700">
              <thead class="bg-gray-50 dark:bg-dark-800/60">
                <tr>
                  <th v-for="heading in headings" :key="heading" scope="col" class="whitespace-nowrap px-4 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500 dark:text-gray-400">{{ heading }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 bg-white dark:divide-dark-700 dark:bg-dark-800">
                <tr v-for="item in items" :key="item.user_id" class="align-top">
                  <td class="whitespace-nowrap px-4 py-4 text-sm font-medium text-gray-900 dark:text-white">#{{ item.user_id }}</td>
                  <td class="max-w-[220px] truncate px-4 py-4 text-sm text-gray-600 dark:text-gray-300" :title="item.email">{{ item.email || '-' }}</td>
                  <td class="px-4 py-4"><div class="flex flex-col items-start gap-1"><span class="inline-flex rounded-full px-2 py-1 text-xs font-semibold" :class="scoreClass(item.score)">{{ item.score }}</span><span v-if="item.manual_checkin_blocked" class="inline-flex whitespace-nowrap rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">{{ t('admin.registrationRisk.manualCheckinBlocked') }}</span></div></td>
                  <td class="px-4 py-4"><div class="flex flex-col items-start gap-1"><span class="inline-flex whitespace-nowrap rounded-full px-2 py-1 text-xs font-medium" :class="actionClass(item.action)">{{ actionLabel(item.action) }}</span><span v-if="item.event_only" class="text-xs font-medium text-amber-700 dark:text-amber-300">{{ t('admin.registrationRisk.eventOnly') }}</span></div></td>
                  <td class="min-w-[160px] max-w-[240px] px-4 py-4 text-xs text-gray-600 dark:text-gray-300"><div class="flex flex-wrap gap-1"><span v-for="signal in item.signals" :key="signal" class="rounded bg-gray-100 px-2 py-1 dark:bg-dark-700">{{ signalLabel(signal) }}</span><span v-if="item.signals.length === 0">{{ t('admin.registrationRisk.noSignals') }}</span></div></td>
                  <td class="min-w-[240px] max-w-[320px] px-4 py-4 text-xs text-gray-600 dark:text-gray-300"><ul v-if="item.evidence?.length" class="space-y-1"><li v-for="entry in item.evidence" :key="`${entry.signal}-${entry.detail}`" class="leading-5">{{ evidenceDetail(entry.detail) }}</li></ul><span v-else-if="!item.manual_checkin_blocked">{{ t('admin.registrationRisk.noEvidence') }}</span><p v-if="item.manual_checkin_blocked" class="mt-2 leading-5">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}: {{ item.manual_checkin_reason }}</p><p v-if="item.event_sources?.length" class="mt-2 leading-5"><span class="font-medium">{{ t('admin.registrationRisk.evidenceSources') }}:</span> {{ item.event_sources.map(eventSourceLabel).join(', ') }}</p><ul v-if="item.event_counts" class="mt-1 space-y-1 leading-5"><li v-for="entry in eventCountEntries(item.event_counts)" :key="entry.key">{{ t(entry.label) }}: {{ entry.count }}</li></ul><p v-if="item.last_event_at" class="mt-1 leading-5">{{ t('admin.registrationRisk.lastEvent') }}: {{ formatDate(item.last_event_at) }}</p></td>
                  <td class="min-w-[220px] max-w-[300px] px-4 py-4 text-xs text-gray-600 dark:text-gray-300"><ul v-if="item.related_accounts?.length" class="space-y-2"><li v-for="account in item.related_accounts" :key="account.user_id" class="leading-5"><span>#{{ account.user_id }} {{ account.email || '-' }}</span><p v-if="account.signal_types?.length" class="mt-1">{{ account.signal_types.map(relatedAccountSignalType).join(', ') }}</p></li></ul><span v-else>{{ t('admin.registrationRisk.noRelatedAccounts') }}</span></td>
                  <td class="min-w-[240px] max-w-[320px] px-4 py-4 text-xs text-gray-600 dark:text-gray-300"><ul v-if="item.checkin_correlations?.length" class="space-y-2"><li v-for="account in item.checkin_correlations" :key="account.user_id" class="leading-5"><span>#{{ account.user_id }} {{ account.email || '-' }}</span><p class="mt-1">{{ relationExplanation(account.relation) }}</p><p class="mt-1">{{ t('admin.registrationRisk.sharedDays') }}: {{ account.shared_days }}<span v-if="account.latest_shared_at"> · {{ t('admin.registrationRisk.lastShared') }}: {{ formatDate(account.latest_shared_at) }}</span></p></li></ul><span v-else>{{ t('admin.registrationRisk.noCheckinCorrelations') }}</span></td>
                  <td class="whitespace-nowrap px-4 py-4 text-xs text-gray-500 dark:text-gray-400">{{ formatDate(item.expires_at) }}</td>
                  <td class="whitespace-nowrap px-4 py-4 text-xs" :class="item.payment_unlocked ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-500 dark:text-gray-400'">{{ item.payment_unlocked ? t('admin.registrationRisk.paymentUnlocked') : t('admin.registrationRisk.paymentLocked') }}</td>
                  <td class="whitespace-nowrap px-4 py-4 text-right">
                    <div class="flex justify-end gap-2">
                      <button v-if="!item.event_only && item.action !== 'manual_lock'" type="button" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openOverride(item, 'lock')"><Icon name="lock" size="sm" class="mr-1" />{{ t('admin.registrationRisk.lock') }}</button>
                      <button v-if="!item.event_only && item.action !== 'manual_unlock'" type="button" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openOverride(item, 'unlock')"><Icon name="check" size="sm" class="mr-1" />{{ t('admin.registrationRisk.unlock') }}</button>
                      <button v-if="item.event_only" type="button" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openEventOnlyCheckinReview(item)"><Icon name="lock" size="sm" class="mr-1" />{{ t('admin.registrationRisk.reviewCheckin') }}</button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="divide-y divide-gray-100 dark:divide-dark-700 md:hidden">
            <article v-for="item in items" :key="item.user_id" class="space-y-3 p-4">
              <div class="flex items-start justify-between gap-3"><div class="min-w-0"><p class="font-semibold text-gray-900 dark:text-white">#{{ item.user_id }}</p><p class="truncate text-sm text-gray-500 dark:text-gray-400">{{ item.email || '-' }}</p></div><span class="inline-flex shrink-0 rounded-full px-2 py-1 text-xs font-semibold" :class="scoreClass(item.score)">{{ t('admin.registrationRisk.score') }} {{ item.score }}</span></div>
              <div class="flex flex-wrap gap-2 text-xs"><span class="rounded-full px-2 py-1 font-medium" :class="actionClass(item.action)">{{ actionLabel(item.action) }}</span><span class="rounded-full bg-gray-100 px-2 py-1 text-gray-600 dark:bg-dark-700 dark:text-gray-300">{{ item.payment_unlocked ? t('admin.registrationRisk.paymentUnlocked') : t('admin.registrationRisk.paymentLocked') }}</span><span v-if="item.manual_checkin_blocked" class="rounded bg-red-100 px-2 py-1 font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">{{ t('admin.registrationRisk.manualCheckinBlocked') }}</span><span v-if="item.event_only" class="rounded bg-amber-100 px-2 py-1 font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-300">{{ t('admin.registrationRisk.eventOnly') }}</span></div>
              <p v-if="item.event_only" class="text-xs text-amber-700 dark:text-amber-300">{{ t('admin.registrationRisk.eventOnlyWriteDisabled') }}</p>
              <p v-if="item.manual_checkin_blocked" class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}: {{ item.manual_checkin_reason }}</p>
              <div class="text-xs text-gray-500 dark:text-gray-400"><span class="font-medium">{{ t('admin.registrationRisk.signals') }}:</span> {{ item.signals.map(signalLabel).join(', ') || t('admin.registrationRisk.noSignals') }}</div>
              <div class="text-xs text-gray-500 dark:text-gray-400"><span class="font-medium">{{ t('admin.registrationRisk.evidence') }}:</span> <span v-if="item.evidence?.length">{{ item.evidence.map((entry) => evidenceDetail(entry.detail)).join('；') }}</span><span v-else>{{ t('admin.registrationRisk.noEvidence') }}</span></div>
              <p v-if="item.event_sources?.length" class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.evidenceSources') }}: {{ item.event_sources.map(eventSourceLabel).join(', ') }}</p>
              <ul v-if="item.event_counts" class="space-y-1 text-xs text-gray-500 dark:text-gray-400"><li v-for="entry in eventCountEntries(item.event_counts)" :key="entry.key">{{ t(entry.label) }}: {{ entry.count }}</li></ul>
              <p v-if="item.last_event_at" class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.lastEvent') }}: {{ formatDate(item.last_event_at) }}</p>
              <div class="text-xs text-gray-500 dark:text-gray-400"><span class="font-medium">{{ t('admin.registrationRisk.relatedAccounts') }}:</span><ul v-if="item.related_accounts?.length" class="mt-1 space-y-1"><li v-for="account in item.related_accounts" :key="account.user_id"><span>#{{ account.user_id }} {{ account.email || '-' }}</span><p v-if="account.signal_types?.length" class="mt-1">{{ account.signal_types.map(relatedAccountSignalType).join(', ') }}</p></li></ul><span v-else>{{ t('admin.registrationRisk.noRelatedAccounts') }}</span></div>
              <div class="text-xs text-gray-500 dark:text-gray-400"><span class="font-medium">{{ t('admin.registrationRisk.checkinCorrelations') }}:</span><ul v-if="item.checkin_correlations?.length" class="mt-1 space-y-2"><li v-for="account in item.checkin_correlations" :key="account.user_id"><p>#{{ account.user_id }} {{ account.email || '-' }}</p><p>{{ relationExplanation(account.relation) }}</p><p>{{ t('admin.registrationRisk.sharedDays') }}: {{ account.shared_days }}<span v-if="account.latest_shared_at"> · {{ t('admin.registrationRisk.lastShared') }}: {{ formatDate(account.latest_shared_at) }}</span></p></li></ul><span v-else>{{ t('admin.registrationRisk.noCheckinCorrelations') }}</span></div>
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.expires') }}: {{ formatDate(item.expires_at) }}</p>
              <div class="flex justify-end gap-2">
                <button v-if="!item.event_only && item.action !== 'manual_lock'" type="button" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openOverride(item, 'lock')"><Icon name="lock" size="sm" class="mr-1" />{{ t('admin.registrationRisk.lock') }}</button>
                <button v-if="!item.event_only && item.action !== 'manual_unlock'" type="button" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openOverride(item, 'unlock')"><Icon name="check" size="sm" class="mr-1" />{{ t('admin.registrationRisk.unlock') }}</button>
                <button v-if="item.event_only" type="button" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openEventOnlyCheckinReview(item)"><Icon name="lock" size="sm" class="mr-1" />{{ t('admin.registrationRisk.reviewCheckin') }}</button>
              </div>
            </article>
          </div>
        </template>
      </div>
      <div v-if="hasMore && !loading" class="flex justify-center">
        <button type="button" class="btn btn-secondary inline-flex items-center gap-2" :disabled="loadingMore || saving || dialog.show" @click="load(true)">
          <Icon :name="loadingMore ? 'refresh' : 'chevronDown'" size="sm" :class="loadingMore ? 'animate-spin' : ''" />
          {{ loadingMore ? t('admin.registrationRisk.loading') : t('admin.registrationRisk.loadMore') }}
        </button>
      </div>
    </div>

    <BaseDialog :show="dialog.show" :title="dialog.mode === 'lock' ? t('admin.registrationRisk.lockTitle') : t('admin.registrationRisk.unlockTitle')" width="normal" @close="closeDialog">
      <div class="space-y-4">
        <p class="text-sm font-medium text-gray-900 dark:text-white">#{{ dialog.userID }} {{ dialogEmail }}</p>
        <p class="text-sm text-gray-600 dark:text-gray-300">{{ dialog.mode === 'lock' ? t('admin.registrationRisk.lockHint') : t('admin.registrationRisk.unlockHint') }}</p>
        <div>
          <label class="input-label" for="registration-risk-reason">{{ t('admin.registrationRisk.reason') }}</label>
          <textarea id="registration-risk-reason" v-model="dialog.reason" class="input min-h-28" :placeholder="t('admin.registrationRisk.reasonPlaceholder')" maxlength="500" required />
          <p v-if="dialog.reasonTouched && !dialog.reason.trim()" class="mt-1 text-xs text-red-600 dark:text-red-400">{{ t('admin.registrationRisk.reasonRequired') }}</p>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3"><button type="button" class="btn btn-secondary" :disabled="saving" @click="closeDialog">{{ t('admin.registrationRisk.cancel') }}</button><button type="button" class="btn btn-primary" :disabled="saving" @click="submitOverride">{{ saving ? t('common.saving') : t('admin.registrationRisk.confirm') }}</button></div>
      </template>
    </BaseDialog>
    <BaseDialog :show="manualConfirm.show" :title="t('admin.registrationRisk.manualCheckinConfirmTitle')" width="normal" @close="manualConfirm.show = false">
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('admin.registrationRisk.manualCheckinConfirmHint', { userID: manualUser?.user_id }) }}</p>
      <template #footer>
        <div class="flex justify-end gap-3"><button type="button" class="btn btn-secondary" :disabled="saving" @click="manualConfirm.show = false">{{ t('admin.registrationRisk.cancel') }}</button><button type="button" class="btn btn-primary" :disabled="saving" @click="submitManualCheckin(true)">{{ saving ? t('common.saving') : t('admin.registrationRisk.confirm') }}</button></div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import registrationRiskAPI from './admin-api'
import type { RegistrationRiskItem } from './admin-api'
import { useAppStore } from '@/stores/app'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'

const { t, te } = useI18n()
const appStore = useAppStore()
const manualCheckinSection = ref<HTMLElement | null>(null)
const items = ref<RegistrationRiskItem[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const hasMore = ref(false)
const nextOffset = ref(0)
const saving = ref(false)
const errorMessage = ref('')
const searchQuery = ref('')
const manualUser = ref<Awaited<ReturnType<typeof registrationRiskAPI.searchUser>> | null>(null)
const manualReviewContext = ref<RegistrationRiskItem | null>(null)
const manualSearching = ref(false)
const manualSearchError = ref('')
const manualReason = ref('')
const manualReasonTouched = ref(false)
const manualConfirm = reactive({ show: false })
const dialog = reactive<{ show: boolean; mode: 'lock' | 'unlock'; userID: number | null; reason: string; reasonTouched: boolean }>({ show: false, mode: 'unlock', userID: null, reason: '', reasonTouched: false })
const dialogEmail = computed(() => items.value.find(item => item.user_id === dialog.userID)?.email || '-')

const headings = computed(() => [t('admin.registrationRisk.userId'), t('admin.users.email'), t('admin.registrationRisk.score'), t('admin.registrationRisk.action'), t('admin.registrationRisk.signals'), t('admin.registrationRisk.evidence'), t('admin.registrationRisk.relatedAccounts'), t('admin.registrationRisk.checkinCorrelations'), t('admin.registrationRisk.expires'), t('admin.registrationRisk.paymentUnlocked'), t('common.actions')])

async function load(append = false) {
  if (loading.value || loadingMore.value) return
  if (append) loadingMore.value = true
  else loading.value = true
  errorMessage.value = ''
  try {
    const offset = append ? nextOffset.value : 0
    const response = await registrationRiskAPI.list(100, offset)
    const nextItems = response.items || []
    items.value = append
      ? [...new Map([...items.value, ...nextItems].map(item => [item.user_id, item])).values()]
      : nextItems
    nextOffset.value = offset + nextItems.length
    hasMore.value = response.has_more ?? false
  } catch (error: any) {
    errorMessage.value = error?.message || t('admin.registrationRisk.loadFailed')
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

function signalLabel(signal: string) { const key = `admin.registrationRisk.signalLabels.${signal}`; return te(key) ? t(key) : signal }
function evidenceDetail(detail: string) { const key = `admin.registrationRisk.evidenceDetails.${detail}`; return te(key) ? t(key) : detail }
function eventSourceLabel(source: string) { const key = `admin.registrationRisk.eventSources.${source}`; return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly') }
function eventCountEntries(counts: NonNullable<RegistrationRiskItem['event_counts']>) {
  return [
    { key: 'fingerprint_repeats', label: 'admin.registrationRisk.eventCounts.fingerprintRepeats', count: counts.fingerprint_repeats },
    { key: 'cluster_registrations', label: 'admin.registrationRisk.eventCounts.clusterRegistrations', count: counts.cluster_registrations },
    { key: 'checkin_pair_days', label: 'admin.registrationRisk.eventCounts.checkinPairDays', count: counts.checkin_pair_days },
  ].filter(entry => entry.count > 0)
}
function relationExplanation(relation: string) { const key = `admin.registrationRisk.relationExplanations.${relation}`; return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly') }
function relatedAccountSignalType(signalType: string) { const key = `admin.registrationRisk.relatedAccountSignalTypes.${signalType}`; return te(key) ? t(key) : signalType }
function actionLabel(action: string) { if (action === 'observe' || action === 'none') return t('admin.registrationRisk.observe'); if (action === 'high') return t('admin.registrationRisk.high'); if (action === 'medium') return t('admin.registrationRisk.medium'); if (action === 'manual_lock') return t('admin.registrationRisk.manualLock'); if (action === 'manual_unlock') return t('admin.registrationRisk.manualUnlock'); return action }
function actionClass(action: string) { if (action === 'manual_unlock') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'; if (action === 'observe' || action === 'none') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'; return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300' }
function scoreClass(score: number) { return score >= 5 ? 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300' : 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300' }
function formatDate(value: string | null | undefined) { if (!value) return t('admin.registrationRisk.noExpiry'); const date = new Date(value); return Number.isNaN(date.getTime()) ? value : date.toLocaleString() }
async function searchManualUser() {
  if (manualSearching.value || saving.value || !searchQuery.value) return
  manualSearching.value = true
  manualSearchError.value = ''
  manualUser.value = null
  manualReviewContext.value = null
  manualReason.value = ''
  manualReasonTouched.value = false
  try {
    manualUser.value = await registrationRiskAPI.searchUser(searchQuery.value)
  } catch (error: any) {
    manualSearchError.value = error?.response?.status === 404
      ? t('admin.registrationRisk.userNotFound')
      : error?.message || t('admin.registrationRisk.searchFailed')
  } finally { manualSearching.value = false }
}
async function openEventOnlyCheckinReview(item: RegistrationRiskItem) {
  manualSearchError.value = ''
  manualReason.value = ''
  manualReasonTouched.value = false
  manualReviewContext.value = item
  manualUser.value = {
    user_id: item.user_id,
    email: item.email,
    manual_checkin_blocked: item.manual_checkin_blocked ?? false,
    manual_checkin_reason: item.manual_checkin_reason ?? '',
  }
  searchQuery.value = item.email || String(item.user_id)
  await nextTick()
  manualCheckinSection.value?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
}
async function submitManualCheckin(confirmed = false) {
  if (!manualUser.value || saving.value) return
  manualReasonTouched.value = true
  if (!manualReason.value.trim()) return
  if (manualReviewContext.value?.event_only && !manualUser.value.manual_checkin_blocked && !confirmed) {
    manualConfirm.show = true
    return
  }
  manualConfirm.show = false
  saving.value = true
  try {
    const user = manualUser.value
    const reason = manualReason.value.trim()
    if (user.manual_checkin_blocked) {
      await registrationRiskAPI.manualUnblockCheckin(user.user_id, reason)
      manualUser.value = { ...user, manual_checkin_blocked: false, manual_checkin_reason: '' }
      appStore.showSuccess(t('admin.registrationRisk.manualCheckinUnblockSuccess'))
    } else {
      await registrationRiskAPI.manualBlockCheckin(user.user_id, reason)
      manualUser.value = { ...user, manual_checkin_blocked: true, manual_checkin_reason: reason }
      appStore.showSuccess(t('admin.registrationRisk.manualCheckinBlockSuccess'))
    }
    manualReason.value = ''
    manualReasonTouched.value = false
    await load()
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.registrationRisk.operationFailed'))
  } finally { saving.value = false }
}
function openOverride(item: RegistrationRiskItem, mode: 'lock' | 'unlock') { dialog.show = true; dialog.mode = mode; dialog.userID = item.user_id; dialog.reason = ''; dialog.reasonTouched = false }
function closeDialog() { if (!saving.value) dialog.show = false }
async function submitOverride() {
  if (saving.value) return
  dialog.reasonTouched = true
  if (!dialog.userID || !dialog.reason.trim()) return
  saving.value = true
  try {
    if (dialog.mode === 'lock') await registrationRiskAPI.lock(dialog.userID, dialog.reason.trim())
    else await registrationRiskAPI.unlock(dialog.userID, dialog.reason.trim())
    appStore.showSuccess(t(dialog.mode === 'lock' ? 'admin.registrationRisk.lockSuccess' : 'admin.registrationRisk.unlockSuccess'))
    dialog.show = false
    await load()
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.registrationRisk.operationFailed'))
  } finally { saving.value = false }
}

onMounted(() => { void load() })
</script>
