<template>
  <div class="space-y-5">
    <!-- Account Overview Card -->
    <section class="rounded-xl border border-gray-200/80 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-900/50 sm:p-5">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div class="flex min-w-0 items-start gap-3">
          <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary-100 text-sm font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
            #{{ item.user_id }}
          </span>
          <div class="min-w-0">
            <p class="text-base font-semibold text-gray-900 dark:text-white">#{{ item.user_id }}</p>
            <p class="mt-0.5 break-all text-sm text-gray-600 dark:text-gray-300">{{ item.email || '-' }}</p>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ profileStateLabel(item, t) }}</p>
          </div>
        </div>
        <div class="flex flex-wrap gap-1.5">
          <span class="rounded-full px-2.5 py-0.5 text-xs font-semibold" :class="reviewStatusClass(item)">
            {{ reviewStatusLabel(item, t) }}
          </span>
          <span
            v-if="!item.event_only"
            class="rounded-full px-2.5 py-0.5 text-xs font-semibold tabular-nums"
            :class="item.score >= 5
              ? 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
              : item.score > 0
                ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-200'
                : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'"
          >
            {{ t('admin.registrationRisk.score') }} {{ item.score }}
          </span>
          <span
            v-if="hasPolicyAction(item)"
            class="rounded-full bg-red-100 px-2.5 py-0.5 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300"
          >
            {{ t('admin.registrationRisk.riskPolicyActionRecord') }}: {{ policyRestrictionDetail(item, t) }}
          </span>
          <span
            v-if="!item.event_only && item.payment_unlocked"
            class="rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
          >
            {{ t('admin.registrationRisk.paymentUnlocked') }}
          </span>
          <span
            v-if="item.manual_checkin_blocked"
            class="rounded-full bg-red-100 px-2.5 py-0.5 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300"
          >
            {{ t('admin.registrationRisk.manualCheckinBlocked') }}
          </span>
        </div>
      </div>

      <p class="mt-3 text-xs leading-5 text-gray-500 dark:text-dark-400">{{ t('admin.registrationRisk.detailsDescription') }}</p>
      <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-dark-400">{{ t('admin.registrationRisk.snapshotCaveat') }}</p>

      <p v-if="item.event_only" class="mt-3 rounded-xl border border-amber-200/80 bg-amber-50/90 px-3 py-2 text-xs leading-5 text-amber-800 dark:border-amber-900/50 dark:bg-amber-900/20 dark:text-amber-200">
        {{ t('admin.registrationRisk.eventOnlyWriteDisabled') }}
      </p>

      <div
        v-if="!item.event_only || item.manual_checkin_blocked"
        class="mt-4 grid gap-3 border-t border-gray-200/80 pt-3.5 text-xs text-gray-600 dark:border-dark-700 dark:text-gray-300 sm:grid-cols-3"
      >
        <p v-if="!item.event_only">
          <span class="font-medium text-gray-500 dark:text-dark-400">{{ t('admin.registrationRisk.expires') }}:</span>
          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ formatRiskDate(item.expires_at, t) }}</span>
        </p>
        <p v-if="!item.event_only">
          <span class="font-medium text-gray-500 dark:text-dark-400">{{ t('admin.registrationRisk.paymentStatus') }}:</span>
          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ paymentStatusLabel(item, t) }}</span>
        </p>
        <p v-if="item.manual_checkin_blocked">
          <span class="font-medium text-gray-500 dark:text-dark-400">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}:</span>
          <span class="ml-1 font-medium text-gray-900 dark:text-white">{{ item.manual_checkin_reason || '-' }}</span>
        </p>
      </div>
    </section>

    <!-- Direct Evidence -->
    <section>
      <h3 class="mb-2.5 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
        {{ t('admin.registrationRisk.directEvidence') }}
      </h3>
      <div v-if="item.evidence?.length" class="grid gap-2.5 sm:grid-cols-2">
        <div
          v-for="entry in item.evidence"
          :key="`${entry.signal}-${entry.detail}`"
          class="rounded-xl border border-gray-200/80 bg-white/80 p-3.5 dark:border-dark-700 dark:bg-dark-800/80"
        >
          <p class="text-sm font-semibold text-gray-900 dark:text-white">{{ signalLabel(entry.signal, t, te) }}</p>
          <p class="mt-1 text-xs leading-5 text-gray-600 dark:text-gray-300">{{ evidenceDetail(entry.detail, t, te) }}</p>
        </div>
      </div>
      <p v-else class="rounded-xl bg-gray-50/80 p-3.5 text-sm text-gray-500 dark:bg-dark-900/50 dark:text-dark-400">
        {{ t('admin.registrationRisk.noEvidence') }}
      </p>
    </section>

    <!-- Observed Event Sources -->
    <section v-if="item.event_sources?.length || item.event_counts || item.last_event_at">
      <h3 class="mb-2.5 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
        {{ t('admin.registrationRisk.observedSources') }}
      </h3>
      <div class="rounded-xl border border-gray-200/80 bg-white/80 p-3.5 dark:border-dark-700 dark:bg-dark-800/80">
        <div v-if="item.event_sources?.length" class="flex flex-wrap gap-1.5">
          <span
            v-for="source in item.event_sources"
            :key="source"
            class="rounded-md bg-gray-100 px-2.5 py-1 text-xs font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200"
          >
            {{ eventSourceLabel(source, t, te) }}
          </span>
        </div>
        <ul v-if="item.event_counts" class="mt-3 space-y-1 text-xs text-gray-600 dark:text-gray-300">
          <li v-for="entry in eventCountEntries(item.event_counts)" :key="entry.key">
            {{ t(entry.label) }}: <strong class="tabular-nums text-gray-900 dark:text-white">{{ entry.count }}</strong>
          </li>
        </ul>
        <p v-if="item.last_event_at" class="mt-3 text-xs tabular-nums text-gray-500 dark:text-dark-400">
          {{ t('admin.registrationRisk.lastEvent') }}: {{ formatRiskDate(item.last_event_at, t) }}
        </p>
      </div>
    </section>

    <!-- Association Evidence -->
    <section>
      <h3 class="mb-2.5 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
        {{ t('admin.registrationRisk.associationEvidence') }}
      </h3>
      <p class="mb-3 rounded-xl border border-amber-200/80 bg-amber-50/90 px-3.5 py-2.5 text-xs leading-5 text-amber-800 dark:border-amber-900/50 dark:bg-amber-900/20 dark:text-amber-200">
        {{ t('admin.registrationRisk.associationNotice') }}
      </p>
      <div class="grid gap-4 md:grid-cols-2">
        <div class="space-y-2">
          <p class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.registrationRisk.relatedAccounts') }}</p>
          <ul v-if="item.related_accounts?.length" class="space-y-2">
            <li
              v-for="account in item.related_accounts"
              :key="account.user_id"
              class="rounded-xl border border-gray-200/80 bg-white/80 p-3 dark:border-dark-700 dark:bg-dark-800/80"
            >
              <p class="text-sm font-medium text-gray-900 dark:text-white">#{{ account.user_id }} {{ account.email || '-' }}</p>
              <p v-if="account.signal_types?.length" class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ account.signal_types.map((st) => relatedAccountSignalType(st, t, te)).join(', ') }}
              </p>
            </li>
          </ul>
          <p v-else class="rounded-xl bg-gray-50/80 p-3 text-xs text-gray-500 dark:bg-dark-900/50 dark:text-dark-400">
            {{ t('admin.registrationRisk.noRelatedAccounts') }}
          </p>
        </div>
        <div class="space-y-2">
          <p class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.registrationRisk.checkinCorrelations') }}</p>
          <ul v-if="item.checkin_correlations?.length" class="space-y-2">
            <li
              v-for="account in item.checkin_correlations"
              :key="account.user_id"
              class="rounded-xl border border-gray-200/80 bg-white/80 p-3 dark:border-dark-700 dark:bg-dark-800/80"
            >
              <p class="text-sm font-medium text-gray-900 dark:text-white">#{{ account.user_id }} {{ account.email || '-' }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ relationShortLabel(account.relation, t, te) }} · {{ t('admin.registrationRisk.sharedDays') }}: {{ account.shared_days }}
                <span v-if="account.latest_shared_at"> · {{ t('admin.registrationRisk.lastShared') }}: {{ formatRiskDate(account.latest_shared_at, t) }}</span>
              </p>
              <details v-if="relationExplanation(account.relation, t, te) !== relationShortLabel(account.relation, t, te)" class="mt-1.5">
                <summary class="cursor-pointer text-xs text-primary-600 transition-colors hover:underline dark:text-primary-400">
                  {{ t('admin.registrationRisk.ruleDetails') }}
                </summary>
                <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-dark-400">{{ relationExplanation(account.relation, t, te) }}</p>
              </details>
            </li>
          </ul>
          <p v-else class="rounded-xl bg-gray-50/80 p-3 text-xs text-gray-500 dark:bg-dark-900/50 dark:text-dark-400">
            {{ t('admin.registrationRisk.noCheckinCorrelations') }}
          </p>
        </div>
      </div>
    </section>

    <!-- Audit Timeline -->
    <section data-testid="risk-audit-timeline">
      <h3 class="mb-2.5 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
        {{ t('admin.registrationRisk.auditTimeline') }}
      </h3>
      <p v-if="auditLoading" class="rounded-xl bg-gray-50/80 p-3.5 text-xs text-gray-500 dark:bg-dark-900/50 dark:text-dark-400">
        {{ t('admin.registrationRisk.auditLoading') }}
      </p>
      <p v-else-if="auditError" class="rounded-xl border border-red-200 bg-red-50/90 p-3.5 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300">
        {{ auditError }}
      </p>
      <ul v-else-if="auditItems.length" class="space-y-2.5">
        <li
          v-for="entry in auditItems"
          :key="entry.id"
          class="rounded-xl border border-gray-200/80 bg-white/80 p-3.5 dark:border-dark-700 dark:bg-dark-800/80"
        >
          <div class="flex flex-wrap items-center gap-2">
            <span class="rounded-full px-2.5 py-0.5 text-xs font-semibold" :class="auditBadgeClass(entry.action)">
              {{ auditActionLabel(entry, t, te) }}
            </span>
            <span v-if="entry.risk_score > 0" class="text-xs font-medium tabular-nums text-gray-500 dark:text-dark-400">
              {{ t('admin.registrationRisk.auditScoreLabel', { score: entry.risk_score }) }}
            </span>
            <span v-if="entry.group_id" class="rounded-md bg-gray-100 px-1.5 py-0.5 font-mono text-[11px] text-gray-600 dark:bg-dark-700 dark:text-gray-300">
              {{ t('admin.registrationRisk.auditGroupTag', { id: entry.group_id.slice(0, 8) }) }}
            </span>
            <span class="ml-auto text-xs tabular-nums text-gray-500 dark:text-dark-400">{{ formatRiskDate(entry.created_at, t) }}</span>
          </div>
          <p v-if="entry.reason" class="mt-2 text-xs leading-5 text-gray-700 dark:text-gray-300">{{ entry.reason }}</p>
          <div v-if="entry.signals?.length" class="mt-2 flex flex-wrap gap-1">
            <span
              v-for="sig in entry.signals"
              :key="sig"
              class="rounded-md bg-gray-100 px-2 py-0.5 text-[11px] text-gray-600 dark:bg-dark-700 dark:text-gray-300"
            >
              {{ signalLabel(sig, t, te) }}
            </span>
          </div>
        </li>
      </ul>
      <p v-else class="rounded-xl bg-gray-50/80 p-3.5 text-sm text-gray-500 dark:bg-dark-900/50 dark:text-dark-400">
        {{ t('admin.registrationRisk.noAuditLogs') }}
      </p>
    </section>

    <!-- Action Bar -->
    <div class="flex flex-wrap justify-end gap-2 border-t border-gray-200/80 pt-4 dark:border-dark-700">
      <button
        v-if="showInspectorShortcut"
        type="button"
        :data-test="`risk-open-inspector-${item.user_id}`"
        class="btn btn-secondary btn-sm mr-auto"
        @click="emit('open-inspector', item)"
      >
        <Icon name="search" size="sm" />
        {{ t('admin.registrationRisk.openInInspector') }}
      </button>
      <button
        v-if="item.action !== 'manual_lock'"
        :data-test="`risk-lock-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary btn-sm text-red-600 hover:text-red-700 dark:text-red-400 dark:hover:text-red-300"
        @click="emit('action', item, 'lock')"
      >
        <Icon name="lock" size="sm" />
        {{ t('admin.registrationRisk.lock') }}
      </button>
      <button
        v-if="item.action !== 'manual_unlock'"
        :data-test="`risk-allow-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary btn-sm text-emerald-700 hover:text-emerald-800 dark:text-emerald-400 dark:hover:text-emerald-300"
        @click="emit('action', item, 'unlock')"
      >
        <Icon name="check" size="sm" />
        {{ t('admin.registrationRisk.unlock') }}
      </button>
      <button
        v-if="!item.manual_checkin_blocked"
        :data-test="`risk-checkin-block-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary btn-sm text-amber-700 hover:text-amber-800 dark:text-amber-300 dark:hover:text-amber-200"
        @click="emit('action', item, 'checkin_block')"
      >
        <Icon name="ban" size="sm" />
        {{ t('admin.registrationRisk.manualCheckinBlock') }}
      </button>
      <button
        v-else
        :data-test="`risk-checkin-unblock-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary btn-sm text-emerald-700 hover:text-emerald-800 dark:text-emerald-400 dark:hover:text-emerald-300"
        @click="emit('action', item, 'checkin_unblock')"
      >
        <Icon name="checkCircle" size="sm" />
        {{ t('admin.registrationRisk.checkinUnblockAction') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type {
  RegistrationRiskAuditItem,
  RegistrationRiskGroupAction,
  RegistrationRiskItem,
} from './admin-api'
import {
  auditActionLabel,
  auditBadgeClass,
  eventCountEntries,
  eventSourceLabel,
  evidenceDetail,
  formatRiskDate,
  hasPolicyAction,
  paymentStatusLabel,
  policyRestrictionDetail,
  profileStateLabel,
  relatedAccountSignalType,
  relationExplanation,
  relationShortLabel,
  reviewStatusClass,
  reviewStatusLabel,
  signalLabel,
} from './risk-helpers'

withDefaults(defineProps<{
  item: RegistrationRiskItem
  auditItems?: RegistrationRiskAuditItem[]
  auditLoading?: boolean
  auditError?: string
  showInspectorShortcut?: boolean
}>(), {
  auditItems: () => [],
  auditLoading: false,
  auditError: '',
  showInspectorShortcut: false,
})

const emit = defineEmits<{
  action: [item: RegistrationRiskItem, action: RegistrationRiskGroupAction]
  'open-inspector': [item: RegistrationRiskItem]
}>()

const { t, te } = useI18n()
</script>
