<template>
  <AppLayout>
    <div class="min-w-0 space-y-5" data-glass-content>
      <!-- Page title is rendered by AppHeader from route meta; do not repeat it here. -->
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="inline-flex w-full rounded-lg border border-gray-200 bg-white p-1 dark:border-dark-700 dark:bg-dark-800 sm:w-auto">
          <button
            type="button"
            data-test="risk-view-queue"
            class="flex-1 rounded-md px-3 py-2 text-sm font-medium transition-colors sm:flex-none"
            :class="activeView === 'queue' ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900' : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'"
            @click="setActiveView('queue')"
          >
            {{ t('admin.registrationRisk.queueView') }}
          </button>
          <button
            type="button"
            data-test="risk-view-manual"
            class="flex-1 rounded-md px-3 py-2 text-sm font-medium transition-colors sm:flex-none"
            :class="activeView === 'manual' ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900' : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'"
            @click="setActiveView('manual')"
          >
            {{ t('admin.registrationRisk.manualView') }}
          </button>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <label
            v-if="activeView === 'queue'"
            class="inline-flex cursor-pointer select-none items-center gap-2 text-sm text-gray-600 dark:text-gray-300"
          >
            <input v-model="onlyPending" type="checkbox" data-test="risk-filter-pending" class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600" />
            {{ t('admin.registrationRisk.filterPending') }}
          </label>
          <button
            type="button"
            class="btn btn-secondary inline-flex items-center gap-2"
            :disabled="loading || loadingMore || saving || dialog.show"
            @click="load()"
          >
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            {{ t('admin.registrationRisk.refresh') }}
          </button>
        </div>
      </div>

      <div v-if="errorMessage" class="flex flex-col gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300 sm:flex-row sm:items-center sm:justify-between">
        <p>{{ errorMessage }}</p>
        <button type="button" data-test="risk-retry" class="btn btn-secondary inline-flex shrink-0 items-center justify-center gap-2 self-start border-red-300 bg-white text-red-700 hover:bg-red-100 dark:border-red-800 dark:bg-dark-900 dark:text-red-300 dark:hover:bg-red-900/30" :disabled="loading || loadingMore || saving" @click="retryLoad">
          <Icon name="refresh" size="sm" :class="loading || loadingMore ? 'animate-spin' : ''" />
          {{ t('admin.registrationRisk.retry') }}
        </button>
      </div>

      <section v-if="activeView === 'queue'" data-testid="risk-queue" class="space-y-4">
        <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <div class="rounded-xl border border-gray-200 bg-white px-4 py-3 dark:border-dark-700 dark:bg-dark-800">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.loadedRecords') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-900 dark:text-white">{{ queueSummary.loaded }}</p>
          </div>
          <div class="rounded-xl border border-gray-200 bg-white px-4 py-3 dark:border-dark-700 dark:bg-dark-800">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.highRiskRecords') }}</p>
            <p class="mt-1 text-xl font-semibold" :class="queueSummary.high > 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-400 dark:text-gray-500'">{{ queueSummary.high }}</p>
          </div>
          <div class="rounded-xl border border-gray-200 bg-white px-4 py-3 dark:border-dark-700 dark:bg-dark-800">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.manualRestrictions') }}</p>
            <p class="mt-1 text-xl font-semibold" :class="queueSummary.manual > 0 ? 'text-amber-600 dark:text-amber-400' : 'text-gray-400 dark:text-gray-500'">{{ queueSummary.manual }}</p>
          </div>
          <div class="rounded-xl border border-gray-200 bg-white px-4 py-3 dark:border-dark-700 dark:bg-dark-800">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.eventOnlyRecords') }}</p>
            <p class="mt-1 text-xl font-semibold text-gray-600 dark:text-gray-300">{{ queueSummary.eventOnly }}</p>
          </div>
        </div>

        <div class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
          <span>{{ t('admin.registrationRisk.summaryScope') }}</span>
          <HelpTooltip
            data-test="risk-snapshot-help"
            :aria-label="t('admin.registrationRisk.snapshotCaveat')"
            :content="t('admin.registrationRisk.snapshotCaveat')"
            width-class="w-80"
          >
            <template #trigger>
              <span aria-hidden="true" class="inline-flex h-4 w-4 items-center justify-center rounded-full border border-gray-400 text-[10px] font-semibold leading-none text-gray-600 transition-colors hover:border-gray-500 hover:text-gray-800 dark:border-dark-500 dark:text-dark-300 dark:hover:text-white">
                ?
              </span>
            </template>
          </HelpTooltip>
        </div>

        <div class="overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800">
          <div class="flex flex-col gap-1 border-b border-gray-200 px-4 py-4 dark:border-dark-700 sm:px-5">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.registrationRisk.queueTitle') }}</h2>
            <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.queueDescription') }}</p>
          </div>

          <div v-if="loading" class="flex items-center justify-center px-6 py-16 text-sm text-gray-500 dark:text-gray-400">
            <Icon name="refresh" size="sm" class="mr-2 animate-spin" />
            {{ t('admin.registrationRisk.loading') }}
          </div>
          <div v-else-if="errorMessage && items.length === 0" class="flex flex-col items-center justify-center gap-3 px-6 py-16 text-center text-sm text-red-700 dark:text-red-300">
            <p>{{ t('admin.registrationRisk.loadFailed') }}</p>
            <button type="button" data-test="risk-retry-empty" class="btn btn-secondary inline-flex items-center gap-2" :disabled="loading || loadingMore || saving" @click="retryLoad">
              <Icon name="refresh" size="sm" />
              {{ t('admin.registrationRisk.retry') }}
            </button>
          </div>
          <div v-else-if="visibleItems.length === 0" class="px-6 py-16 text-center text-sm text-gray-500 dark:text-gray-400">
            {{ items.length === 0 ? t('admin.registrationRisk.empty') : hasMore ? t('admin.registrationRisk.filterEmptyPage') : t('admin.registrationRisk.filterEmptyComplete') }}
          </div>
          <template v-else>
            <div class="hidden overflow-x-auto md:block">
              <table class="w-full min-w-[900px] divide-y divide-gray-100 dark:divide-dark-700">
                <thead class="bg-gray-50 dark:bg-dark-800/70">
                  <tr>
                    <th v-for="heading in headings" :key="heading" scope="col" class="whitespace-nowrap px-4 py-3 text-left text-xs font-medium uppercase tracking-wide text-gray-500 dark:text-gray-400">
                      {{ heading }}
                    </th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 bg-white dark:divide-dark-700 dark:bg-dark-800">
                  <tr v-for="item in visibleItems" :key="item.user_id" :data-risk-row="item.user_id" class="align-top transition-colors hover:bg-gray-50 dark:hover:bg-dark-700/40" :class="rowEmphasisClass(item)">
                    <td class="w-[24%] min-w-[210px] px-4 py-3.5">
                      <div class="min-w-0">
                        <p class="font-semibold" :class="rowEmphasisClass(item) ? 'text-gray-900 dark:text-white' : 'text-gray-600 dark:text-gray-300'">#{{ item.user_id }}</p>
                        <p class="mt-0.5 max-w-[240px] truncate text-sm" :class="rowEmphasisClass(item) ? 'text-gray-600 dark:text-gray-300' : 'text-gray-400 dark:text-dark-400'" :title="item.email">{{ item.email || '-' }}</p>
                        <p class="mt-1 text-xs text-gray-400 dark:text-dark-400">{{ profileStateLabel(item) }}</p>
                      </div>
                    </td>
                    <td class="w-[16%] min-w-[150px] px-4 py-3.5">
                      <div class="flex flex-col items-start gap-1.5">
                        <span class="inline-flex rounded-full px-2 py-1 text-xs font-semibold" :class="reviewStatusClass(item)">{{ reviewStatusLabel(item) }}</span>
                        <span v-if="!item.event_only && item.score > 0" class="inline-flex rounded px-2 py-1 text-xs font-medium" :class="scoreClass(item)">{{ t('admin.registrationRisk.score') }} {{ item.score }}</span>
                      </div>
                    </td>
                    <td class="w-[24%] min-w-[210px] px-4 py-3.5">
                      <div class="flex flex-wrap gap-1.5">
                        <span v-for="signal in signalEntries(item).slice(0, 2)" :key="signal" class="rounded bg-gray-100 px-2 py-1 text-xs text-gray-700 dark:bg-dark-700 dark:text-gray-200">
                          {{ signalBadgeLabel(item, signal) }}
                        </span>
                        <span v-if="signalEntries(item).length > 2" class="rounded bg-gray-100 px-2 py-1 text-xs text-gray-500 dark:bg-dark-700 dark:text-gray-400">
                          +{{ signalEntries(item).length - 2 }}
                        </span>
                        <span v-if="signalEntries(item).length === 0" class="text-xs text-gray-400 dark:text-dark-400">{{ t('admin.registrationRisk.noSignals') }}</span>
                      </div>
                      <p v-if="item.event_counts" class="mt-2 text-xs text-gray-500 dark:text-gray-400">{{ eventCountSummary(item) }}</p>
                    </td>
                    <td class="w-[18%] min-w-[150px] px-4 py-3.5 text-xs text-gray-600 dark:text-gray-300">
                      <p>{{ item.last_event_at ? formatDate(item.last_event_at) : t('admin.registrationRisk.noRecentClue') }}</p>
                      <p v-if="item.expires_at" class="mt-1 text-gray-400 dark:text-dark-400">{{ t('admin.registrationRisk.expires') }}: {{ formatDate(item.expires_at) }}</p>
                    </td>
                    <td class="w-[12%] min-w-[130px] px-4 py-3.5">
                      <div class="flex flex-col items-start gap-1">
                        <span v-if="hasPolicyAction(item)" class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">
                          {{ t('admin.registrationRisk.riskPolicyActionRecord') }}: {{ policyRestrictionDetail(item) }}
                        </span>
                        <span v-if="item.manual_checkin_blocked" class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">{{ t('admin.registrationRisk.manualCheckinBlocked') }}</span>
                        <span v-if="item.payment_unlocked" class="rounded bg-emerald-100 px-2 py-1 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">{{ t('admin.registrationRisk.paymentUnlocked') }}</span>
                        <span v-if="!hasPolicyAction(item) && !item.manual_checkin_blocked" class="text-xs text-gray-400 dark:text-dark-400">{{ t('admin.registrationRisk.noRestrictionInSnapshot') }}</span>
                        <span v-if="!item.event_only" class="text-xs text-gray-400 dark:text-dark-400">{{ t('admin.registrationRisk.paymentStatus') }}: {{ paymentStatusLabel(item) }}</span>
                      </div>
                    </td>
                    <td class="w-[18%] min-w-[230px] px-4 py-3.5">
                      <div class="flex flex-wrap justify-end gap-2">
                        <button type="button" :data-test="`risk-details-${item.user_id}`" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openDetails(item)">
                          <Icon name="eye" size="sm" class="mr-1" />{{ t('admin.registrationRisk.details') }}
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="divide-y divide-gray-100 dark:divide-dark-700 md:hidden">
              <article v-for="item in visibleItems" :key="item.user_id" :data-risk-row="item.user_id" class="space-y-3 p-4" :class="rowEmphasisClass(item)">
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <p class="font-semibold" :class="rowEmphasisClass(item) ? 'text-gray-900 dark:text-white' : 'text-gray-600 dark:text-gray-300'">#{{ item.user_id }}</p>
                    <p class="truncate text-sm" :class="rowEmphasisClass(item) ? 'text-gray-600 dark:text-gray-300' : 'text-gray-400 dark:text-dark-400'">{{ item.email || '-' }}</p>
                    <p class="mt-1 text-xs text-gray-400 dark:text-dark-400">{{ profileStateLabel(item) }}</p>
                  </div>
                  <div class="flex shrink-0 flex-col items-end gap-1.5">
                    <span class="rounded-full px-2 py-1 text-xs font-semibold" :class="reviewStatusClass(item)">{{ reviewStatusLabel(item) }}</span>
                    <span v-if="!item.event_only && item.score > 0" class="rounded px-2 py-1 text-xs font-medium" :class="scoreClass(item)">{{ t('admin.registrationRisk.score') }} {{ item.score }}</span>
                  </div>
                </div>
                <div class="flex flex-wrap gap-1.5">
                  <span v-for="signal in signalEntries(item).slice(0, 3)" :key="signal" class="rounded bg-gray-100 px-2 py-1 text-xs text-gray-700 dark:bg-dark-700 dark:text-gray-200">{{ signalBadgeLabel(item, signal) }}</span>
                  <span v-if="signalEntries(item).length === 0" class="text-xs text-gray-400 dark:text-dark-400">{{ t('admin.registrationRisk.noSignals') }}</span>
                </div>
                <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-gray-500 dark:text-gray-400">
                  <span>{{ item.last_event_at ? formatDate(item.last_event_at) : t('admin.registrationRisk.noRecentClue') }}</span>
                  <span v-if="hasPolicyAction(item)" class="font-medium text-red-600 dark:text-red-400">{{ t('admin.registrationRisk.riskPolicyActionRecord') }}: {{ policyRestrictionDetail(item) }}</span>
                  <span v-if="item.manual_checkin_blocked" class="font-medium text-red-600 dark:text-red-400">{{ t('admin.registrationRisk.manualCheckinBlocked') }}</span>
                  <span v-if="!item.event_only" class="text-gray-400 dark:text-dark-400">{{ t('admin.registrationRisk.paymentStatus') }}: {{ paymentStatusLabel(item) }}</span>
                </div>
                <div class="flex flex-wrap justify-end gap-2">
                  <button type="button" :data-test="`risk-details-${item.user_id}`" class="btn btn-secondary px-3 py-1.5 text-xs" :disabled="loadingMore || saving" @click="openDetails(item)">
                    <Icon name="eye" size="sm" class="mr-1" />{{ t('admin.registrationRisk.details') }}
                  </button>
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
      </section>

      <section v-else data-testid="manual-checkin-view" class="space-y-4">
        <div class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800 sm:p-5">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.registrationRisk.manualCheckinTitle') }}</h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.manualCheckinDescription') }}</p>
          <p class="mt-2 rounded-lg bg-gray-50 px-3 py-2 text-xs text-gray-600 dark:bg-dark-900 dark:text-gray-300">{{ t('admin.registrationRisk.manualCheckinScope') }}</p>
          <div class="mt-4 flex flex-col gap-2 sm:flex-row">
            <label class="sr-only" for="manual-risk-user">{{ t('admin.registrationRisk.searchUser') }}</label>
            <input id="manual-risk-user" v-model.trim="searchQuery" class="input min-w-0 flex-1" :placeholder="t('admin.registrationRisk.searchPlaceholder')" @keyup.enter="searchManualUser" />
            <button type="button" class="btn btn-secondary inline-flex items-center justify-center gap-2" :disabled="manualSearching || saving || !searchQuery" @click="searchManualUser">
              <Icon :name="manualSearching ? 'refresh' : 'search'" size="sm" :class="manualSearching ? 'animate-spin' : ''" />
              {{ t('admin.registrationRisk.searchUser') }}
            </button>
          </div>
          <div v-if="manualSearchError" class="mt-3 text-sm text-red-600 dark:text-red-400">{{ manualSearchError }}</div>

          <div v-if="manualUser" class="mt-4 space-y-3 border-t border-gray-100 pt-4 dark:border-dark-700">
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
              <span class="font-semibold text-gray-900 dark:text-white">#{{ manualUser.user_id }}</span>
              <span class="break-all text-gray-600 dark:text-gray-300">{{ manualUser.email }}</span>
              <span v-if="manualUser.manual_checkin_blocked" class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">{{ t('admin.registrationRisk.manualCheckinBlocked') }}</span>
              <span v-if="manualReviewContext?.event_only" class="rounded bg-amber-100 px-2 py-1 text-xs font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-300">{{ t('admin.registrationRisk.eventOnly') }}</span>
            </div>
            <div v-if="manualReviewContext" class="space-y-2 text-xs text-gray-600 dark:text-gray-300">
              <p><span class="font-medium">{{ t('admin.registrationRisk.signals') }}:</span> {{ signalEntries(manualReviewContext).map(signal => signalEntryLabel(manualReviewContext!, signal)).join(', ') || t('admin.registrationRisk.noSignals') }}</p>
              <p><span class="font-medium">{{ t('admin.registrationRisk.evidence') }}:</span> {{ manualReviewContext.evidence?.map(entry => evidenceDetail(entry.detail)).join('；') || t('admin.registrationRisk.noEvidence') }}</p>
              <p v-if="manualReviewContext.event_sources?.length"><span class="font-medium">{{ t('admin.registrationRisk.evidenceSources') }}:</span> {{ manualReviewContext.event_sources.map(eventSourceLabel).join(', ') }}</p>
              <ul v-if="manualReviewContext.event_counts" class="space-y-1"><li v-for="entry in eventCountEntries(manualReviewContext.event_counts)" :key="entry.key">{{ t(entry.label) }}: {{ entry.count }}</li></ul>
              <p v-if="manualReviewContext.last_event_at">{{ t('admin.registrationRisk.lastEvent') }}: {{ formatDate(manualReviewContext.last_event_at) }}</p>
              <div class="space-y-1">
                <p class="font-medium">{{ t('admin.registrationRisk.checkinCorrelations') }}:</p>
                <ul v-if="manualReviewContext.checkin_correlations?.length" class="space-y-2">
                  <li v-for="account in manualReviewContext.checkin_correlations" :key="account.user_id">
                    <p>#{{ account.user_id }} {{ account.email || '-' }}: {{ relationShortLabel(account.relation) }} ({{ t('admin.registrationRisk.sharedDays') }}: {{ account.shared_days }})</p>
                    <details v-if="relationExplanation(account.relation) !== relationShortLabel(account.relation)">
                      <summary class="cursor-pointer text-xs text-gray-400 transition-colors hover:text-gray-600 dark:hover:text-gray-300">{{ t('admin.registrationRisk.ruleDetails') }}</summary>
                      <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ relationExplanation(account.relation) }}</p>
                    </details>
                  </li>
                </ul>
                <p v-else>{{ t('admin.registrationRisk.noCheckinCorrelations') }}</p>
              </div>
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
        </div>
      </section>
    </div>

    <BaseDialog :show="detailsVisible" :title="t('admin.registrationRisk.detailsTitle')" width="wide" :close-on-click-outside="true" @close="closeDetails">
      <div v-if="selectedItem" data-testid="risk-detail-panel" class="space-y-5">
        <section class="rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-900/60 sm:p-5">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
            <div class="min-w-0">
              <p class="text-lg font-semibold text-gray-900 dark:text-white">#{{ selectedItem.user_id }}</p>
              <p class="mt-1 break-all text-sm text-gray-600 dark:text-gray-300">{{ selectedItem.email || '-' }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ profileStateLabel(selectedItem) }}</p>
            </div>
            <div class="flex flex-wrap gap-2">
              <span class="rounded-full px-2 py-1 text-xs font-semibold" :class="reviewStatusClass(selectedItem)">{{ reviewStatusLabel(selectedItem) }}</span>
              <span v-if="!selectedItem.event_only" class="rounded px-2 py-1 text-xs font-medium" :class="scoreClass(selectedItem)">{{ t('admin.registrationRisk.score') }} {{ selectedItem.score }}</span>
              <span v-if="hasPolicyAction(selectedItem)" class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">
                {{ t('admin.registrationRisk.riskPolicyActionRecord') }}: {{ policyRestrictionDetail(selectedItem) }}
              </span>
              <span v-if="!selectedItem.event_only && selectedItem.payment_unlocked" class="rounded bg-emerald-100 px-2 py-1 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">{{ t('admin.registrationRisk.paymentUnlocked') }}</span>
              <span v-if="selectedItem.manual_checkin_blocked" class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300">{{ t('admin.registrationRisk.manualCheckinBlocked') }}</span>
            </div>
          </div>
          <p class="mt-4 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.detailsDescription') }}</p>
          <p class="mt-2 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.snapshotCaveat') }}</p>
          <p v-if="selectedItem.event_only" class="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-xs leading-5 text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">{{ t('admin.registrationRisk.eventOnlyWriteDisabled') }}</p>
          <div class="mt-4 grid gap-3 border-t border-gray-200 pt-4 text-xs text-gray-600 dark:border-dark-700 dark:text-gray-300 sm:grid-cols-3">
            <p v-if="!selectedItem.event_only"><span class="font-medium">{{ t('admin.registrationRisk.expires') }}:</span> {{ formatDate(selectedItem.expires_at) }}</p>
            <p v-if="!selectedItem.event_only"><span class="font-medium">{{ t('admin.registrationRisk.paymentStatus') }}:</span> {{ paymentStatusLabel(selectedItem) }}</p>
            <p v-if="selectedItem.manual_checkin_blocked"><span class="font-medium">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}:</span> {{ selectedItem.manual_checkin_reason || '-' }}</p>
          </div>
        </section>

        <section>
          <h3 class="mb-2 text-xs font-bold uppercase tracking-wider text-gray-400">{{ t('admin.registrationRisk.directEvidence') }}</h3>
          <div v-if="selectedItem.evidence?.length" class="space-y-2">
            <div v-for="entry in selectedItem.evidence" :key="`${entry.signal}-${entry.detail}`" class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800">
              <p class="text-sm font-medium text-gray-900 dark:text-white">{{ signalLabel(entry.signal) }}</p>
              <p class="mt-1 text-xs leading-5 text-gray-600 dark:text-gray-300">{{ evidenceDetail(entry.detail) }}</p>
            </div>
          </div>
          <p v-else class="rounded-lg bg-gray-50 p-3 text-sm text-gray-500 dark:bg-dark-900 dark:text-gray-400">{{ t('admin.registrationRisk.noEvidence') }}</p>
        </section>

        <section v-if="selectedItem.event_sources?.length || selectedItem.event_counts || selectedItem.last_event_at">
          <h3 class="mb-2 text-xs font-bold uppercase tracking-wider text-gray-400">{{ t('admin.registrationRisk.observedSources') }}</h3>
          <div class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800">
            <div v-if="selectedItem.event_sources?.length" class="flex flex-wrap gap-1.5">
              <span v-for="source in selectedItem.event_sources" :key="source" class="rounded bg-gray-100 px-2 py-1 text-xs text-gray-700 dark:bg-dark-700 dark:text-gray-200">{{ eventSourceLabel(source) }}</span>
            </div>
            <ul v-if="selectedItem.event_counts" class="mt-3 space-y-1 text-xs text-gray-600 dark:text-gray-300">
              <li v-for="entry in eventCountEntries(selectedItem.event_counts)" :key="entry.key">{{ t(entry.label) }}: {{ entry.count }}</li>
            </ul>
            <p v-if="selectedItem.last_event_at" class="mt-3 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.lastEvent') }}: {{ formatDate(selectedItem.last_event_at) }}</p>
          </div>
        </section>

        <section>
          <h3 class="mb-2 text-xs font-bold uppercase tracking-wider text-gray-400">{{ t('admin.registrationRisk.associationEvidence') }}</h3>
          <p class="mb-3 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs leading-5 text-amber-800 dark:border-amber-900/50 dark:bg-amber-900/20 dark:text-amber-200">{{ t('admin.registrationRisk.associationNotice') }}</p>
          <div class="space-y-3">
            <div>
              <p class="mb-1 text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.registrationRisk.relatedAccounts') }}</p>
              <ul v-if="selectedItem.related_accounts?.length" class="space-y-2">
                <li v-for="account in selectedItem.related_accounts" :key="account.user_id" class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800">
                  <p class="text-sm text-gray-900 dark:text-white">#{{ account.user_id }} {{ account.email || '-' }}</p>
                  <p v-if="account.signal_types?.length" class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ account.signal_types.map(relatedAccountSignalType).join(', ') }}</p>
                </li>
              </ul>
              <p v-else class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.noRelatedAccounts') }}</p>
            </div>
            <div>
              <p class="mb-1 text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.registrationRisk.checkinCorrelations') }}</p>
              <ul v-if="selectedItem.checkin_correlations?.length" class="space-y-2">
                <li v-for="account in selectedItem.checkin_correlations" :key="account.user_id" class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800">
                  <p class="text-sm text-gray-900 dark:text-white">#{{ account.user_id }} {{ account.email || '-' }}</p>
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ relationShortLabel(account.relation) }} · {{ t('admin.registrationRisk.sharedDays') }}: {{ account.shared_days }}<span v-if="account.latest_shared_at"> · {{ t('admin.registrationRisk.lastShared') }}: {{ formatDate(account.latest_shared_at) }}</span></p>
                  <details v-if="relationExplanation(account.relation) !== relationShortLabel(account.relation)" class="mt-1">
                    <summary class="cursor-pointer text-xs text-gray-400 transition-colors hover:text-gray-600 dark:hover:text-gray-300">{{ t('admin.registrationRisk.ruleDetails') }}</summary>
                    <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ relationExplanation(account.relation) }}</p>
                  </details>
                </li>
              </ul>
              <p v-else class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.noCheckinCorrelations') }}</p>
            </div>
          </div>
        </section>

        <div class="flex flex-wrap justify-end gap-2 border-t border-gray-200 pt-4 dark:border-dark-700">
          <button v-if="!selectedItem.event_only && selectedItem.action !== 'manual_lock'" :data-test="`risk-lock-detail-${selectedItem.user_id}`" type="button" class="btn btn-secondary" @click="openOverride(selectedItem, 'lock')">
            <Icon name="lock" size="sm" class="mr-1" />{{ t('admin.registrationRisk.lock') }}
          </button>
          <button v-if="!selectedItem.event_only && !selectedItem.manual_checkin_blocked && selectedItem.action !== 'manual_unlock'" :data-test="`risk-allow-detail-${selectedItem.user_id}`" type="button" class="btn btn-secondary" @click="openOverride(selectedItem, 'unlock')">
            <Icon name="check" size="sm" class="mr-1" />{{ t('admin.registrationRisk.unlock') }}
          </button>
          <button v-if="selectedItem.event_only" :data-test="`risk-review-checkin-detail-${selectedItem.user_id}`" type="button" class="btn btn-secondary" @click="openEventOnlyCheckinReview(selectedItem)">
            <Icon name="lock" size="sm" class="mr-1" />{{ t('admin.registrationRisk.reviewCheckin') }}
          </button>
        </div>
      </div>
    </BaseDialog>

    <BaseDialog :show="dialog.show" :title="dialog.mode === 'lock' ? t('admin.registrationRisk.lockTitle') : t('admin.registrationRisk.unlockTitle')" width="normal" @close="closeDialog">
      <div class="space-y-4">
        <div v-if="dialog.item" class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
          <p class="text-sm font-semibold text-gray-900 dark:text-white">#{{ dialog.item.user_id }} {{ dialog.item.email || '-' }}</p>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ reviewStatusLabel(dialog.item) }} · {{ t('admin.registrationRisk.score') }} {{ dialog.item.score }}</p>
          <div class="mt-2 space-y-1 text-xs text-gray-600 dark:text-gray-300">
            <p><span class="font-medium">{{ t('admin.registrationRisk.expires') }}:</span> {{ formatDate(dialog.item.expires_at) }}</p>
            <p v-if="!dialog.item.event_only"><span class="font-medium">{{ t('admin.registrationRisk.paymentStatus') }}:</span> {{ paymentStatusLabel(dialog.item) }}</p>
            <p v-if="hasPolicyAction(dialog.item)"><span class="font-medium">{{ t('admin.registrationRisk.riskPolicyActionRecord') }}:</span> {{ policyRestrictionDetail(dialog.item) }}</p>
            <p v-if="dialog.item.manual_checkin_blocked"><span class="font-medium">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}:</span> {{ dialog.item.manual_checkin_reason || '-' }}</p>
          </div>
          <p v-if="dialog.item.evidence?.length" class="mt-2 text-xs leading-5 text-gray-600 dark:text-gray-300">
            {{ t('admin.registrationRisk.decisionEvidence') }}: {{ dialog.item.evidence.map(entry => evidenceDetail(entry.detail)).join('；') }}
          </p>
        </div>
        <p class="text-sm text-gray-600 dark:text-gray-300">{{ dialog.mode === 'lock' ? t('admin.registrationRisk.lockHint') : t('admin.registrationRisk.unlockHint') }}</p>
        <div>
          <label class="input-label" for="registration-risk-reason">{{ t('admin.registrationRisk.reason') }}</label>
          <textarea id="registration-risk-reason" v-model="dialog.reason" class="input min-h-28" :placeholder="t('admin.registrationRisk.reasonPlaceholder')" maxlength="500" required />
          <p v-if="dialog.reasonTouched && !dialog.reason.trim()" class="mt-1 text-xs text-red-600 dark:text-red-400">{{ t('admin.registrationRisk.reasonRequired') }}</p>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="saving" @click="closeDialog">{{ t('admin.registrationRisk.cancel') }}</button>
          <button type="button" class="btn btn-primary" :disabled="saving" @click="submitOverride">{{ saving ? t('common.saving') : t('admin.registrationRisk.confirm') }}</button>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog :show="manualConfirm.show" :title="t('admin.registrationRisk.manualCheckinConfirmTitle')" width="normal" @close="manualConfirm.show = false">
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('admin.registrationRisk.manualCheckinConfirmHint', { userID: manualUser?.user_id }) }}</p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="saving" @click="manualConfirm.show = false">{{ t('admin.registrationRisk.cancel') }}</button>
          <button type="button" class="btn btn-primary" :disabled="saving" @click="submitManualCheckin(true)">{{ saving ? t('common.saving') : t('admin.registrationRisk.confirm') }}</button>
        </div>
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
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import Icon from '@/components/icons/Icon.vue'

type RiskView = 'queue' | 'manual'

const { t, te } = useI18n()
const appStore = useAppStore()
const activeView = ref<RiskView>('queue')
const onlyPending = ref(false)
const items = ref<RegistrationRiskItem[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const hasMore = ref(false)
const nextOffset = ref(0)
const saving = ref(false)
const errorMessage = ref('')
const failedAppend = ref(false)
const selectedItem = ref<RegistrationRiskItem | null>(null)
const detailsVisible = ref(false)
const searchQuery = ref('')
const manualUser = ref<Awaited<ReturnType<typeof registrationRiskAPI.searchUser>> | null>(null)
const manualReviewContext = ref<RegistrationRiskItem | null>(null)
const manualSearching = ref(false)
const manualSearchError = ref('')
const manualReason = ref('')
const manualReasonTouched = ref(false)
const manualConfirm = reactive({ show: false })
const dialog = reactive<{
  show: boolean
  mode: 'lock' | 'unlock'
  item: RegistrationRiskItem | null
  reason: string
  reasonTouched: boolean
}>({ show: false, mode: 'unlock', item: null, reason: '', reasonTouched: false })

const queueSummary = computed(() => ({
  loaded: items.value.length,
  high: items.value.filter(item => item.action === 'high').length,
  manual: items.value.filter(item => hasPolicyAction(item) || item.manual_checkin_blocked).length,
  eventOnly: items.value.filter(item => item.event_only).length,
}))

// Rows that need a human decision get visual emphasis; observation-only rows
// are de-emphasized so reviewers scan what matters first.
const visibleItems = computed(() => {
  if (!onlyPending.value) return items.value
  return items.value.filter(needsAttention)
})

function needsAttention(item: RegistrationRiskItem) {
  return item.event_only || hasPolicyAction(item) || item.manual_checkin_blocked
}

function rowEmphasisClass(item: RegistrationRiskItem) {
  if (!needsAttention(item)) return ''
  return item.action === 'high' || item.manual_checkin_blocked
    ? 'border-l-2 border-l-red-400 dark:border-l-red-500'
    : 'border-l-2 border-l-amber-400 dark:border-l-amber-500'
}

const headings = computed(() => [
  t('admin.registrationRisk.account'),
  t('admin.registrationRisk.reviewState'),
  t('admin.registrationRisk.signals'),
  t('admin.registrationRisk.recentClue'),
  t('admin.registrationRisk.restrictions'),
  t('common.actions'),
])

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
    failedAppend.value = false
  } catch (error: any) {
    failedAppend.value = append
    errorMessage.value = error?.message || t('admin.registrationRisk.loadFailed')
  } finally {
    loading.value = false
    loadingMore.value = false
  }
}

function setActiveView(view: RiskView) {
  activeView.value = view
  void nextTick(() => {
    resetPageScroll()
    window.setTimeout(resetPageScroll, 100)
  })
}

function resetPageScroll() {
  if (window.scrollX === 0 && window.scrollY === 0) return
  window.scrollTo(0, 0)
}

function retryLoad() {
  void load(failedAppend.value)
}

function signalLabel(signal: string) {
  const key = `admin.registrationRisk.signalLabels.${signal}`
  return te(key) ? t(key) : signal
}

function evidenceDetail(detail: string) {
  const key = `admin.registrationRisk.evidenceDetails.${detail}`
  return te(key) ? t(key) : detail
}

function eventSourceLabel(source: string) {
  const key = `admin.registrationRisk.eventSources.${source}`
  return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly')
}

function eventCountEntries(counts: NonNullable<RegistrationRiskItem['event_counts']>) {
  return [
    { key: 'fingerprint_repeats', label: 'admin.registrationRisk.eventCounts.fingerprintRepeats', shortLabel: 'admin.registrationRisk.eventCountShort.fingerprintRepeats', count: counts.fingerprint_repeats },
    { key: 'cluster_registrations', label: 'admin.registrationRisk.eventCounts.clusterRegistrations', shortLabel: 'admin.registrationRisk.eventCountShort.clusterRegistrations', count: counts.cluster_registrations },
    { key: 'checkin_pair_days', label: 'admin.registrationRisk.eventCounts.checkinPairDays', shortLabel: 'admin.registrationRisk.eventCountShort.checkinPairDays', count: counts.checkin_pair_days },
  ].filter(entry => entry.count > 0)
}

// In-table counts use compact labels; the verbose caveats stay in the
// detail dialog where reviewers have room to read them.
function eventCountSummary(item: RegistrationRiskItem) {
  const entries = item.event_counts ? eventCountEntries(item.event_counts) : []
  return entries.map(entry => `${t(entry.shortLabel)}: ${entry.count}`).join(' · ')
}

function signalEntries(item: RegistrationRiskItem) {
  const entries = item.event_only && item.event_sources?.length
    ? item.event_sources
    : (item.signals?.length ? item.signals : (item.event_sources || []))
  return [...new Set(entries)]
}

function signalEntryLabel(item: RegistrationRiskItem, signal: string) {
  if (item.signals?.includes(signal)) return signalLabel(signal)
  if (item.event_sources?.includes(signal)) return eventSourceLabel(signal)
  return signalLabel(signal)
}

// Table badges use short labels; the full caveat sentences live in the
// detail dialog where reviewers actually make the decision.
function signalBadgeLabel(item: RegistrationRiskItem, signal: string) {
  if (!item.signals?.includes(signal)) {
    const key = `admin.registrationRisk.eventSourceShort.${signal}`
    if (te(key)) return t(key)
  }
  return signalEntryLabel(item, signal)
}

function hasPolicyAction(item: RegistrationRiskItem) {
  return !item.event_only && ['medium', 'high', 'manual_lock'].includes(item.action)
}

function policyRestrictionDetail(item: RegistrationRiskItem) {
  if (item.action === 'medium') return t('admin.registrationRisk.medium')
  if (item.action === 'high') return t('admin.registrationRisk.high')
  if (item.action === 'manual_lock') return t('admin.registrationRisk.manualLock')
  return t('admin.registrationRisk.riskPolicyActionRecord')
}

function paymentStatusLabel(item: RegistrationRiskItem) {
  return item.payment_unlocked
    ? t('admin.registrationRisk.paymentUnlocked')
    : t('admin.registrationRisk.paymentLocked')
}

function relationExplanation(relation: string) {
  const key = `admin.registrationRisk.relationExplanations.${relation}`
  return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly')
}

// Compact relation labels for dense surfaces; the full determination rules
// remain available in the detail dialog behind a disclosure.
function relationShortLabel(relation: string) {
  const key = `admin.registrationRisk.relationShort.${relation}`
  return te(key) ? t(key) : t('admin.registrationRisk.relationAssociationOnly')
}

function relatedAccountSignalType(signalType: string) {
  const key = `admin.registrationRisk.relatedAccountSignalTypes.${signalType}`
  return te(key) ? t(key) : signalType
}

function actionLabel(action: string) {
  if (action === 'observe' || action === 'none') return t('admin.registrationRisk.observe')
  if (action === 'high') return t('admin.registrationRisk.high')
  if (action === 'medium') return t('admin.registrationRisk.medium')
  if (action === 'manual_lock') return t('admin.registrationRisk.manualLock')
  if (action === 'manual_unlock') return t('admin.registrationRisk.manualUnlock')
  return action
}

function profileStateLabel(item: RegistrationRiskItem) {
  return item.event_only
    ? t('admin.registrationRisk.eventOnlyProfile')
    : t('admin.registrationRisk.riskProfile')
}

function reviewStatusLabel(item: RegistrationRiskItem) {
  if (item.event_only) return t('admin.registrationRisk.eventOnly')
  return actionLabel(item.action)
}

function reviewStatusClass(item: RegistrationRiskItem) {
  if (item.event_only || item.action === 'none' || item.action === 'observe') return 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-gray-200'
  if (item.action === 'manual_unlock') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  if (item.action === 'medium') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
}

function scoreClass(item: RegistrationRiskItem) {
  if (item.event_only || item.score === 0) return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
  if (item.score >= 5) return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
  return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
}

function formatDate(value: string | null | undefined) {
  if (!value) return t('admin.registrationRisk.noExpiry')
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}

function openDetails(item: RegistrationRiskItem) {
  selectedItem.value = item
  detailsVisible.value = true
}

function closeDetails() {
  detailsVisible.value = false
  selectedItem.value = null
}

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
    manualSearchError.value = (error?.status ?? error?.response?.status) === 404
      ? t('admin.registrationRisk.userNotFound')
      : error?.message || t('admin.registrationRisk.searchFailed')
  } finally {
    manualSearching.value = false
  }
}

async function openEventOnlyCheckinReview(item: RegistrationRiskItem) {
  closeDetails()
  setActiveView('manual')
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
  resetPageScroll()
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
  } finally {
    saving.value = false
  }
}

function openOverride(item: RegistrationRiskItem, mode: 'lock' | 'unlock') {
  closeDetails()
  dialog.show = true
  dialog.mode = mode
  dialog.item = item
  dialog.reason = ''
  dialog.reasonTouched = false
}

function closeDialog() {
  if (!saving.value) dialog.show = false
}

async function submitOverride() {
  if (saving.value) return
  dialog.reasonTouched = true
  if (!dialog.item || !dialog.reason.trim()) return
  saving.value = true
  try {
    const userID = dialog.item.user_id
    const reason = dialog.reason.trim()
    if (dialog.mode === 'lock') await registrationRiskAPI.lock(userID, reason)
    else await registrationRiskAPI.unlock(userID, reason)
    appStore.showSuccess(t(dialog.mode === 'lock' ? 'admin.registrationRisk.lockSuccess' : 'admin.registrationRisk.unlockSuccess'))
    dialog.show = false
    dialog.item = null
    await load()
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.registrationRisk.operationFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void load()
})
</script>
