<template>
  <div class="space-y-5">
    <section class="rounded-lg border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-900/60 sm:p-5">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div class="min-w-0">
          <p class="text-lg font-semibold text-gray-900 dark:text-white">#{{ item.user_id }}</p>
          <p class="mt-1 break-all text-sm text-gray-600 dark:text-gray-300">{{ item.email || '-' }}</p>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ profileStateLabel(item, t) }}</p>
        </div>
        <div class="flex flex-wrap gap-2">
          <span class="rounded-full px-2 py-1 text-xs font-semibold" :class="reviewStatusClass(item)">
            {{ reviewStatusLabel(item, t) }}
          </span>
          <span
            v-if="!item.event_only"
            class="rounded px-2 py-1 text-xs font-medium"
            :class="item.score >= 5 ? 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300' : item.score > 0 ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300' : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'"
          >
            {{ t('admin.registrationRisk.score') }} {{ item.score }}
          </span>
          <span
            v-if="hasPolicyAction(item)"
            class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300"
          >
            {{ t('admin.registrationRisk.riskPolicyActionRecord') }}: {{ policyRestrictionDetail(item, t) }}
          </span>
          <span
            v-if="!item.event_only && item.payment_unlocked"
            class="rounded bg-emerald-100 px-2 py-1 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
          >
            {{ t('admin.registrationRisk.paymentUnlocked') }}
          </span>
          <span
            v-if="item.manual_checkin_blocked"
            class="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300"
          >
            {{ t('admin.registrationRisk.manualCheckinBlocked') }}
          </span>
        </div>
      </div>
      <p class="mt-3 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.detailsDescription') }}</p>
      <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.snapshotCaveat') }}</p>
      <p v-if="item.event_only" class="mt-2 rounded-lg bg-amber-50 px-3 py-2 text-xs leading-5 text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">
        {{ t('admin.registrationRisk.eventOnlyWriteDisabled') }}
      </p>
      <div
        v-if="!item.event_only || item.manual_checkin_blocked"
        class="mt-4 grid gap-3 border-t border-gray-200 pt-4 text-xs text-gray-600 dark:border-dark-700 dark:text-gray-300 sm:grid-cols-3"
      >
        <p v-if="!item.event_only">
          <span class="font-medium">{{ t('admin.registrationRisk.expires') }}:</span> {{ formatRiskDate(item.expires_at, t) }}
        </p>
        <p v-if="!item.event_only">
          <span class="font-medium">{{ t('admin.registrationRisk.paymentStatus') }}:</span> {{ paymentStatusLabel(item, t) }}
        </p>
        <p v-if="item.manual_checkin_blocked">
          <span class="font-medium">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}:</span> {{ item.manual_checkin_reason || '-' }}
        </p>
      </div>
    </section>

    <section>
      <h3 class="mb-2 text-xs font-bold uppercase tracking-wider text-gray-400">{{ t('admin.registrationRisk.directEvidence') }}</h3>
      <div v-if="item.evidence?.length" class="space-y-2">
        <div
          v-for="entry in item.evidence"
          :key="`${entry.signal}-${entry.detail}`"
          class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800"
        >
          <p class="text-sm font-medium text-gray-900 dark:text-white">{{ signalLabel(entry.signal, t, te) }}</p>
          <p class="mt-1 text-xs leading-5 text-gray-600 dark:text-gray-300">{{ evidenceDetail(entry.detail, t, te) }}</p>
        </div>
      </div>
      <p v-else class="rounded-lg bg-gray-50 p-3 text-sm text-gray-500 dark:bg-dark-900 dark:text-gray-400">
        {{ t('admin.registrationRisk.noEvidence') }}
      </p>
    </section>

    <section v-if="item.event_sources?.length || item.event_counts || item.last_event_at">
      <h3 class="mb-2 text-xs font-bold uppercase tracking-wider text-gray-400">{{ t('admin.registrationRisk.observedSources') }}</h3>
      <div class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800">
        <div v-if="item.event_sources?.length" class="flex flex-wrap gap-1.5">
          <span
            v-for="source in item.event_sources"
            :key="source"
            class="rounded bg-gray-100 px-2 py-1 text-xs text-gray-700 dark:bg-dark-700 dark:text-gray-200"
          >
            {{ eventSourceLabel(source, t, te) }}
          </span>
        </div>
        <ul v-if="item.event_counts" class="mt-3 space-y-1 text-xs text-gray-600 dark:text-gray-300">
          <li v-for="entry in eventCountEntries(item.event_counts)" :key="entry.key">{{ t(entry.label) }}: {{ entry.count }}</li>
        </ul>
        <p v-if="item.last_event_at" class="mt-3 text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.registrationRisk.lastEvent') }}: {{ formatRiskDate(item.last_event_at, t) }}
        </p>
      </div>
    </section>

    <section>
      <h3 class="mb-2 text-xs font-bold uppercase tracking-wider text-gray-400">{{ t('admin.registrationRisk.associationEvidence') }}</h3>
      <p class="mb-3 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs leading-5 text-amber-800 dark:border-amber-900/50 dark:bg-amber-900/20 dark:text-amber-200">
        {{ t('admin.registrationRisk.associationNotice') }}
      </p>
      <div class="space-y-3">
        <div>
          <p class="mb-1 text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.registrationRisk.relatedAccounts') }}</p>
          <ul v-if="item.related_accounts?.length" class="space-y-2">
            <li
              v-for="account in item.related_accounts"
              :key="account.user_id"
              class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800"
            >
              <p class="text-sm text-gray-900 dark:text-white">#{{ account.user_id }} {{ account.email || '-' }}</p>
              <p v-if="account.signal_types?.length" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ account.signal_types.map(st => relatedAccountSignalType(st, t, te)).join(', ') }}
              </p>
            </li>
          </ul>
          <p v-else class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.noRelatedAccounts') }}</p>
        </div>
        <div>
          <p class="mb-1 text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.registrationRisk.checkinCorrelations') }}</p>
          <ul v-if="item.checkin_correlations?.length" class="space-y-2">
            <li
              v-for="account in item.checkin_correlations"
              :key="account.user_id"
              class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800"
            >
              <p class="text-sm text-gray-900 dark:text-white">#{{ account.user_id }} {{ account.email || '-' }}</p>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ relationShortLabel(account.relation, t, te) }} · {{ t('admin.registrationRisk.sharedDays') }}: {{ account.shared_days }}
                <span v-if="account.latest_shared_at"> · {{ t('admin.registrationRisk.lastShared') }}: {{ formatRiskDate(account.latest_shared_at, t) }}</span>
              </p>
              <details v-if="relationExplanation(account.relation, t, te) !== relationShortLabel(account.relation, t, te)" class="mt-1">
                <summary class="cursor-pointer text-xs text-gray-400 transition-colors hover:text-gray-600 dark:hover:text-gray-300">
                  {{ t('admin.registrationRisk.ruleDetails') }}
                </summary>
                <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400">{{ relationExplanation(account.relation, t, te) }}</p>
              </details>
            </li>
          </ul>
          <p v-else class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.noCheckinCorrelations') }}</p>
        </div>
      </div>
    </section>

    <section data-testid="risk-audit-timeline">
      <h3 class="mb-2 text-xs font-bold uppercase tracking-wider text-gray-400">{{ t('admin.registrationRisk.auditTimeline') }}</h3>
      <p v-if="auditLoading" class="rounded-lg bg-gray-50 p-3 text-xs text-gray-500 dark:bg-dark-900 dark:text-gray-400">
        {{ t('admin.registrationRisk.auditLoading') }}
      </p>
      <p v-else-if="auditError" class="rounded-lg bg-red-50 p-3 text-xs text-red-700 dark:bg-red-900/20 dark:text-red-300">
        {{ auditError }}
      </p>
      <ul v-else-if="auditItems.length" class="space-y-2">
        <li
          v-for="entry in auditItems"
          :key="entry.id"
          class="rounded-lg border border-gray-200 bg-white p-3 dark:border-dark-700 dark:bg-dark-800"
        >
          <div class="flex flex-wrap items-center gap-2">
            <span class="rounded px-2 py-0.5 text-xs font-medium" :class="auditBadgeClass(entry.action)">
              {{ auditActionLabel(entry, t, te) }}
            </span>
            <span v-if="entry.risk_score > 0" class="text-xs text-gray-500 dark:text-gray-400">
              {{ t('admin.registrationRisk.auditScoreLabel', { score: entry.risk_score }) }}
            </span>
            <span v-if="entry.group_id" class="rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-600 dark:bg-dark-700 dark:text-gray-300">
              {{ t('admin.registrationRisk.auditGroupTag', { id: entry.group_id.slice(0, 8) }) }}
            </span>
            <span class="ml-auto text-xs text-gray-500 dark:text-gray-400">{{ formatRiskDate(entry.created_at, t) }}</span>
          </div>
          <p v-if="entry.reason" class="mt-1.5 text-xs text-gray-700 dark:text-gray-300">{{ entry.reason }}</p>
          <div v-if="entry.signals?.length" class="mt-1.5 flex flex-wrap gap-1">
            <span
              v-for="sig in entry.signals"
              :key="sig"
              class="rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-600 dark:bg-dark-700 dark:text-gray-300"
            >
              {{ signalLabel(sig, t, te) }}
            </span>
          </div>
        </li>
      </ul>
      <p v-else class="rounded-lg bg-gray-50 p-3 text-sm text-gray-500 dark:bg-dark-900 dark:text-gray-400">
        {{ t('admin.registrationRisk.noAuditLogs') }}
      </p>
    </section>

    <div class="flex flex-wrap justify-end gap-2 border-t border-gray-200 pt-4 dark:border-dark-700">
      <button
        v-if="showInspectorShortcut"
        type="button"
        :data-test="`risk-open-inspector-${item.user_id}`"
        class="btn btn-secondary mr-auto"
        @click="emit('open-inspector', item)"
      >
        <Icon name="search" size="sm" class="mr-1" />{{ t('admin.registrationRisk.openInInspector') }}
      </button>
      <button
        v-if="item.action !== 'manual_lock'"
        :data-test="`risk-lock-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary"
        @click="emit('action', item, 'lock')"
      >
        <Icon name="lock" size="sm" class="mr-1" />{{ t('admin.registrationRisk.lock') }}
      </button>
      <button
        v-if="item.action !== 'manual_unlock'"
        :data-test="`risk-allow-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary"
        @click="emit('action', item, 'unlock')"
      >
        <Icon name="check" size="sm" class="mr-1" />{{ t('admin.registrationRisk.unlock') }}
      </button>
      <button
        v-if="!item.manual_checkin_blocked"
        :data-test="`risk-checkin-block-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary"
        @click="emit('action', item, 'checkin_block')"
      >
        <Icon name="ban" size="sm" class="mr-1" />{{ t('admin.registrationRisk.manualCheckinBlock') }}
      </button>
      <button
        v-else
        :data-test="`risk-checkin-unblock-detail-${item.user_id}`"
        type="button"
        class="btn btn-secondary"
        @click="emit('action', item, 'checkin_unblock')"
      >
        <Icon name="checkCircle" size="sm" class="mr-1" />{{ t('admin.registrationRisk.checkinUnblockAction') }}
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
