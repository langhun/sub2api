<template>
  <article
    class="card flex flex-col overflow-hidden p-0 transition-shadow hover:shadow-md"
    :class="selectedIds.length > 0 ? 'ring-2 ring-primary-500/40' : ''"
    :data-risk-group="group.group_id"
    :data-group-kind="isCluster ? 'cluster' : 'singleton'"
  >
    <!-- Group Card Header -->
    <header class="border-b border-gray-100 bg-gray-50/70 px-4 py-3 dark:border-dark-700/80 dark:bg-dark-800/60">
      <div class="flex flex-wrap items-start justify-between gap-2.5">
        <div class="flex min-w-0 flex-1 items-start gap-2.5">
          <span
            class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-xs font-semibold"
            :class="isCluster
              ? 'bg-sky-100 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300'
              : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-300'"
          >
            <Icon :name="isCluster ? 'users' : 'user'" size="sm" />
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-1.5">
              <h3 class="min-w-0 max-w-full break-all text-sm font-semibold text-gray-900 dark:text-white sm:truncate">
                <template v-if="isCluster">
                  {{ t('admin.registrationRisk.groupHeading') }} · {{ group.member_count }} {{ t('admin.registrationRisk.accounts') }}
                </template>
                <template v-else>
                  #{{ group.members[0]?.user_id }} {{ group.members[0]?.email || '-' }}
                </template>
              </h3>
              <span
                class="rounded-full px-2 py-0.5 text-[11px] font-semibold"
                :class="categoryBadgeClass(group.strongest_category)"
              >
                {{ categoryLabel(group.strongest_category, t, te) }}
              </span>
              <span
                v-if="pendingCount > 0"
                class="rounded-full bg-amber-100 px-2 py-0.5 text-[11px] font-semibold text-amber-800 dark:bg-amber-900/30 dark:text-amber-200"
              >
                {{ t('admin.registrationRisk.groupPendingBadge', { count: pendingCount }) }}
              </span>
              <span
                v-if="group.partial"
                class="rounded-full bg-amber-100 px-2 py-0.5 text-[11px] font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-200"
              >
                {{ t('admin.registrationRisk.partialGroup') }}
              </span>
            </div>
            <div class="mt-1 flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-[11px] text-gray-500 dark:text-dark-400">
              <time class="tabular-nums">
                {{ group.latest_evidence_at ? formatRiskDate(group.latest_evidence_at, t) : t('admin.registrationRisk.noRecentClue') }}
              </time>
              <span v-if="selectedIds.length > 0" class="font-medium text-primary-600 dark:text-primary-400">
                · {{ t('admin.registrationRisk.selectedSummaryPill', { count: selectedIds.length }) }}
              </span>
              <span v-if="isCluster && group.members.length > maxRiskBulkAccounts">
                · {{ t('admin.registrationRisk.bulkAccountLimit', { count: maxRiskBulkAccounts }) }}
              </span>
            </div>
          </div>
        </div>

        <button
          v-if="isCluster"
          type="button"
          class="btn btn-secondary btn-sm shrink-0 px-2.5 py-1 text-xs"
          :disabled="group.partial || group.members.length > maxRiskBulkAccounts"
          :data-test="'risk-select-group-' + group.group_id"
          @click="toggleSelectAll"
        >
          {{ allSelected ? t('admin.registrationRisk.clearSelection') : t('admin.registrationRisk.selectGroupAll') }}
        </button>
      </div>
    </header>

    <!-- Member List -->
    <div class="flex flex-1 flex-col p-3.5 sm:p-4">
      <ul class="divide-y divide-gray-100 dark:divide-dark-700/80">
        <li
          v-for="member in group.members"
          :key="member.user_id"
          :data-risk-row="member.user_id"
          class="flex flex-col gap-2.5 py-3 first:pt-0 last:pb-0"
          :class="[rowEmphasisClass(member), needsAttention(member) ? 'pl-2.5' : '']"
        >
          <div class="flex min-w-0 items-start gap-2.5">
            <input
              :checked="selectedIds.includes(member.user_id)"
              type="checkbox"
              :disabled="group.partial || (selectedIds.length >= maxRiskBulkAccounts && !selectedIds.includes(member.user_id))"
              :aria-label="t('admin.registrationRisk.selectAccount') + ' #' + member.user_id"
              class="mt-1 h-4 w-4 shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600"
              @change="emit('toggle-member', group, member.user_id, ($event.target as HTMLInputElement).checked)"
            />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <p class="min-w-0 max-w-full break-all text-sm font-semibold text-gray-900 dark:text-white sm:truncate">
                  #{{ member.user_id }}
                  <span class="font-normal text-gray-600 dark:text-gray-300">{{ member.email || '-' }}</span>
                </p>
                <span class="rounded-full px-2 py-0.5 text-[11px] font-semibold" :class="reviewStatusClass(member)">
                  {{ reviewStatusLabel(member, t) }}
                </span>
                <span
                  v-if="!member.event_only && member.score > 0"
                  class="rounded-full px-2 py-0.5 text-[11px] font-semibold tabular-nums"
                  :class="member.score >= 5
                    ? 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
                    : 'bg-amber-50 text-amber-800 dark:bg-amber-900/30 dark:text-amber-200'"
                >
                  {{ t('admin.registrationRisk.score') }} {{ member.score }}
                </span>
                <span
                  v-if="member.manual_checkin_blocked"
                  class="rounded-full bg-red-100 px-2 py-0.5 text-[11px] font-semibold text-red-700 dark:bg-red-900/30 dark:text-red-300"
                >
                  {{ t('admin.registrationRisk.manualCheckinBlocked') }}
                </span>
              </div>
              <p class="mt-1 truncate text-xs text-gray-500 dark:text-dark-400">
                {{ profileStateLabel(member, t) }}
                <template v-if="hasPolicyAction(member)">
                  · {{ t('admin.registrationRisk.riskPolicyActionRecord') }}: {{ policyRestrictionDetail(member, t) }}
                </template>
                <template v-if="member.last_event_at">
                  · {{ formatRiskDate(member.last_event_at, t) }}
                </template>
              </p>
              <div v-if="signalEntries(member).length" class="mt-2 flex flex-wrap gap-1.5">
                <span
                  v-for="signal in signalEntries(member)"
                  :key="signal"
                  class="rounded-md bg-gray-100 px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200"
                >
                  {{ signalBadgeLabel(member, signal, t, te) }}
                </span>
              </div>
            </div>
          </div>

          <!-- Per-Account Actions -->
          <div class="flex flex-wrap items-center gap-1.5 pl-6">
            <button
              type="button"
              :data-test="'risk-details-' + member.user_id"
              class="btn btn-secondary btn-sm px-2.5 py-1 text-xs"
              @click="emit('open-details', member)"
            >
              <Icon name="eye" size="xs" />
              {{ t('admin.registrationRisk.details') }}
            </button>
            <button
              v-if="member.action !== 'manual_lock'"
              type="button"
              :data-test="'risk-lock-' + member.user_id"
              class="btn btn-secondary btn-sm px-2.5 py-1 text-xs text-red-600 hover:text-red-700 dark:text-red-400 dark:hover:text-red-300"
              @click="emit('open-action', member, 'lock')"
            >
              <Icon name="lock" size="xs" />
              {{ t('admin.registrationRisk.lock') }}
            </button>
            <button
              v-if="member.action !== 'manual_unlock'"
              type="button"
              :data-test="'risk-allow-' + member.user_id"
              class="btn btn-secondary btn-sm px-2.5 py-1 text-xs text-emerald-700 hover:text-emerald-800 dark:text-emerald-400 dark:hover:text-emerald-300"
              @click="emit('open-action', member, 'unlock')"
            >
              <Icon name="check" size="xs" />
              {{ t('admin.registrationRisk.unlock') }}
            </button>
            <button
              v-if="!member.manual_checkin_blocked"
              type="button"
              :data-test="'risk-checkin-block-' + member.user_id"
              class="btn btn-secondary btn-sm px-2.5 py-1 text-xs text-amber-700 hover:text-amber-800 dark:text-amber-300 dark:hover:text-amber-200"
              @click="emit('open-action', member, 'checkin_block')"
            >
              <Icon name="ban" size="xs" />
              {{ t('admin.registrationRisk.manualCheckinBlock') }}
            </button>
            <button
              v-else
              type="button"
              :data-test="'risk-checkin-unblock-' + member.user_id"
              class="btn btn-secondary btn-sm px-2.5 py-1 text-xs text-emerald-700 hover:text-emerald-800 dark:text-emerald-400 dark:hover:text-emerald-300"
              @click="emit('open-action', member, 'checkin_unblock')"
            >
              <Icon name="checkCircle" size="xs" />
              {{ t('admin.registrationRisk.checkinUnblockAction') }}
            </button>
          </div>
        </li>
      </ul>

      <!-- Expandable Cross-Account Evidence -->
      <details
        v-if="isCluster && group.evidence?.length"
        class="group/ev mt-3.5 rounded-xl border border-gray-200/80 bg-gray-50/70 px-3.5 py-2.5 dark:border-dark-700 dark:bg-dark-900/40"
      >
        <summary class="flex cursor-pointer list-none items-center justify-between gap-2 text-xs font-semibold text-gray-700 marker:hidden dark:text-gray-200">
          <span class="inline-flex items-center gap-1.5">
            <Icon name="chevronRight" size="xs" class="text-gray-400 transition-transform group-open/ev:rotate-90" />
            {{ t('admin.registrationRisk.groupEvidence') }}
          </span>
          <span class="rounded-full bg-gray-200/70 px-2 py-0.5 text-[11px] font-medium tabular-nums text-gray-600 dark:bg-dark-700 dark:text-dark-300">
            {{ group.evidence.length }}
          </span>
        </summary>
        <ul class="mt-3 space-y-2.5 border-t border-gray-200/80 pt-3 dark:border-dark-700">
          <li
            v-for="(edge, index) in group.evidence"
            :key="'edge-' + edge.source_user_id + '-' + edge.target_user_id + '-' + edge.type + '-' + index"
            class="rounded-lg border border-gray-200/60 bg-white/80 p-2.5 text-xs dark:border-dark-700 dark:bg-dark-800/70"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <p class="font-semibold text-gray-900 dark:text-white">
                {{ t('admin.registrationRisk.accountPair', { first: edge.source_user_id, second: edge.target_user_id }) }}
              </p>
              <span class="rounded-full px-2 py-0.5 text-[10px] font-semibold" :class="categoryBadgeClass(edge.category)">
                {{ categoryLabel(edge.category, t, te) }}
              </span>
            </div>
            <p class="mt-1.5 leading-5 text-gray-600 dark:text-gray-300">
              {{ groupEvidenceText(edge, 'observation', t, te) }}
              <template v-if="edge.shared_days"> ({{ edge.shared_days }} {{ t('admin.registrationRisk.sharedDays') }})</template>
            </p>
            <p class="mt-1 leading-5 text-amber-800 dark:text-amber-300">{{ groupEvidenceText(edge, 'caveat', t, te) }}</p>
            <p v-if="edge.observed_at" class="mt-1 text-[11px] tabular-nums text-gray-500 dark:text-dark-400">
              {{ t('admin.registrationRisk.lastShared') }}: {{ formatRiskDate(edge.observed_at, t) }}
            </p>
          </li>
        </ul>
      </details>

      <!-- Per-Group Action Feedback -->
      <ul v-if="actionResults.length" class="mt-3 space-y-1.5 border-t border-gray-100 pt-2.5 text-xs dark:border-dark-700">
        <li
          v-for="result in actionResults"
          :key="result.user_id"
          class="flex items-center gap-1.5 font-medium"
          :class="result.ok ? 'text-emerald-700 dark:text-emerald-300' : 'text-red-700 dark:text-red-300'"
        >
          <Icon :name="result.ok ? 'checkCircle' : 'xCircle'" size="xs" />
          <span>#{{ result.user_id }} · {{ result.ok ? t('admin.registrationRisk.actionSuccess') : result.error }}</span>
        </li>
      </ul>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type {
  RegistrationRiskGroup,
  RegistrationRiskGroupAction,
  RegistrationRiskGroupActionResponse,
  RegistrationRiskItem,
} from './admin-api'
import {
  categoryBadgeClass,
  categoryLabel,
  formatRiskDate,
  groupEvidenceText,
  hasPolicyAction,
  maxRiskBulkAccounts,
  needsAttention,
  policyRestrictionDetail,
  profileStateLabel,
  reviewStatusClass,
  reviewStatusLabel,
  rowEmphasisClass,
  signalBadgeLabel,
  signalEntries,
} from './risk-helpers'

const props = withDefaults(defineProps<{
  group: RegistrationRiskGroup
  selectedIds?: number[]
  actionResults?: RegistrationRiskGroupActionResponse['results']
}>(), {
  selectedIds: () => [],
  actionResults: () => [],
})

const emit = defineEmits<{
  'toggle-member': [group: RegistrationRiskGroup, userId: number, checked: boolean]
  'toggle-group': [group: RegistrationRiskGroup, selectAll: boolean]
  'open-details': [item: RegistrationRiskItem]
  'open-action': [item: RegistrationRiskItem, action: RegistrationRiskGroupAction]
}>()

const { t, te } = useI18n()
const isCluster = computed(() => props.group.member_count > 1)
const pendingCount = computed(() => props.group.members.filter(needsAttention).length)
const allSelected = computed(
  () => props.group.members.length > 0 && props.group.members.every((member) => props.selectedIds.includes(member.user_id)),
)

function toggleSelectAll() {
  emit('toggle-group', props.group, !allSelected.value)
}
</script>
