<template>
  <AppLayout>
    <div class="risk-admin-page min-w-0 space-y-5 text-gray-900 dark:text-gray-100" data-glass-content>
      <!-- Mobile Page Title (desktop title sits in AppHeader) -->
      <div class="lg:hidden">
        <h1 class="text-xl font-bold tracking-tight text-gray-900 dark:text-white">
          {{ t('admin.registrationRisk.title') }}
        </h1>
        <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
          {{ t('admin.registrationRisk.description') }}
        </p>
      </div>

      <!-- Unified Workspace Header & Mode Switcher -->
      <header class="card p-3.5 sm:p-4">
        <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div class="flex min-w-0 flex-col gap-2 sm:flex-row sm:items-center sm:gap-3.5">
            <div
              class="inline-flex w-fit shrink-0 items-center rounded-xl border border-gray-200/80 bg-gray-100/80 p-1 dark:border-dark-700 dark:bg-dark-900/70"
              role="tablist"
            >
              <button
                type="button"
                role="tab"
                :aria-selected="activeView === 'queue'"
                data-test="risk-view-queue"
                class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition-all sm:text-sm"
                :class="activeView === 'queue'
                  ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                  : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
                @click="setActiveView('queue')"
              >
                <Icon name="shield" size="sm" />
                {{ t('admin.registrationRisk.queueView') }}
                <span
                  v-if="displaySummary.pending_accounts > 0"
                  class="rounded-full px-1.5 py-0.2 text-[11px] font-semibold tabular-nums"
                  :class="activeView === 'queue'
                    ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
                    : 'bg-gray-200/80 text-gray-700 dark:bg-dark-700 dark:text-dark-200'"
                >
                  {{ displaySummary.pending_accounts }}
                </span>
              </button>
              <button
                type="button"
                role="tab"
                :aria-selected="activeView === 'inspector'"
                data-test="risk-view-inspector"
                class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition-all sm:text-sm"
                :class="activeView === 'inspector'
                  ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                  : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
                @click="setActiveView('inspector')"
              >
                <Icon name="search" size="sm" />
                {{ t('admin.registrationRisk.inspectorView') }}
              </button>
            </div>
            <p class="min-w-0 text-xs leading-5 text-gray-500 dark:text-dark-400 sm:text-sm">
              {{ t(activeView === 'queue' ? 'admin.registrationRisk.queueViewDescription' : 'admin.registrationRisk.inspectorSummaryHint') }}
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2 border-t border-gray-100 pt-2.5 dark:border-dark-700/70 lg:border-t-0 lg:pt-0">
            <router-link
              to="/admin/settings"
              data-test="risk-settings-link"
              class="btn btn-secondary btn-sm inline-flex items-center gap-1.5"
            >
              <Icon name="cog" size="sm" />
              {{ t('admin.registrationRisk.settingsLink') }}
            </router-link>
            <button
              v-if="activeView === 'queue'"
              type="button"
              data-test="risk-refresh"
              class="btn btn-primary btn-sm inline-flex items-center gap-1.5"
              :disabled="loading || loadingMore || saving || actionDialog.show"
              @click="load()"
            >
              <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
              {{ t('admin.registrationRisk.refresh') }}
            </button>
          </div>
        </div>
      </header>

      <!-- Error Banner -->
      <div
        v-if="errorMessage && activeView === 'queue'"
        class="card flex flex-col gap-3 border-red-200 bg-red-50/90 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300 sm:flex-row sm:items-center sm:justify-between"
        role="alert"
      >
        <div class="flex items-center gap-2.5">
          <Icon name="exclamationTriangle" size="md" class="shrink-0 text-red-500 dark:text-red-400" />
          <p>{{ errorMessage }}</p>
        </div>
        <button
          type="button"
          data-test="risk-retry"
          class="btn btn-secondary btn-sm inline-flex shrink-0 items-center justify-center gap-1.5 self-start sm:self-auto"
          :disabled="loading || loadingMore || saving"
          @click="retryLoad"
        >
          <Icon name="refresh" size="sm" :class="loading || loadingMore ? 'animate-spin' : ''" />
          {{ t('admin.registrationRisk.retry') }}
        </button>
      </div>

      <!-- Review Queue View -->
      <section v-if="activeView === 'queue'" data-testid="risk-queue" class="space-y-4">
        <!-- KPI Summary Grid -->
        <div class="grid grid-cols-2 gap-3.5 xl:grid-cols-4" data-testid="risk-summary-grid">
          <article
            v-for="card in summaryCards"
            :key="card.key"
            class="card min-w-0 p-4"
          >
            <div class="flex items-start gap-3">
              <div
                class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl"
                :class="card.iconWrapClass"
              >
                <Icon :name="card.icon" size="md" :stroke-width="1.8" />
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-xs font-medium text-gray-500 dark:text-dark-400">
                  {{ card.label }}
                </p>
                <p
                  class="mt-1 text-2xl font-bold tracking-tight tabular-nums"
                  :class="card.valueClass"
                >
                  {{ card.value }}
                </p>
              </div>
            </div>
          </article>
        </div>

        <!-- Snapshot & Association Notice Strip -->
        <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1.5 rounded-xl border border-gray-200/80 bg-white/70 px-3.5 py-2.5 text-xs text-gray-600 dark:border-dark-700 dark:bg-dark-800/70 dark:text-dark-300">
          <span class="inline-flex items-center gap-1.5 font-semibold text-gray-800 dark:text-gray-100">
            <Icon name="clock" size="xs" class="text-primary-500" />
            {{ t('admin.registrationRisk.snapshotAt') }}
          </span>
          <span class="tabular-nums">{{ snapshotAt ? formatRiskDate(snapshotAt, t) : '-' }}</span>
          <span class="hidden text-gray-300 dark:text-dark-600 sm:inline">•</span>
          <span class="min-w-0 flex-1 leading-5">{{ t('admin.registrationRisk.associationNotice') }}</span>
          <HelpTooltip
            data-test="risk-snapshot-help"
            :aria-label="t('admin.registrationRisk.snapshotCaveat')"
            :content="t('admin.registrationRisk.snapshotCaveat')"
            width-class="w-80"
          >
            <template #trigger>
              <span
                aria-hidden="true"
                class="inline-flex h-5 w-5 items-center justify-center rounded-full border border-gray-300 text-[11px] font-semibold text-gray-500 transition-colors hover:border-primary-400 hover:text-primary-600 dark:border-dark-500 dark:text-dark-300"
              >?</span>
            </template>
          </HelpTooltip>
        </div>

        <!-- Partial Snapshot Warning -->
        <div
          v-if="snapshotPartial"
          class="flex items-start gap-2.5 rounded-xl border border-amber-200 bg-amber-50/90 px-4 py-3 text-sm text-amber-900 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-200"
          role="status"
        >
          <Icon name="exclamationTriangle" size="md" class="mt-0.5 shrink-0 text-amber-600 dark:text-amber-400" />
          <p>{{ t('admin.registrationRisk.partialSnapshot') }}</p>
        </div>

        <!-- Filter Toolbar -->
        <div class="card p-3 sm:p-4">
          <div class="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
            <div class="flex min-w-0 flex-1 flex-col gap-2.5 sm:flex-row sm:flex-wrap sm:items-center">
              <div class="relative min-w-0 flex-1 sm:min-w-[14rem] xl:max-w-sm">
                <Icon
                  name="search"
                  size="sm"
                  class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400"
                />
                <input
                  v-model.trim="groupSearch"
                  type="search"
                  data-test="risk-search-input"
                  class="input min-w-0 py-2 pl-9 pr-3 text-sm"
                  :placeholder="t('admin.registrationRisk.groupSearch')"
                  @keyup.enter="applyFiltersImmediately"
                />
              </div>
              <div class="inline-flex w-fit shrink-0 rounded-xl border border-gray-200/80 bg-gray-100/80 p-1 dark:border-dark-700 dark:bg-dark-900/70">
                <button
                  v-for="tab in groupTypeOptions"
                  :key="tab.value"
                  type="button"
                  :data-test="'risk-type-' + tab.value"
                  class="rounded-lg px-2.5 py-1.5 text-xs font-medium transition-all"
                  :class="groupTypeFilter === tab.value
                    ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                    : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
                  @click="setGroupTypeFilter(tab.value)"
                >
                  {{ t(tab.labelKey) }}
                </button>
              </div>
              <select
                v-model="groupCategoryFilter"
                data-test="risk-category-filter"
                class="input w-full shrink-0 py-2 text-sm sm:w-auto"
                @change="applyFiltersImmediately"
              >
                <option value="">{{ t('admin.registrationRisk.allEvidence') }}</option>
                <option value="exact">{{ t('admin.registrationRisk.evidenceCategory.exact') }}</option>
                <option value="corroborated">{{ t('admin.registrationRisk.evidenceCategory.corroborated') }}</option>
                <option value="association">{{ t('admin.registrationRisk.evidenceCategory.association') }}</option>
                <option value="temporal">{{ t('admin.registrationRisk.evidenceCategory.temporal') }}</option>
              </select>
            </div>
            <div class="flex flex-wrap items-center gap-3 border-t border-gray-100 pt-2.5 dark:border-dark-700/80 xl:border-l xl:border-t-0 xl:pl-4 xl:pt-0">
              <label class="inline-flex cursor-pointer select-none items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-200">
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
                class="btn btn-ghost btn-sm px-2.5 py-1 text-xs"
                @click="resetFilters"
              >
                <Icon name="x" size="xs" />
                {{ t('admin.registrationRisk.clearFilters') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Sticky Bulk Action Toolbar (on demand when accounts are selected) -->
        <div
          v-if="activeBulkGroup && activeBulkUserIds.length > 0"
          data-testid="risk-bulk-toolbar"
          class="card sticky top-20 z-20 border border-primary-300/80 bg-primary-50/95 p-3.5 shadow-lg dark:border-primary-700/70 dark:bg-dark-800/95"
        >
          <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
            <div class="flex items-start gap-2.5">
              <span class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-primary-100 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300">
                <Icon name="badge" size="sm" />
              </span>
              <div class="min-w-0">
                <p class="text-sm font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.registrationRisk.bulkToolbarTitle', { count: activeBulkUserIds.length }) }}
                </p>
                <p class="text-xs text-gray-600 dark:text-dark-300">
                  {{ t('admin.registrationRisk.bulkActionsHint') }}
                </p>
              </div>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <label
                v-for="act in bulkActionChoices"
                :key="act.value"
                class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium transition-colors"
                :class="[
                  selectedBulkActions.includes(act.value)
                    ? 'border-primary-400 bg-white text-primary-700 shadow-sm dark:border-primary-600 dark:bg-primary-900/30 dark:text-primary-200'
                    : 'border-gray-200 bg-white/70 text-gray-700 hover:bg-white dark:border-dark-600 dark:bg-dark-900/60 dark:text-gray-200',
                  isBulkActionDisabled(act.value) ? 'cursor-not-allowed opacity-45' : '',
                ]"
              >
                <input
                  type="checkbox"
                  :value="act.value"
                  :checked="selectedBulkActions.includes(act.value)"
                  :disabled="isBulkActionDisabled(act.value)"
                  class="h-3.5 w-3.5 rounded border-gray-300 text-primary-600"
                  @change="toggleBulkAction(act.value, ($event.target as HTMLInputElement).checked)"
                />
                {{ groupActionLabel(act.value, t) }}
              </label>
              <button
                type="button"
                data-test="risk-bulk-review"
                class="btn btn-primary btn-sm"
                :disabled="saving || selectedBulkActions.length === 0 || activeBulkGroup.partial"
                @click="openGroupActionDialog"
              >
                {{ t('admin.registrationRisk.reviewGroupAction') }}
              </button>
              <button
                type="button"
                data-test="risk-bulk-clear"
                class="btn btn-secondary btn-sm"
                @click="clearSelection"
              >
                {{ t('admin.registrationRisk.clearSelection') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Loading Skeleton -->
        <div v-if="loading" class="grid gap-3.5 xl:grid-cols-2" role="status" :aria-label="t('admin.registrationRisk.loading')">
          <div v-for="i in 4" :key="i" class="card space-y-3 p-4">
            <div class="flex items-center justify-between gap-3">
              <div class="skeleton h-5 w-44"></div>
              <div class="skeleton h-4 w-24"></div>
            </div>
            <div class="skeleton h-16 w-full rounded-xl"></div>
            <div class="skeleton h-16 w-full rounded-xl"></div>
          </div>
        </div>

        <!-- Initial Load Error State -->
        <div v-else-if="errorMessage && groups.length === 0" class="card flex flex-col items-center justify-center gap-3 py-12 text-center text-sm text-red-600 dark:text-red-400">
          <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-red-50 text-red-500 dark:bg-red-900/20 dark:text-red-400">
            <Icon name="exclamationCircle" size="lg" />
          </div>
          <p class="font-medium">{{ t('admin.registrationRisk.loadFailed') }}</p>
          <button type="button" data-test="risk-retry-empty" class="btn btn-secondary btn-sm" @click="retryLoad">
            <Icon name="refresh" size="xs" />
            {{ t('admin.registrationRisk.retry') }}
          </button>
        </div>

        <!-- Empty State -->
        <div v-else-if="visibleGroups.length === 0" class="card flex flex-col items-center justify-center gap-2 py-12 text-center">
          <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-emerald-50 text-emerald-600 dark:bg-emerald-900/20 dark:text-emerald-400">
            <Icon name="checkCircle" size="lg" />
          </div>
          <p class="text-sm font-medium text-gray-700 dark:text-gray-200">
            {{ hasActiveFilters ? t('admin.registrationRisk.filterEmptyComplete') : t('admin.registrationRisk.empty') }}
          </p>
          <button
            v-if="hasActiveFilters"
            type="button"
            class="btn btn-secondary btn-sm mt-2"
            @click="resetFilters"
          >
            {{ t('admin.registrationRisk.clearFilters') }}
          </button>
        </div>

        <!-- Layered Cluster & Singleton Sections -->
        <div v-else class="space-y-6">
          <section v-if="clusterGroups.length" data-testid="risk-cluster-section" class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2 px-1">
              <div class="flex items-center gap-2">
                <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-sky-100 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300">
                  <Icon name="users" size="sm" />
                </span>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.registrationRisk.clusterSectionTitle') }}
                </h2>
                <span class="badge badge-primary tabular-nums">{{ clusterGroups.length }}</span>
              </div>
              <p class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.registrationRisk.clusterSectionDescription') }}
              </p>
            </div>
            <div class="grid gap-3.5 xl:grid-cols-2">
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
            <div class="flex flex-wrap items-center justify-between gap-2 px-1">
              <div class="flex items-center gap-2">
                <span class="flex h-7 w-7 items-center justify-center rounded-lg bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300">
                  <Icon name="user" size="sm" />
                </span>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ t('admin.registrationRisk.singletonSectionTitle') }}
                </h2>
                <span class="badge badge-gray tabular-nums">{{ singletonGroups.length }}</span>
              </div>
              <p class="text-xs text-gray-500 dark:text-dark-400">
                {{ t('admin.registrationRisk.singletonSectionDescription') }}
              </p>
            </div>
            <div class="grid gap-3.5 xl:grid-cols-2">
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
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="loadingMore || saving"
            @click="load(true)"
          >
            <Icon v-if="loadingMore" name="refresh" size="sm" class="animate-spin" />
            {{ t('admin.registrationRisk.loadMore') }}
          </button>
        </div>
      </section>

      <!-- Account Inspector View -->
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

const summaryCards = computed(() => [
  {
    key: 'total',
    label: t('admin.registrationRisk.groupCount'),
    value: displaySummary.value.total_groups,
    icon: 'grid' as const,
    iconWrapClass: 'bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400',
    valueClass: 'text-gray-900 dark:text-white',
  },
  {
    key: 'cluster',
    label: t('admin.registrationRisk.relatedGroups'),
    value: displaySummary.value.cluster_groups,
    icon: 'users' as const,
    iconWrapClass: 'bg-sky-100 text-sky-600 dark:bg-sky-900/30 dark:text-sky-400',
    valueClass: 'text-gray-900 dark:text-white',
  },
  {
    key: 'exact',
    label: t('admin.registrationRisk.exactGroups'),
    value: displaySummary.value.exact_groups,
    icon: 'exclamationTriangle' as const,
    iconWrapClass: 'bg-red-100 text-red-600 dark:bg-red-900/30 dark:text-red-400',
    valueClass: displaySummary.value.exact_groups > 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white',
  },
  {
    key: 'pending',
    label: t('admin.registrationRisk.pendingAccountsCount'),
    value: displaySummary.value.pending_accounts,
    icon: 'shield' as const,
    iconWrapClass: 'bg-amber-100 text-amber-600 dark:bg-amber-900/30 dark:text-amber-400',
    valueClass: displaySummary.value.pending_accounts > 0 ? 'text-amber-600 dark:text-amber-400' : 'text-gray-900 dark:text-white',
  },
])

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
