<template>
  <AppLayout>
    <div class="risk-admin-page min-w-0 space-y-4" data-glass-content>
      <header class="card overflow-hidden border-0 bg-gradient-to-br from-slate-900 via-slate-800 to-slate-700 p-4 text-white shadow-lg dark:from-dark-900 dark:via-dark-800 dark:to-dark-700 sm:p-5">
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div class="min-w-0">
            <div class="mb-3 inline-flex rounded-lg bg-white/10 p-1 ring-1 ring-white/10">
              <button
                type="button"
                data-test="risk-view-queue"
                class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
                :class="activeView === 'queue' ? 'bg-white text-slate-900 shadow-sm dark:bg-dark-100 dark:text-dark-900' : 'text-slate-300 hover:bg-white/10 hover:text-white'"
                @click="setActiveView('queue')"
              >
                {{ t('admin.registrationRisk.queueView') }}
              </button>
              <button
                type="button"
                data-test="risk-view-inspector"
                class="rounded-md px-3 py-1.5 text-sm font-medium transition-colors"
                :class="activeView === 'inspector' ? 'bg-white text-slate-900 shadow-sm dark:bg-dark-100 dark:text-dark-900' : 'text-slate-300 hover:bg-white/10 hover:text-white'"
                @click="setActiveView('inspector')"
              >
                {{ t('admin.registrationRisk.inspectorView') }}
              </button>
            </div>
            <p class="max-w-2xl text-sm leading-6 text-slate-300">
              {{ t(activeView === 'queue' ? 'admin.registrationRisk.queueViewDescription' : 'admin.registrationRisk.manualViewDescription') }}
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <router-link
              to="/admin/settings"
              data-test="risk-settings-link"
              class="inline-flex items-center gap-1.5 rounded-lg border border-white/15 bg-white/10 px-3 py-2 text-sm font-medium text-white transition-colors hover:bg-white/15"
            >
              <Icon name="cog" size="sm" />
              {{ t('admin.registrationRisk.settingsLink') }}
            </router-link>
            <button
              v-if="activeView === 'queue'"
              type="button"
              data-test="risk-refresh"
              class="inline-flex items-center gap-2 rounded-lg bg-white px-3 py-2 text-sm font-semibold text-slate-900 transition-colors hover:bg-slate-100 disabled:cursor-not-allowed disabled:opacity-60 dark:bg-dark-100 dark:text-dark-900"
              :disabled="loading || loadingMore || saving || actionDialog.show"
              @click="load()"
            >
              <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
              {{ t('admin.registrationRisk.refresh') }}
            </button>
          </div>
        </div>
      </header>

      <div
        v-if="errorMessage && activeView === 'queue'"
        class="flex flex-col gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300 sm:flex-row sm:items-center sm:justify-between"
      >
        <p>{{ errorMessage }}</p>
        <button
          type="button"
          data-test="risk-retry"
          class="btn btn-secondary inline-flex shrink-0 items-center justify-center gap-2 self-start border-red-300 bg-white text-red-700 hover:bg-red-100 dark:border-red-800 dark:bg-dark-900 dark:text-red-300 dark:hover:bg-red-900/30"
          :disabled="loading || loadingMore || saving"
          @click="retryLoad"
        >
          <Icon name="refresh" size="sm" :class="loading || loadingMore ? 'animate-spin' : ''" />
          {{ t('admin.registrationRisk.retry') }}
        </button>
      </div>

      <section v-if="activeView === 'queue'" data-testid="risk-queue" class="space-y-4">
        <div class="grid grid-cols-2 gap-3 xl:grid-cols-4" data-testid="risk-summary-grid">
          <div class="card border-l-4 border-l-slate-400 px-4 py-3.5 dark:border-l-dark-500">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.groupCount') }}</p>
            <p class="mt-1 text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">{{ displaySummary.total_groups }}</p>
          </div>
          <div class="card border-l-4 border-l-sky-400 px-4 py-3.5 dark:border-l-sky-500">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.relatedGroups') }}</p>
            <p class="mt-1 text-2xl font-semibold tracking-tight text-gray-900 dark:text-white">{{ displaySummary.cluster_groups }}</p>
          </div>
          <div class="card border-l-4 border-l-red-400 px-4 py-3.5 dark:border-l-red-500">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.exactGroups') }}</p>
            <p class="mt-1 text-2xl font-semibold tracking-tight text-red-600 dark:text-red-400">{{ displaySummary.exact_groups }}</p>
          </div>
          <div class="card border-l-4 border-l-amber-400 px-4 py-3.5 dark:border-l-amber-500">
            <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ t('admin.registrationRisk.pendingAccountsCount') }}</p>
            <p class="mt-1 text-2xl font-semibold tracking-tight text-amber-600 dark:text-amber-400">{{ displaySummary.pending_accounts }}</p>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-gray-200 bg-white/70 px-3 py-2 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-800/70 dark:text-gray-400">
          <span class="font-medium text-gray-700 dark:text-gray-200">{{ t('admin.registrationRisk.snapshotAt') }}</span>
          <span>{{ snapshotAt ? formatRiskDate(snapshotAt, t) : '-' }}</span>
          <span class="hidden text-gray-300 dark:text-dark-600 sm:inline">•</span>
          <span class="max-w-3xl">{{ t('admin.registrationRisk.associationNotice') }}</span>
          <HelpTooltip
            data-test="risk-snapshot-help"
            :aria-label="t('admin.registrationRisk.snapshotCaveat')"
            :content="t('admin.registrationRisk.snapshotCaveat')"
            width-class="w-80"
          >
            <template #trigger>
              <span aria-hidden="true" class="inline-flex h-4 w-4 items-center justify-center rounded-full border border-gray-400 text-[10px] font-semibold">?</span>
            </template>
          </HelpTooltip>
        </div>

        <p
          v-if="snapshotPartial"
          class="rounded-lg border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-900 dark:border-amber-800 dark:bg-amber-900/20 dark:text-amber-200"
        >
          {{ t('admin.registrationRisk.partialSnapshot') }}
        </p>

        <div class="card p-3 sm:p-4">
          <div class="flex flex-col gap-3 xl:flex-row xl:items-center">
            <div class="flex min-w-0 flex-1 flex-col gap-2 sm:flex-row sm:items-center">
              <input
                v-model.trim="groupSearch"
                type="search"
                data-test="risk-search-input"
                class="input min-w-0 flex-1 xl:max-w-sm"
                :placeholder="t('admin.registrationRisk.groupSearch')"
                @keyup.enter="applyFiltersImmediately"
              />
              <div class="inline-flex shrink-0 rounded-lg border border-gray-200 bg-gray-50 p-0.5 dark:border-dark-600 dark:bg-dark-900">
                <button
                  v-for="tab in groupTypeOptions"
                  :key="tab.value"
                  type="button"
                  :data-test="'risk-type-' + tab.value"
                  class="rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors"
                  :class="groupTypeFilter === tab.value ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
                  @click="setGroupTypeFilter(tab.value)"
                >
                  {{ t(tab.labelKey) }}
                </button>
              </div>
              <select v-model="groupCategoryFilter" data-test="risk-category-filter" class="input w-full shrink-0 sm:w-auto" @change="applyFiltersImmediately">
                <option value="">{{ t('admin.registrationRisk.allEvidence') }}</option>
                <option value="exact">{{ t('admin.registrationRisk.evidenceCategory.exact') }}</option>
                <option value="corroborated">{{ t('admin.registrationRisk.evidenceCategory.corroborated') }}</option>
                <option value="association">{{ t('admin.registrationRisk.evidenceCategory.association') }}</option>
                <option value="temporal">{{ t('admin.registrationRisk.evidenceCategory.temporal') }}</option>
              </select>
            </div>
            <div class="flex flex-wrap items-center gap-3 border-t border-gray-100 pt-3 xl:border-l xl:border-t-0 xl:pl-4 xl:pt-0 dark:border-dark-700">
              <label class="inline-flex cursor-pointer select-none items-center gap-2 text-sm text-gray-600 dark:text-gray-300">
                <input
                  v-model="onlyPending"
                  type="checkbox"
                  data-test="risk-filter-pending"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600"
                  @change="applyFiltersImmediately"
                />
                {{ t('admin.registrationRisk.filterPending') }}
              </label>
              <button
                v-if="hasActiveFilters"
                type="button"
                data-test="risk-reset-filters"
                class="btn btn-ghost px-2.5 py-1 text-xs"
                @click="resetFilters"
              >
                {{ t('admin.registrationRisk.clearFilters') }}
              </button>
            </div>
          </div>
        </div>

        <div
          v-if="activeBulkGroup && activeBulkUserIds.length > 0"
          data-testid="risk-bulk-toolbar"
          class="card sticky top-20 z-20 border border-primary-200 bg-primary-50/95 p-3 shadow-md backdrop-blur dark:border-primary-800 dark:bg-dark-800/95"
        >
          <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
            <div>
              <p class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('admin.registrationRisk.bulkToolbarTitle', { count: activeBulkUserIds.length }) }}
              </p>
              <p class="text-xs text-gray-600 dark:text-gray-300">
                {{ t('admin.registrationRisk.bulkActionsHint') }}
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-3">
              <label
                v-for="act in bulkActionChoices"
                :key="act.value"
                class="inline-flex cursor-pointer items-center gap-1.5 text-xs font-medium text-gray-700 dark:text-gray-200"
                :class="isBulkActionDisabled(act.value) ? 'cursor-not-allowed opacity-50' : ''"
              >
                <input
                  type="checkbox"
                  :value="act.value"
                  :checked="selectedBulkActions.includes(act.value)"
                  :disabled="isBulkActionDisabled(act.value)"
                  class="h-4 w-4 rounded border-gray-300 text-primary-600"
                  @change="toggleBulkAction(act.value, ($event.target as HTMLInputElement).checked)"
                />
                {{ groupActionLabel(act.value, t) }}
              </label>
              <button
                type="button"
                data-test="risk-bulk-review"
                class="btn btn-primary px-3 py-1.5 text-xs"
                :disabled="saving || selectedBulkActions.length === 0 || activeBulkGroup.partial"
                @click="openGroupActionDialog"
              >
                {{ t('admin.registrationRisk.reviewGroupAction') }}
              </button>
              <button
                type="button"
                data-test="risk-bulk-clear"
                class="btn btn-secondary px-2.5 py-1.5 text-xs"
                @click="clearSelection"
              >
                {{ t('admin.registrationRisk.clearSelection') }}
              </button>
            </div>
          </div>
        </div>

        <div v-if="loading" class="card py-12 text-center text-sm text-gray-500 dark:text-gray-400">
          {{ t('admin.registrationRisk.loading') }}
        </div>
        <div v-else-if="errorMessage && groups.length === 0" class="card py-12 text-center text-sm text-red-600 dark:text-red-400">
          <p>{{ t('admin.registrationRisk.loadFailed') }}</p>
          <button type="button" data-test="risk-retry-empty" class="btn btn-secondary mt-3" @click="retryLoad">{{ t('admin.registrationRisk.retry') }}</button>
        </div>
        <div v-else-if="visibleGroups.length === 0" class="card py-12 text-center text-sm text-gray-500 dark:text-gray-400">
          {{ hasActiveFilters ? t('admin.registrationRisk.filterEmptyComplete') : t('admin.registrationRisk.empty') }}
        </div>
        <div v-else class="space-y-5">
          <section v-if="clusterGroups.length" data-testid="risk-cluster-section" class="space-y-3">
            <div class="flex flex-wrap items-end justify-between gap-2 px-1">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.registrationRisk.clusterSectionTitle') }}
                <span class="ml-1 text-xs font-normal text-gray-500 dark:text-gray-400">{{ clusterGroups.length }}</span>
              </h2>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.registrationRisk.clusterSectionDescription') }}
              </p>
            </div>
            <div class="grid gap-3 xl:grid-cols-2">
              <RiskGroupCard
                v-for="group in clusterGroups"
                :key="group.group_id"
                :group="group"
                :selected-ids="selectedGroupId === group.group_id ? selectedUserIds : []"
                :action-results="groupResults[group.group_id] || []"
                @toggle-member="handleToggleMember"
                @toggle-group="handleToggleGroup"
                @open-details="openDetails"
                @open-action="openSingleAction"
              />
            </div>
          </section>

          <section v-if="singletonGroups.length" data-testid="risk-singleton-section" class="space-y-3">
            <div class="flex flex-wrap items-end justify-between gap-2 px-1">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.registrationRisk.singletonSectionTitle') }}
                <span class="ml-1 text-xs font-normal text-gray-500 dark:text-gray-400">{{ singletonGroups.length }}</span>
              </h2>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.registrationRisk.singletonSectionDescription') }}
              </p>
            </div>
            <div class="grid gap-3 xl:grid-cols-2">
              <RiskGroupCard
                v-for="group in singletonGroups"
                :key="group.group_id"
                :group="group"
                :selected-ids="selectedGroupId === group.group_id ? selectedUserIds : []"
                :action-results="groupResults[group.group_id] || []"
                @toggle-member="handleToggleMember"
                @toggle-group="handleToggleGroup"
                @open-details="openDetails"
                @open-action="openSingleAction"
              />
            </div>
          </section>
        </div>

        <div v-if="hasMore && !loading" class="flex justify-center pt-1">
          <button type="button" class="btn btn-secondary" :disabled="loadingMore || saving" @click="load(true)">{{ t('admin.registrationRisk.loadMore') }}</button>
        </div>
      </section>

      <RiskAccountInspector
        v-if="activeView === 'inspector'"
        :query="inspectorQuery"
        :loading="inspectorLoading"
        :saving="saving"
        :error-message="inspectorError"
        :item="inspectedItem"
        :audit-items="inspectedAudit"
        @update:query="inspectorQuery = $event"
        @search="runInspectorSearch()"
        @action="openSingleAction"
      />
    </div>

    <RiskDetailModal
      :show="detailsVisible"
      :item="selectedItem"
      :audit-items="detailAudit"
      :audit-loading="detailAuditLoading"
      :audit-error="detailAuditError"
      @close="closeDetails"
      @action="openSingleAction"
      @open-inspector="jumpToInspector"
    />

    <RiskActionDialog
      :show="actionDialog.show"
      :mode="actionDialog.mode"
      :single-action="actionDialog.singleAction"
      :item="actionDialog.item"
      :group="actionDialog.group"
      :user-ids="actionDialog.userIds"
      :group-actions="actionDialog.groupActions"
      :saving="saving"
      @close="closeActionDialog"
      @confirm="handleConfirmAction"
    />
  </AppLayout>
</template>
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import registrationRiskAPI from './admin-api'
import type {
  RegistrationRiskAuditItem,
  RegistrationRiskGroup,
  RegistrationRiskGroupAction,
  RegistrationRiskGroupActionResponse,
  RegistrationRiskGroupSummary,
  RegistrationRiskGroupTypeFilter,
  RegistrationRiskItem,
} from './admin-api'
import { useAppStore } from '@/stores/app'
import AppLayout from '@/components/layout/AppLayout.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import Icon from '@/components/icons/Icon.vue'
import RiskAccountInspector from './RiskAccountInspector.vue'
import RiskActionDialog from './RiskActionDialog.vue'
import RiskDetailModal from './RiskDetailModal.vue'
import RiskGroupCard from './RiskGroupCard.vue'
import { formatRiskDate, groupActionLabel, needsAttention } from './risk-helpers'

type RiskView = 'queue' | 'inspector'

const { t } = useI18n()
const appStore = useAppStore()
const activeView = ref<RiskView>('queue')

const onlyPending = ref(false)
const groupSearch = ref('')
const groupCategoryFilter = ref('')
const groupTypeFilter = ref<RegistrationRiskGroupTypeFilter>('all')

const groups = ref<RegistrationRiskGroup[]>([])
const serverSummary = ref<RegistrationRiskGroupSummary | null>(null)
const groupResults = reactive<Record<string, RegistrationRiskGroupActionResponse['results']>>({})
const snapshotAt = ref('')
const snapshotPartial = ref(false)
const loading = ref(false)
const loadingMore = ref(false)
const hasMore = ref(false)
const nextOffset = ref(0)
const saving = ref(false)
const errorMessage = ref('')
const failedAppend = ref(false)

const selectedGroupId = ref<string | null>(null)
const selectedUserIds = ref<number[]>([])
const selectedBulkActions = ref<RegistrationRiskGroupAction[]>([])

const selectedItem = ref<RegistrationRiskItem | null>(null)
const detailsVisible = ref(false)
const detailAudit = ref<RegistrationRiskAuditItem[]>([])
const detailAuditLoading = ref(false)
const detailAuditError = ref('')

const inspectorQuery = ref('')
const inspectorLoading = ref(false)
const inspectorError = ref('')
const inspectedItem = ref<RegistrationRiskItem | null>(null)
const inspectedAudit = ref<RegistrationRiskAuditItem[]>([])

const actionDialog = reactive<{
  show: boolean
  mode: 'single' | 'group'
  singleAction: RegistrationRiskGroupAction
  item: RegistrationRiskItem | null
  group: RegistrationRiskGroup | null
  userIds: number[]
  groupActions: RegistrationRiskGroupAction[]
}>({
  show: false,
  mode: 'single',
  singleAction: 'lock',
  item: null,
  group: null,
  userIds: [],
  groupActions: [],
})

const groupTypeOptions: { value: RegistrationRiskGroupTypeFilter; labelKey: string }[] = [
  { value: 'all', labelKey: 'admin.registrationRisk.groupTypeAll' },
  { value: 'cluster', labelKey: 'admin.registrationRisk.groupTypeCluster' },
  { value: 'singleton', labelKey: 'admin.registrationRisk.groupTypeSingleton' },
]

const bulkActionChoices: { value: RegistrationRiskGroupAction }[] = [
  { value: 'lock' },
  { value: 'unlock' },
  { value: 'checkin_block' },
  { value: 'checkin_unblock' },
]

const hasActiveFilters = computed(
  () => Boolean(groupSearch.value || groupCategoryFilter.value || groupTypeFilter.value !== 'all' || onlyPending.value),
)

const displaySummary = computed<RegistrationRiskGroupSummary>(() => {
  if (serverSummary.value) return serverSummary.value
  return {
    total_groups: groups.value.length,
    cluster_groups: groups.value.filter((group) => group.member_count > 1).length,
    singleton_groups: groups.value.filter((group) => group.member_count <= 1).length,
    exact_groups: groups.value.filter((group) => group.strongest_category === 'exact').length,
    pending_accounts: groups.value.reduce(
      (count, group) => count + group.members.filter(needsAttention).length,
      0,
    ),
  }
})

const visibleGroups = computed(() => {
  if (serverSummary.value) return groups.value
  return groups.value.filter((group) => {
    if (groupTypeFilter.value === 'cluster' && group.member_count <= 1) return false
    if (groupTypeFilter.value === 'singleton' && group.member_count !== 1) return false
    if (groupCategoryFilter.value && group.strongest_category !== groupCategoryFilter.value) return false
    if (onlyPending.value && !group.members.some(needsAttention)) return false
    const query = groupSearch.value.toLocaleLowerCase()
    if (query && !group.members.some((m) => String(m.user_id).includes(query) || m.email.toLocaleLowerCase().includes(query))) {
      return false
    }
    return true
  })
})

const clusterGroups = computed(() => visibleGroups.value.filter((group) => group.member_count > 1))
const singletonGroups = computed(() => visibleGroups.value.filter((group) => group.member_count <= 1))

const activeBulkGroup = computed(
  () => groups.value.find((group) => group.group_id === selectedGroupId.value) || null,
)
const activeBulkUserIds = computed(() => {
  if (!activeBulkGroup.value) return []
  const memberSet = new Set(activeBulkGroup.value.members.map((m) => m.user_id))
  return selectedUserIds.value.filter((id) => memberSet.has(id))
})

let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
let groupRequest = 0
watch(groupSearch, () => {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchDebounceTimer = setTimeout(() => {
    applyFiltersImmediately()
  }, 260)
}, { flush: 'sync' })

onBeforeUnmount(() => {
  groupRequest++
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
})

function buildGroupQuery(offset: number) {
  return {
    limit: 25,
    offset,
    search: groupSearch.value || undefined,
    category: groupCategoryFilter.value || undefined,
    group_type: groupTypeFilter.value,
    pending_only: onlyPending.value || undefined,
  }
}

async function load(append = false) {
  if (append && (loading.value || loadingMore.value)) return
  const request = ++groupRequest
  loadingMore.value = append
  loading.value = !append
  errorMessage.value = ''
  try {
    const offset = append ? nextOffset.value : 0
    const response = await registrationRiskAPI.listGroups(buildGroupQuery(offset))
    if (request !== groupRequest) return
    const nextGroups = response.groups || []
    groups.value = append
      ? [...new Map([...groups.value, ...nextGroups].map((group) => [group.group_id, group])).values()]
      : nextGroups
    serverSummary.value = response.summary || null
    snapshotAt.value = response.snapshot_at || ''
    snapshotPartial.value = Boolean(response.partial)
    nextOffset.value = offset + nextGroups.length
    hasMore.value = response.has_more ?? false
    failedAppend.value = false
  } catch (error: any) {
    if (request !== groupRequest) return
    failedAppend.value = append
    errorMessage.value = error?.message || t('admin.registrationRisk.loadFailed')
  } finally {
    if (request === groupRequest) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

function applyFiltersImmediately() {
  if (searchDebounceTimer) {
    clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
  clearSelection()
  void load(false)
}

function setGroupTypeFilter(value: RegistrationRiskGroupTypeFilter) {
  if (groupTypeFilter.value === value) return
  groupTypeFilter.value = value
  applyFiltersImmediately()
}

function resetFilters() {
  groupSearch.value = ''
  groupCategoryFilter.value = ''
  groupTypeFilter.value = 'all'
  onlyPending.value = false
  applyFiltersImmediately()
}

function handleToggleMember(group: RegistrationRiskGroup, userID: number, checked: boolean) {
  if (selectedGroupId.value !== group.group_id) {
    selectedGroupId.value = group.group_id
    selectedUserIds.value = checked ? [userID] : []
    selectedBulkActions.value = []
    return
  }
  const current = new Set(selectedUserIds.value)
  if (checked) current.add(userID)
  else current.delete(userID)
  selectedUserIds.value = [...current]
  if (selectedUserIds.value.length === 0) {
    selectedGroupId.value = null
    selectedBulkActions.value = []
  }
}

function handleToggleGroup(group: RegistrationRiskGroup, selectAll: boolean) {
  if (!selectAll) {
    clearSelection()
    return
  }
  selectedGroupId.value = group.group_id
  selectedUserIds.value = group.members.map((member) => member.user_id)
  selectedBulkActions.value = []
}

function clearSelection() {
  selectedGroupId.value = null
  selectedUserIds.value = []
  selectedBulkActions.value = []
}

function isBulkActionDisabled(action: RegistrationRiskGroupAction): boolean {
  if (activeBulkGroup.value?.partial) return true
  if (action === 'lock' && selectedBulkActions.value.includes('unlock')) return true
  if (action === 'unlock' && selectedBulkActions.value.includes('lock')) return true
  if (action === 'checkin_block' && selectedBulkActions.value.includes('checkin_unblock')) return true
  if (action === 'checkin_unblock' && selectedBulkActions.value.includes('checkin_block')) return true
  return false
}

function toggleBulkAction(action: RegistrationRiskGroupAction, checked: boolean) {
  const current = new Set(selectedBulkActions.value)
  if (checked) current.add(action)
  else current.delete(action)
  selectedBulkActions.value = [...current]
}

function openGroupActionDialog() {
  if (!activeBulkGroup.value || activeBulkUserIds.value.length === 0 || selectedBulkActions.value.length === 0) return
  actionDialog.mode = 'group'
  actionDialog.group = activeBulkGroup.value
  actionDialog.item = null
  actionDialog.userIds = [...activeBulkUserIds.value]
  actionDialog.groupActions = [...selectedBulkActions.value]
  actionDialog.show = true
}

function openSingleAction(item: RegistrationRiskItem, action: RegistrationRiskGroupAction) {
  closeDetails()
  actionDialog.mode = 'single'
  actionDialog.singleAction = action
  actionDialog.item = item
  actionDialog.group = null
  actionDialog.userIds = [item.user_id]
  actionDialog.groupActions = []
  actionDialog.show = true
}

function closeActionDialog() {
  if (!saving.value) actionDialog.show = false
}

async function handleConfirmAction(reason: string) {
  if (saving.value) return
  saving.value = true
  try {
    if (actionDialog.mode === 'group' && actionDialog.group) {
      const group = actionDialog.group
      const response = await registrationRiskAPI.groupActions({
        group_id: group.group_id,
        user_ids: [...actionDialog.userIds],
        actions: [...actionDialog.groupActions],
        reason,
        request_id: `${Date.now()}-${Math.random().toString(36).slice(2)}`,
      })
      groupResults[group.group_id] = response.results || []
      actionDialog.show = false
      clearSelection()
      appStore.showSuccess(t('admin.registrationRisk.groupActionSubmitted'))
      await load()
      return
    }

    if (actionDialog.mode === 'single' && actionDialog.item) {
      const userID = actionDialog.item.user_id
      switch (actionDialog.singleAction) {
        case 'lock':
          await registrationRiskAPI.lock(userID, reason)
          appStore.showSuccess(t('admin.registrationRisk.lockSuccess'))
          break
        case 'unlock':
          await registrationRiskAPI.unlock(userID, reason)
          appStore.showSuccess(t('admin.registrationRisk.unlockSuccess'))
          break
        case 'checkin_block':
          await registrationRiskAPI.manualBlockCheckin(userID, reason)
          appStore.showSuccess(t('admin.registrationRisk.manualCheckinBlockSuccess'))
          break
        case 'checkin_unblock':
          await registrationRiskAPI.manualUnblockCheckin(userID, reason)
          appStore.showSuccess(t('admin.registrationRisk.manualCheckinUnblockSuccess'))
          break
      }
      actionDialog.show = false
      actionDialog.item = null
      if (inspectedItem.value?.user_id === userID) {
        await runInspectorSearch(String(userID))
      }
      await load()
    }
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.registrationRisk.operationFailed'))
  } finally {
    saving.value = false
  }
}

async function openDetails(item: RegistrationRiskItem) {
  selectedItem.value = item
  detailsVisible.value = true
  detailAudit.value = []
  detailAuditError.value = ''
  detailAuditLoading.value = true
  try {
    const response = await registrationRiskAPI.listAudit(item.user_id, 50)
    if (selectedItem.value?.user_id === item.user_id) {
      detailAudit.value = response.items || []
    }
  } catch (error: any) {
    if (selectedItem.value?.user_id === item.user_id) {
      detailAuditError.value = error?.message || t('admin.registrationRisk.auditLoadFailed')
    }
  } finally {
    if (selectedItem.value?.user_id === item.user_id) {
      detailAuditLoading.value = false
    }
  }
}

function closeDetails() {
  detailsVisible.value = false
  selectedItem.value = null
}

async function runInspectorSearch(overrideQuery?: string) {
  const query = (overrideQuery ?? inspectorQuery.value).trim()
  if (!query || inspectorLoading.value) return
  inspectorLoading.value = true
  inspectorError.value = ''
  try {
    const response = await registrationRiskAPI.inspectUser(query)
    inspectedItem.value = response.item
    inspectedAudit.value = response.audit || []
  } catch (error: any) {
    inspectedItem.value = null
    inspectedAudit.value = []
    inspectorError.value = (error?.status ?? error?.response?.status) === 404
      ? t('admin.registrationRisk.userNotFound')
      : error?.message || t('admin.registrationRisk.searchFailed')
  } finally {
    inspectorLoading.value = false
  }
}

function jumpToInspector(item: RegistrationRiskItem) {
  closeDetails()
  inspectorQuery.value = item.email || String(item.user_id)
  setActiveView('inspector')
  void runInspectorSearch(String(item.user_id))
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

onMounted(() => {
  void load()
})
</script>
