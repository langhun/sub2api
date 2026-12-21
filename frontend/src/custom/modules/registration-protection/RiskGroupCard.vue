<template>
  <article
    class="card overflow-hidden p-0 transition-shadow hover:shadow-md"
    :data-risk-group="group.group_id"
    :data-group-kind="isCluster ? 'cluster' : 'singleton'"
  >
    <header class="border-b border-gray-100 bg-gray-50/80 px-3 py-3 dark:border-dark-700 dark:bg-dark-800/70 sm:px-4">
      <div class="flex flex-wrap items-start gap-2">
        <button
          v-if="isCluster"
          type="button"
          class="btn btn-secondary shrink-0 px-2.5 py-1 text-xs"
          :disabled="group.partial || group.members.length > maxRiskBulkAccounts"
          :data-test="'risk-select-group-' + group.group_id"
          @click="toggleSelectAll"
        >
          {{ allSelected ? t('admin.registrationRisk.clearSelection') : t('admin.registrationRisk.selectGroupAll') }}
        </button>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="truncate text-sm font-semibold text-gray-900 dark:text-white">
              <template v-if="isCluster">
                {{ t('admin.registrationRisk.groupHeading') }} · {{ group.member_count }} {{ t('admin.registrationRisk.accounts') }}
              </template>
              <template v-else>
                #{{ group.members[0]?.user_id }} {{ group.members[0]?.email || '-' }}
              </template>
            </h3>
            <span class="rounded-full bg-gray-200/80 px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200">
              {{ categoryLabel(group.strongest_category, t, te) }}
            </span>
            <span
              v-if="group.partial"
              class="rounded-full bg-amber-100 px-2 py-0.5 text-[11px] font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-200"
            >
              {{ t('admin.registrationRisk.partialGroup') }}
            </span>
          </div>
          <p v-if="isCluster && group.members.length > maxRiskBulkAccounts" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ t('admin.registrationRisk.bulkAccountLimit', { count: maxRiskBulkAccounts }) }}
          </p>
        </div>
        <time class="shrink-0 text-right text-[11px] text-gray-500 dark:text-gray-400">
          {{ group.latest_evidence_at ? formatRiskDate(group.latest_evidence_at, t) : t('admin.registrationRisk.noRecentClue') }}
        </time>
      </div>
    </header>

    <div class="p-3 sm:p-4">
      <ul class="divide-y divide-gray-100 dark:divide-dark-700">
        <li
          v-for="member in group.members"
          :key="member.user_id"
          :data-risk-row="member.user_id"
          class="flex flex-col gap-2 py-2.5 first:pt-0 last:pb-0"
          :class="rowEmphasisClass(member)"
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
                <p class="min-w-0 truncate text-sm font-medium text-gray-900 dark:text-white">
                  #{{ member.user_id }}
                  <span class="font-normal text-gray-600 dark:text-gray-300">{{ member.email || '-' }}</span>
                </p>
                <span class="rounded-full px-2 py-0.5 text-[11px] font-medium" :class="reviewStatusClass(member)">
                  {{ reviewStatusLabel(member, t) }}
                </span>
                <span
                  v-if="!member.event_only && member.score > 0"
                  class="rounded-full bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-800 dark:bg-amber-900/30 dark:text-amber-200"
                >
                  {{ t('admin.registrationRisk.score') }} {{ member.score }}
                </span>
                <span
                  v-if="member.manual_checkin_blocked"
                  class="rounded-full bg-red-100 px-2 py-0.5 text-[11px] font-medium text-red-700 dark:bg-red-900/30 dark:text-red-300"
                >
                  {{ t('admin.registrationRisk.manualCheckinBlocked') }}
                </span>
              </div>
              <p class="mt-0.5 truncate text-xs text-gray-500 dark:text-gray-400">
                {{ profileStateLabel(member, t) }}
                <template v-if="hasPolicyAction(member)">
                  · {{ t('admin.registrationRisk.riskPolicyActionRecord') }}: {{ policyRestrictionDetail(member, t) }}
                </template>
                <template v-if="member.last_event_at">
                  · {{ formatRiskDate(member.last_event_at, t) }}
                </template>
              </p>
              <div v-if="signalEntries(member).length" class="mt-1.5 flex flex-wrap gap-1">
                <span
                  v-for="signal in signalEntries(member)"
                  :key="signal"
                  class="rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-700 dark:bg-dark-700 dark:text-gray-200"
                >
                  {{ signalBadgeLabel(member, signal, t, te) }}
                </span>
              </div>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-1.5 pl-6">
            <button
              type="button"
              :data-test="'risk-details-' + member.user_id"
              class="btn btn-secondary px-2.5 py-1 text-xs"
              @click="emit('open-details', member)"
            >
              <Icon name="eye" size="xs" class="mr-1" />{{ t('admin.registrationRisk.details') }}
            </button>
            <button
              v-if="member.action !== 'manual_lock'"
              type="button"
              :data-test="'risk-lock-' + member.user_id"
              class="btn btn-secondary px-2.5 py-1 text-xs"
              @click="emit('open-action', member, 'lock')"
            >
              {{ t('admin.registrationRisk.lock') }}
            </button>
            <button
              v-if="member.action !== 'manual_unlock'"
              type="button"
              :data-test="'risk-allow-' + member.user_id"
              class="btn btn-secondary px-2.5 py-1 text-xs"
              @click="emit('open-action', member, 'unlock')"
            >
              {{ t('admin.registrationRisk.unlock') }}
            </button>
            <button
              v-if="!member.manual_checkin_blocked"
              type="button"
              :data-test="'risk-checkin-block-' + member.user_id"
              class="btn btn-secondary px-2.5 py-1 text-xs"
              @click="emit('open-action', member, 'checkin_block')"
            >
              {{ t('admin.registrationRisk.manualCheckinBlock') }}
            </button>
            <button
              v-else
              type="button"
              :data-test="'risk-checkin-unblock-' + member.user_id"
              class="btn btn-secondary px-2.5 py-1 text-xs"
              @click="emit('open-action', member, 'checkin_unblock')"
            >
              {{ t('admin.registrationRisk.checkinUnblockAction') }}
            </button>
          </div>
        </li>
      </ul>

      <details v-if="isCluster && group.evidence?.length" class="mt-3 rounded-lg border border-gray-200 bg-gray-50/70 px-3 py-2.5 dark:border-dark-700 dark:bg-dark-900/40">
        <summary class="cursor-pointer list-none text-xs font-semibold text-gray-700 marker:hidden dark:text-gray-200">
          <span class="inline-flex items-center gap-1.5">
            <span class="text-gray-400">›</span>
            {{ t('admin.registrationRisk.groupEvidence') }}
            <span class="font-normal text-gray-500 dark:text-gray-400">({{ group.evidence.length }})</span>
          </span>
        </summary>
        <ul class="mt-2.5 space-y-2.5 border-t border-gray-200 pt-2.5 dark:border-dark-700">
          <li
            v-for="(edge, index) in group.evidence"
            :key="'edge-' + edge.source_user_id + '-' + edge.target_user_id + '-' + edge.type + '-' + index"
            class="border-l-2 border-gray-300 pl-3 text-xs dark:border-dark-600"
          >
            <p class="font-medium text-gray-800 dark:text-gray-200">
              {{ t('admin.registrationRisk.accountPair', { first: edge.source_user_id, second: edge.target_user_id }) }}
              · {{ categoryLabel(edge.category, t, te) }}
            </p>
            <p class="mt-1 text-gray-600 dark:text-gray-300">
              {{ groupEvidenceText(edge, 'observation', t, te) }}
              <template v-if="edge.shared_days"> ({{ edge.shared_days }} {{ t('admin.registrationRisk.sharedDays') }})</template>
            </p>
            <p class="mt-1 text-amber-800 dark:text-amber-300">{{ groupEvidenceText(edge, 'caveat', t, te) }}</p>
            <p v-if="edge.observed_at" class="mt-1 text-gray-500 dark:text-gray-400">
              {{ t('admin.registrationRisk.lastShared') }}: {{ formatRiskDate(edge.observed_at, t) }}
            </p>
          </li>
        </ul>
      </details>

      <ul v-if="actionResults.length" class="mt-3 space-y-1 border-t border-gray-100 pt-2 text-xs dark:border-dark-700">
        <li
          v-for="result in actionResults"
          :key="result.user_id"
          :class="result.ok ? 'text-emerald-700 dark:text-emerald-300' : 'text-red-700 dark:text-red-300'"
        >
          #{{ result.user_id }} · {{ result.ok ? t('admin.registrationRisk.actionSuccess') : result.error }}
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
  categoryLabel,
  formatRiskDate,
  groupEvidenceText,
  hasPolicyAction,
  maxRiskBulkAccounts,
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
const allSelected = computed(
  () => props.group.members.length > 0 && props.group.members.every((member) => props.selectedIds.includes(member.user_id)),
)

function toggleSelectAll() {
  emit('toggle-group', props.group, !allSelected.value)
}
</script>
