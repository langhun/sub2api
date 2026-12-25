<template>
  <AppLayout>
    <div class="gift-stats-page min-w-0 space-y-5 text-gray-900 dark:text-gray-100" data-glass-content>
      <!-- Mobile Page Heading (desktop title sits in AppHeader) -->
      <div class="flex items-start justify-between gap-3 lg:hidden">
        <div class="min-w-0">
          <h1 class="text-xl font-bold tracking-tight text-gray-900 dark:text-white">{{ tr('title') }}</h1>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ tr('description') }}</p>
        </div>
        <RouterLink class="btn btn-secondary btn-sm shrink-0" to="/admin/users">
          <Icon name="users" size="xs" />
          {{ t('admin.users.title') }}
        </RouterLink>
      </div>

      <!-- Unified Filter & Action Toolbar -->
      <section class="card p-3 sm:p-4" aria-label="Gift statistics filters">
        <div class="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
          <div class="flex min-w-0 flex-wrap items-center gap-2.5">
            <!-- Period Segmented Control -->
            <div
              class="inline-flex max-w-full flex-wrap items-center rounded-xl border border-gray-200/80 bg-gray-100/80 p-1 dark:border-dark-700 dark:bg-dark-900/70"
              role="group"
              :aria-label="tr('period')"
            >
              <button
                v-for="opt in periodOptions"
                :key="opt.value"
                type="button"
                :data-test="`gift-period-${opt.value}`"
                :aria-pressed="period === opt.value"
                class="rounded-lg px-3 py-1.5 text-xs font-medium transition-all sm:text-sm"
                :class="period === opt.value
                  ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                  : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
                @click="period = opt.value"
              >
                {{ opt.label }}
              </button>
            </div>

            <!-- Source Filter Select -->
            <div class="w-full min-w-[10.5rem] sm:w-44">
              <Select
                v-model="sourceSelectValue"
                :options="sourceSelectOptions"
                :searchable="false"
                :aria-label="tr('source')"
                data-test="gift-source-select"
              />
            </div>

            <!-- Custom Date Range Inputs -->
            <div v-if="period === 'custom'" class="flex w-full flex-wrap items-center gap-2 sm:w-auto">
              <label class="flex flex-1 items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400 sm:flex-initial">
                <span class="shrink-0 font-medium">{{ tr('from') }}</span>
                <input
                  v-model="customFrom"
                  type="date"
                  data-test="gift-custom-from"
                  class="input min-w-0 py-1.5 text-xs sm:w-36 sm:text-sm"
                  :max="customTo || undefined"
                />
              </label>
              <label class="flex flex-1 items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400 sm:flex-initial">
                <span class="shrink-0 font-medium">{{ tr('to') }}</span>
                <input
                  v-model="customTo"
                  type="date"
                  data-test="gift-custom-to"
                  class="input min-w-0 py-1.5 text-xs sm:w-36 sm:text-sm"
                  :min="customFrom || undefined"
                />
              </label>
            </div>

            <!-- Active Filter Pill / Reset -->
            <button
              v-if="hasActiveFilters"
              type="button"
              data-test="gift-reset-filters"
              class="btn btn-ghost btn-sm text-xs"
              @click="resetFilters"
            >
              <Icon name="x" size="xs" />
              {{ tr('clearFilters') }}
            </button>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2.5 border-t border-gray-100 pt-2.5 dark:border-dark-700/70 xl:justify-end xl:border-t-0 xl:pt-0">
            <span class="inline-flex items-center gap-1.5 rounded-full bg-gray-100 px-2.5 py-1 text-xs font-medium text-gray-600 dark:bg-dark-800 dark:text-dark-300">
              <Icon name="clock" size="xs" class="text-gray-400 dark:text-dark-400" />
              {{ tr('reportUnits') }}
            </span>
            <div class="flex items-center gap-2">
              <button
                type="button"
                data-test="gift-refresh"
                class="btn btn-secondary btn-sm"
                :disabled="loading"
                :title="tr('refresh')"
                @click="revision++"
              >
                <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
                <span class="hidden sm:inline">{{ tr('refresh') }}</span>
              </button>
              <RouterLink class="btn btn-secondary btn-sm hidden lg:inline-flex" to="/admin/users">
                <Icon name="users" size="sm" />
                {{ t('admin.users.title') }}
              </RouterLink>
            </div>
          </div>
        </div>
      </section>

      <!-- Validation / API Error Banner -->
      <div
        v-if="reportError || invalidRange"
        class="card flex flex-col gap-3 border-red-200 bg-red-50/90 p-4 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300 sm:flex-row sm:items-center sm:justify-between"
        role="alert"
      >
        <div class="flex items-center gap-2.5">
          <Icon name="exclamationTriangle" size="md" class="shrink-0 text-red-500 dark:text-red-400" />
          <span>{{ invalidRange ? tr('invalidRange') : reportError }}</span>
        </div>
        <button
          v-if="!invalidRange"
          data-test="gift-retry"
          class="btn btn-secondary btn-sm shrink-0 self-start sm:self-auto"
          type="button"
          @click="revision++"
        >
          <Icon name="refresh" size="xs" />
          {{ tr('retry') }}
        </button>
      </div>

      <!-- Initial Loading Skeleton (keeps layout stable without flash) -->
      <template v-if="loading && !report && !invalidRange">
        <div class="grid grid-cols-2 gap-3.5 lg:grid-cols-4" role="status" :aria-label="t('common.loading')">
          <div v-for="i in 4" :key="i" class="card p-4">
            <div class="flex items-start gap-3">
              <div class="skeleton h-10 w-10 shrink-0 rounded-xl"></div>
              <div class="min-w-0 flex-1 space-y-2">
                <div class="skeleton h-3.5 w-20"></div>
                <div class="skeleton h-7 w-28"></div>
                <div class="skeleton h-3 w-32"></div>
              </div>
            </div>
          </div>
        </div>
        <div class="grid gap-4 xl:grid-cols-[minmax(18rem,0.74fr)_minmax(0,1.26fr)]">
          <div class="card space-y-3 p-5">
            <div class="skeleton h-5 w-28"></div>
            <div v-for="i in 4" :key="i" class="skeleton h-14 w-full rounded-xl"></div>
          </div>
          <div class="card space-y-3 p-5">
            <div class="skeleton h-5 w-36"></div>
            <div v-for="i in 5" :key="i" class="skeleton h-12 w-full rounded-xl"></div>
          </div>
        </div>
      </template>

      <!-- Loaded Report Content -->
      <template v-if="report && !invalidRange">
        <!-- KPI Summary Row -->
        <div
          class="grid grid-cols-2 gap-3.5 transition-opacity duration-200 lg:grid-cols-4"
          :class="loading ? 'opacity-65' : 'opacity-100'"
          data-testid="gift-kpi-grid"
        >
          <article
            v-for="metric in metrics"
            :key="metric.key"
            class="card relative min-w-0 overflow-hidden p-4"
            :class="metric.cardClass"
          >
            <div class="flex items-start gap-3">
              <div
                class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl"
                :class="metric.iconWrapClass"
              >
                <Icon :name="metric.icon" size="md" :stroke-width="1.8" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-2">
                  <h2 class="truncate text-xs font-medium text-gray-500 dark:text-dark-400">
                    {{ tr(metric.key) }}
                  </h2>
                  <span
                    v-if="metric.badge"
                    class="hidden shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium sm:inline-flex"
                    :class="metric.badgeClass"
                  >
                    {{ metric.badge }}
                  </span>
                </div>
                <p
                  class="mt-1.5 break-all text-xl font-bold tracking-tight tabular-nums sm:text-2xl"
                  :class="metric.valueClass"
                >
                  {{ metric.value }}
                </p>
                <p class="mt-1 text-xs leading-4 text-gray-500 dark:text-dark-400">
                  {{ metric.subtext }}
                </p>
              </div>
            </div>
          </article>
        </div>

        <!-- Main Workspace Grid: Source Breakdown + User Reconciliation -->
        <div
          class="grid gap-4 transition-opacity duration-200 xl:grid-cols-[minmax(18.5rem,0.74fr)_minmax(0,1.26fr)]"
          :class="loading ? 'opacity-65' : 'opacity-100'"
        >
          <!-- Left: Distribution by Source -->
          <section class="card flex min-w-0 flex-col p-4 sm:p-5" data-testid="gift-sources-panel">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ tr('bySource') }}</h2>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ tr('bySourceHelp') }}</p>
              </div>
              <button
                v-if="source"
                type="button"
                data-test="gift-clear-source"
                class="shrink-0 rounded-lg px-2 py-1 text-xs font-medium text-primary-600 transition-colors hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20"
                @click="source = ''"
              >
                {{ tr('clearSourceFilter') }}
              </button>
            </div>

            <!-- Stacked Share Strip -->
            <div
              v-if="sourceTotal > 0"
              class="mt-4 flex h-2.5 w-full overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700"
              aria-hidden="true"
            >
              <span
                v-for="item in sources"
                :key="'seg-' + item.key"
                class="h-full transition-all duration-300"
                :class="[item.barClass, source && source !== item.key ? 'opacity-30' : 'opacity-100']"
                :style="{ width: share(item.key) + '%' }"
              ></span>
            </div>

            <!-- Interactive Source Rows -->
            <div class="mt-4 flex flex-1 flex-col gap-2">
              <button
                v-for="item in sources"
                :key="item.key"
                type="button"
                :data-test="`gift-source-row-${item.key}`"
                :aria-pressed="source === item.key"
                class="w-full rounded-xl border px-3 py-3 text-left transition-all"
                :class="source === item.key
                  ? 'border-primary-300 bg-primary-50/90 shadow-sm dark:border-primary-700/80 dark:bg-primary-950/50'
                  : 'border-transparent bg-gray-50/70 hover:border-gray-200 hover:bg-gray-50 dark:bg-dark-900/40 dark:hover:border-dark-600 dark:hover:bg-dark-700/60'"
                @click="toggleSource(item.key)"
              >
                <div class="flex items-center justify-between gap-3">
                  <div class="flex min-w-0 items-center gap-2.5">
                    <span class="h-2.5 w-2.5 shrink-0 rounded-full" :class="item.dotClass"></span>
                    <span class="truncate text-sm font-medium text-gray-900 dark:text-white">
                      {{ tr('sources.' + item.key) }}
                    </span>
                  </div>
                  <strong class="shrink-0 text-sm font-semibold tabular-nums text-gray-900 dark:text-white">
                    {{ money(report.sources[item.key] ?? '0') }}
                  </strong>
                </div>
                <div class="mt-2 flex items-center gap-3">
                  <span
                    aria-hidden="true"
                    class="block h-1.5 flex-1 overflow-hidden rounded-full bg-gray-200/80 dark:bg-dark-700"
                  >
                    <span
                      class="block h-full rounded-full transition-all duration-300"
                      :class="item.barClass"
                      :style="{ width: share(item.key) + '%' }"
                    ></span>
                  </span>
                  <span class="w-14 shrink-0 text-right text-[11px] font-medium tabular-nums text-gray-500 dark:text-dark-400">
                    {{ shareText(item.key) }}%
                  </span>
                </div>
              </button>
            </div>

            <!-- Separate Lucky Check-in Loss Row -->
            <div class="mt-4 flex items-center justify-between gap-3 rounded-xl border border-amber-200/70 bg-amber-50/60 px-3.5 py-2.5 text-xs dark:border-amber-900/40 dark:bg-amber-900/15">
              <div class="flex min-w-0 items-center gap-2 text-amber-800 dark:text-amber-300">
                <Icon name="sparkles" size="xs" class="shrink-0" />
                <span class="truncate font-medium">{{ tr('luckLoss') }}</span>
              </div>
              <strong class="shrink-0 text-sm font-semibold tabular-nums text-amber-900 dark:text-amber-200">
                {{ money(report.luck_loss) }}
              </strong>
            </div>
          </section>

          <!-- Right: User Reconciliation Table & Mobile Cards -->
          <section class="card flex min-w-0 flex-col overflow-hidden" data-testid="gift-users-panel">
            <div class="flex flex-col gap-3 border-b border-gray-100 p-4 dark:border-dark-700/80 sm:flex-row sm:items-center sm:justify-between sm:px-5">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ tr('byUser') }}</h2>
                  <span class="badge badge-gray tabular-nums">
                    {{ tr('userCountBadge', { count: report.user_count.toLocaleString(locale) }) }}
                  </span>
                  <span v-if="source" class="badge badge-primary">
                    {{ tr('activeSourceFilter', { source: tr('sources.' + source) }) }}
                  </span>
                </div>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ tr('userSummaryHint') }}</p>
              </div>
              <div class="relative w-full sm:w-60">
                <Icon
                  name="search"
                  size="sm"
                  class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400"
                />
                <input
                  v-model.trim="search"
                  type="search"
                  maxlength="200"
                  data-test="gift-user-search"
                  class="input w-full py-2 pl-9 pr-3 text-sm"
                  :placeholder="tr('search')"
                  :aria-label="tr('search')"
                />
              </div>
            </div>

            <!-- Empty State -->
            <div v-if="report.users.length === 0" class="flex flex-1 items-center justify-center p-8 text-center">
              <div class="max-w-xs space-y-2">
                <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-dark-400">
                  <Icon name="gift" size="lg" />
                </div>
                <p class="text-sm font-medium text-gray-700 dark:text-gray-200">{{ tr('empty') }}</p>
                <button
                  v-if="hasActiveFilters || search"
                  type="button"
                  class="btn btn-secondary btn-sm mt-2"
                  @click="resetFilters"
                >
                  {{ tr('clearFilters') }}
                </button>
              </div>
            </div>

            <template v-else>
              <!-- Desktop Table View -->
              <div class="hidden overflow-x-auto md:block">
                <table class="w-full text-left text-sm">
                  <caption class="sr-only">{{ tr('byUser') }}</caption>
                  <thead class="whitespace-nowrap border-b border-gray-100 bg-gray-50/80 text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-800/60 dark:text-dark-300">
                    <tr>
                      <th scope="col" class="px-5 py-3 font-semibold">{{ tr('user') }}</th>
                      <th scope="col" class="px-3 py-3 text-right font-semibold">{{ tr('granted') }}</th>
                      <th scope="col" class="px-3 py-3 text-right font-semibold">{{ tr('recovered') }}</th>
                      <th scope="col" class="px-3 py-3 text-right font-semibold">{{ tr('net') }}</th>
                      <th scope="col" class="px-5 py-3 text-right font-semibold">{{ t('common.actions') }}</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-gray-100 dark:divide-dark-700/80">
                    <tr
                      v-for="user in report.users"
                      :key="user.id"
                      class="transition-colors hover:bg-gray-50/80 dark:hover:bg-dark-700/40"
                    >
                      <td class="px-5 py-3">
                        <div class="flex min-w-0 items-center gap-2.5">
                          <span
                            class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl text-xs font-semibold"
                            :class="user.deleted
                              ? 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-400'
                              : 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'"
                          >
                            {{ userInitial(user) }}
                          </span>
                          <div class="min-w-0">
                            <span
                              class="block max-w-[13rem] truncate font-medium text-gray-900 dark:text-white"
                              :title="userLabel(user)"
                            >
                              {{ userLabel(user) }}
                            </span>
                            <span class="block truncate text-xs text-gray-500 dark:text-dark-400">
                              ID {{ user.id }}<template v-if="!user.deleted && user.email && user.username"> · {{ user.email }}</template>
                            </span>
                          </div>
                        </div>
                      </td>
                      <td class="whitespace-nowrap px-3 py-3 text-right tabular-nums text-gray-700 dark:text-gray-200">
                        {{ money(user.granted) }}
                      </td>
                      <td
                        class="whitespace-nowrap px-3 py-3 text-right tabular-nums"
                        :class="isNonZero(user.recovered) ? 'text-amber-700 dark:text-amber-300' : 'text-gray-400 dark:text-dark-400'"
                      >
                        {{ money(user.recovered) }}
                      </td>
                      <td class="whitespace-nowrap px-3 py-3 text-right font-semibold tabular-nums" :class="netAmountClass(user.net)">
                        {{ money(user.net) }}
                      </td>
                      <td class="whitespace-nowrap px-5 py-3 text-right">
                        <button
                          type="button"
                          :data-test="`gift-user-detail-${user.id}`"
                          class="btn btn-ghost btn-sm inline-flex items-center gap-1 px-2.5 py-1 text-xs font-medium text-primary-700 hover:bg-primary-50 dark:text-primary-300 dark:hover:bg-primary-900/20"
                          @click="openDetail(user)"
                        >
                          {{ tr('details') }}
                          <Icon name="chevronRight" size="xs" />
                        </button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <!-- Mobile Card List View -->
              <ul class="divide-y divide-gray-100 dark:divide-dark-700/80 md:hidden">
                <li
                  v-for="user in report.users"
                  :key="'mobile-' + user.id"
                  class="space-y-3 p-4"
                >
                  <div class="flex items-start justify-between gap-3">
                    <div class="flex min-w-0 items-center gap-2.5">
                      <span
                        class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-xs font-semibold"
                        :class="user.deleted
                          ? 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-400'
                          : 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'"
                      >
                        {{ userInitial(user) }}
                      </span>
                      <div class="min-w-0">
                        <p class="truncate text-sm font-semibold text-gray-900 dark:text-white">{{ userLabel(user) }}</p>
                        <p class="truncate text-xs text-gray-500 dark:text-dark-400">
                          ID {{ user.id }}<template v-if="!user.deleted && user.email && user.username"> · {{ user.email }}</template>
                        </p>
                      </div>
                    </div>
                    <button
                      type="button"
                      :data-test="`gift-user-detail-mobile-${user.id}`"
                      class="btn btn-secondary btn-sm shrink-0"
                      @click="openDetail(user)"
                    >
                      {{ tr('details') }} ›
                    </button>
                  </div>
                  <dl class="grid grid-cols-3 gap-2 rounded-xl bg-gray-50/80 p-2.5 dark:bg-dark-900/40">
                    <div class="min-w-0">
                      <dt class="text-[11px] text-gray-500 dark:text-dark-400">{{ tr('granted') }}</dt>
                      <dd class="mt-0.5 truncate text-xs font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(user.granted) }}</dd>
                    </div>
                    <div class="min-w-0">
                      <dt class="text-[11px] text-gray-500 dark:text-dark-400">{{ tr('recovered') }}</dt>
                      <dd class="mt-0.5 truncate text-xs font-semibold tabular-nums" :class="isNonZero(user.recovered) ? 'text-amber-700 dark:text-amber-300' : 'text-gray-500 dark:text-dark-400'">
                        {{ money(user.recovered) }}
                      </dd>
                    </div>
                    <div class="min-w-0">
                      <dt class="text-[11px] text-gray-500 dark:text-dark-400">{{ tr('net') }}</dt>
                      <dd class="mt-0.5 truncate text-xs font-bold tabular-nums" :class="netAmountClass(user.net)">
                        {{ money(user.net) }}
                      </dd>
                    </div>
                  </dl>
                </li>
              </ul>

              <div class="mt-auto">
                <Pagination
                  v-if="report.user_count > 0"
                  v-model:page="page"
                  v-model:page-size="pageSize"
                  :total="report.user_count"
                />
              </div>
            </template>
          </section>
        </div>

        <!-- Coverage & Reporting Rules Footer Strip -->
        <section
          class="card flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between"
          data-testid="gift-coverage-banner"
        >
          <div class="flex min-w-0 items-start gap-3">
            <span class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-primary-50 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
              <Icon name="infoCircle" size="sm" />
            </span>
            <div class="min-w-0 space-y-1 text-xs sm:text-sm">
              <div class="flex flex-wrap items-center gap-2">
                <span class="font-semibold text-gray-900 dark:text-white">{{ tr('coverageSummaryLabel') }}</span>
                <span
                  v-if="coverageGapCount > 0"
                  class="badge badge-warning"
                >
                  {{ tr('coverageGapBadge', { count: coverageGapCount }) }}
                </span>
              </div>
              <p class="text-xs leading-5 text-gray-600 dark:text-dark-300">
                {{ tr('coverageShort', { normal: report.coverage.normal_from ?? '—', luck: report.coverage.luck_from ?? '—', online: report.coverage.online_from ?? '—' }) }}
              </p>
              <p
                v-if="report.coverage.unknown_refunds || report.coverage.disputed_orders"
                class="text-xs leading-5 text-amber-700 dark:text-amber-300"
              >
                {{ tr('coverageGaps', { refunds: report.coverage.unknown_refunds, orders: report.coverage.disputed_orders }) }}
              </p>
            </div>
          </div>
          <button
            type="button"
            data-test="gift-coverage-open"
            class="btn btn-secondary btn-sm shrink-0 self-start sm:self-center"
            @click="coverageOpen = true"
          >
            {{ tr('coverageButton') }}
            <Icon name="chevronRight" size="xs" />
          </button>
        </section>
      </template>
    </div>

    <!-- Reporting Rules Dialog -->
    <BaseDialog :show="coverageOpen" :title="tr('coverageTitle')" :close-on-click-outside="true" @close="coverageOpen = false">
      <div class="space-y-3 text-sm text-gray-700 dark:text-dark-200">
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700 dark:bg-dark-900/50">
          <p class="leading-6">{{ tr('coverageCheckin') }}</p>
        </div>
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700 dark:bg-dark-900/50">
          <p class="leading-6">{{ tr('coverageOnline') }}</p>
        </div>
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700 dark:bg-dark-900/50">
          <p class="leading-6">{{ tr('coverageAdmin', { from: report?.coverage.admin_from ?? tr('noRecordedGifts') }) }}</p>
        </div>
        <div class="rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 dark:border-dark-700 dark:bg-dark-900/50">
          <p class="leading-6">{{ tr('coverageRefunds') }}</p>
        </div>
      </div>
    </BaseDialog>

    <!-- User Gift Detail Drawer -->
    <BaseDialog
      :show="selectedUser !== null"
      :title="tr('detailTitle')"
      placement="right"
      :close-on-click-outside="true"
      @close="selectedUser = null"
    >
      <div v-if="selectedUser" class="space-y-4">
        <!-- User Header Summary -->
        <div class="flex items-center gap-3 rounded-xl border border-gray-100 bg-gray-50/80 p-3.5 dark:border-dark-700 dark:bg-dark-900/50">
          <span
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-sm font-semibold"
            :class="selectedUser.deleted
              ? 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-dark-300'
              : 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'"
          >
            {{ userInitial(selectedUser) }}
          </span>
          <div class="min-w-0 flex-1">
            <strong class="block break-all text-sm font-semibold text-gray-900 dark:text-white">{{ userLabel(selectedUser) }}</strong>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
              ID {{ selectedUser.id }} · {{ source ? tr('sources.' + source) : tr('allSources') }}
            </p>
          </div>
          <span v-if="detail" class="badge badge-gray shrink-0 tabular-nums">
            {{ tr('eventsCountBadge', { count: detail.count }) }}
          </span>
        </div>

        <div v-if="detailLoading" class="space-y-3" role="status" :aria-label="t('common.loading')">
          <div class="grid grid-cols-3 gap-2">
            <div v-for="i in 3" :key="i" class="skeleton h-16 rounded-xl"></div>
          </div>
          <div v-for="i in 3" :key="'row-' + i" class="skeleton h-20 rounded-xl"></div>
        </div>

        <p
          v-if="detailError"
          class="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300"
          role="alert"
        >
          {{ detailError }}
        </p>

        <template v-if="detail">
          <dl class="grid grid-cols-3 gap-2.5">
            <div class="rounded-xl border border-primary-100 bg-primary-50/70 p-3 dark:border-primary-900/40 dark:bg-primary-950/40">
              <dt class="text-[11px] font-medium text-gray-600 dark:text-dark-300">{{ tr('granted') }}</dt>
              <dd class="mt-1 break-all text-sm font-bold tabular-nums text-primary-700 dark:text-primary-300">
                {{ money(detail.totals.granted) }}
              </dd>
            </div>
            <div class="rounded-xl border border-amber-100 bg-amber-50/70 p-3 dark:border-amber-900/40 dark:bg-amber-950/30">
              <dt class="text-[11px] font-medium text-gray-600 dark:text-dark-300">{{ tr('recovered') }}</dt>
              <dd class="mt-1 break-all text-sm font-bold tabular-nums text-amber-700 dark:text-amber-300">
                {{ money(detail.totals.recovered) }}
              </dd>
            </div>
            <div class="rounded-xl border border-emerald-100 bg-emerald-50/70 p-3 dark:border-emerald-900/40 dark:bg-emerald-950/30">
              <dt class="text-[11px] font-medium text-gray-600 dark:text-dark-300">{{ tr('net') }}</dt>
              <dd class="mt-1 break-all text-sm font-bold tabular-nums" :class="netAmountClass(detail.totals.net)">
                {{ money(detail.totals.net) }}
              </dd>
            </div>
          </dl>

          <!-- Timeline Event Cards -->
          <div class="divide-y divide-gray-100 overflow-hidden rounded-xl border border-gray-200/80 dark:divide-dark-700 dark:border-dark-700">
            <div v-for="item in detail.items" :key="item.reference" class="space-y-1.5 p-3.5 text-sm">
              <div class="flex items-start justify-between gap-2">
                <div class="flex min-w-0 flex-wrap items-center gap-1.5">
                  <span class="h-2 w-2 shrink-0 rounded-full" :class="sourceMeta(item.source).dotClass"></span>
                  <strong class="font-medium text-gray-900 dark:text-white">{{ tr('sources.' + item.source) }}</strong>
                  <span class="rounded-full px-2 py-0.5 text-[11px] font-semibold" :class="kindBadgeClass(item.kind)">
                    {{ tr('kinds.' + item.kind) }}
                  </span>
                </div>
                <strong class="shrink-0 font-semibold tabular-nums" :class="eventAmountClass(item.kind)">
                  {{ money(item.amount, true) }}
                </strong>
              </div>
              <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-gray-500 dark:text-dark-400">
                <span>{{ dateTime(item.occurred_at) }}</span>
                <span class="font-mono text-[11px] text-gray-500 dark:text-dark-400">{{ item.reference }}</span>
              </div>
              <p v-if="item.principal !== null || item.notes || item.kind === 'recovery'" class="break-words rounded-lg bg-gray-50/80 px-2.5 py-1.5 text-xs leading-5 text-gray-600 dark:bg-dark-900/50 dark:text-dark-300">
                <span v-if="item.principal !== null" class="mr-2 font-medium">
                  {{ tr('principalShort') }} {{ money(item.principal) }}
                </span>
                <span v-if="item.kind === 'recovery' && item.original_id !== null" class="mr-2 font-mono">
                  {{ tr('originalReference') }} {{ item.source === 'admin' ? 'A-' : 'P-' }}{{ item.original_id }}
                </span>
                <span>{{ item.notes }}</span>
              </p>
              <div
                v-if="!selectedUser.deleted && item.reversible && item.reversible !== '0'"
                class="flex flex-wrap items-center justify-between gap-2 pt-1"
              >
                <span class="text-xs text-gray-500 dark:text-dark-400">
                  {{ tr('reversibleRemaining', { amount: money(item.reversible) }) }}
                </span>
                <button
                  type="button"
                  :data-test="`gift-reverse-${item.reference}`"
                  class="btn btn-secondary btn-sm px-2.5 py-1 text-xs font-medium text-red-600 hover:text-red-700 dark:text-red-400 dark:hover:text-red-300"
                  @click="openReversal(item)"
                >
                  {{ tr('reverseTitle') }}
                </button>
              </div>
            </div>
            <p v-if="detail.items.length === 0" class="p-8 text-center text-sm text-gray-500 dark:text-dark-400">
              {{ tr('emptyDetail') }}
            </p>
          </div>

          <Pagination
            v-if="detail.count > detailPageSize"
            v-model:page="detailPage"
            :page-size="detailPageSize"
            :total="detail.count"
            :show-page-size-selector="false"
          />

          <div
            v-if="detail.totals.luck_loss !== '0'"
            class="flex items-center justify-between rounded-xl border border-amber-200/70 bg-amber-50/60 px-3 py-2 text-xs text-amber-800 dark:border-amber-900/40 dark:bg-amber-900/15 dark:text-amber-300"
          >
            <span>{{ tr('luckLoss') }}</span>
            <strong class="tabular-nums">{{ money(detail.totals.luck_loss) }}</strong>
          </div>
        </template>
      </div>
    </BaseDialog>

    <!-- Reverse Admin Recharge Gift Dialog -->
    <BaseDialog
      :show="reversal !== null"
      :title="tr('reverseTitle')"
      :z-index="60"
      width="narrow"
      :show-close-button="!reversing"
      :close-on-escape="!reversing"
      @close="reversal = null"
    >
      <form v-if="reversal" id="gift-reversal-form" class="space-y-4" @submit.prevent="submitReversal">
        <div class="rounded-xl border border-amber-200/80 bg-amber-50/80 p-3 text-xs leading-5 text-amber-800 dark:border-amber-900/40 dark:bg-amber-900/20 dark:text-amber-200">
          {{ tr('reverseHelp', { amount: money(reversal.reversible ?? '0') }) }}
        </div>
        <div>
          <label class="input-label" for="gift-reverse-amount">{{ tr('reverseAmount') }}</label>
          <input
            id="gift-reverse-amount"
            v-model.trim="reversalAmount"
            required
            inputmode="decimal"
            class="input"
            :disabled="reversing"
          />
        </div>
        <div>
          <label class="input-label" for="gift-reverse-reason">{{ tr('reverseReason') }}</label>
          <input
            id="gift-reverse-reason"
            v-model.trim="reversalNotes"
            required
            maxlength="200"
            class="input"
            :disabled="reversing"
          />
        </div>
      </form>
      <template #footer>
        <button type="button" class="btn btn-secondary" :disabled="reversing" @click="reversal = null">
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="gift-reversal-form"
          data-test="gift-confirm-reverse"
          class="btn btn-danger"
          :disabled="!canReverse || reversing"
        >
          {{ tr('confirmReverse') }}
        </button>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  getGiftStatistics,
  getUserGiftStatistics,
  reverseRechargeGift,
  type GiftEvent,
  type GiftKind,
  type GiftSource,
  type GiftStatistics,
  type GiftUser,
  type UserGiftStatistics,
} from '@/api/admin/giftStatistics'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatGiftAmount as money, giftAmountDecimal, newGiftRequestKey, parseGiftAmount } from '@/utils/giftAmount'

const { t, locale } = useI18n()
const tr = (key: string, params: Record<string, string | number> = {}) => t('admin.giftStatistics.' + key, params)
const app = useAppStore()

type PeriodKey = 'all' | '30' | '7' | 'custom'
const period = ref<PeriodKey>('all')
const source = ref<GiftSource | ''>('')
const customFrom = ref('')
const customTo = ref('')
const invalidRange = computed(() => period.value === 'custom' && !!customFrom.value && !!customTo.value && customFrom.value > customTo.value)
const search = ref('')
const query = ref('')
const page = ref(1)
const pageSize = ref(10)
const revision = ref(0)
const report = ref<GiftStatistics | null>(null)
const reportError = ref('')
const loading = ref(false)
const coverageOpen = ref(false)
const selectedUser = ref<GiftUser | null>(null)
const detail = ref<UserGiftStatistics | null>(null)
const detailError = ref('')
const detailLoading = ref(false)
const detailPage = ref(1)
const detailPageSize = 10
const reversal = ref<GiftEvent | null>(null)
const reversalAmount = ref('')
const reversalNotes = ref('')
const reversing = ref(false)
const reversalAttempts = new Map<string, string>()

interface SourceVisual {
  key: GiftSource
  barClass: string
  dotClass: string
}

const allSources: SourceVisual[] = [
  { key: 'normal', barClass: 'bg-primary-500', dotClass: 'bg-primary-500' },
  { key: 'luck', barClass: 'bg-violet-500', dotClass: 'bg-violet-500' },
  { key: 'blindbox', barClass: 'bg-sky-500', dotClass: 'bg-sky-500' },
  { key: 'online', barClass: 'bg-emerald-500', dotClass: 'bg-emerald-500' },
  { key: 'admin', barClass: 'bg-amber-500', dotClass: 'bg-amber-500' },
]

const periodOptions = computed<{ value: PeriodKey; label: string }[]>(() => [
  { value: 'all', label: tr('allHistory') },
  { value: '30', label: tr('last30') },
  { value: '7', label: tr('last7') },
  { value: 'custom', label: tr('customRange') },
])

const sources = computed(() =>
  allSources.filter((item) => item.key !== 'blindbox' || source.value === 'blindbox' || Number(report.value?.sources.blindbox ?? 0) > 0),
)

const sourceSelectOptions = computed<SelectOption[]>(() => [
  { value: '', label: tr('allSources') },
  ...sources.value.map((item) => ({ value: item.key, label: tr('sources.' + item.key) })),
])

const sourceSelectValue = computed<string>({
  get: () => source.value,
  set: (value) => {
    source.value = (value || '') as GiftSource | ''
  },
})

const hasActiveFilters = computed(() =>
  period.value !== 'all' || source.value !== '' || Boolean(customFrom.value || customTo.value),
)

const sourceTotal = computed(() => {
  if (!report.value) return 0
  return Object.values(report.value.sources).reduce((sum, value) => sum + Math.max(0, Number(value ?? 0)), 0)
})

const coverageGapCount = computed(() => {
  if (!report.value) return 0
  return (report.value.coverage.disputed_orders || 0) + (report.value.coverage.unknown_refunds || 0)
})

const netSharePercent = computed(() => {
  if (!report.value) return null
  const granted = Number(report.value.totals.granted)
  const net = Number(report.value.totals.net)
  if (!Number.isFinite(granted) || granted <= 0 || !Number.isFinite(net)) return null
  return Math.round((net / granted) * 100)
})

const metrics = computed(() => {
  const totals = report.value?.totals
  const recoveredVal = totals ? Number(totals.recovered) : 0
  return [
    {
      key: 'granted' as const,
      value: totals ? money(totals.granted) : '—',
      subtext: tr('grantedHelp'),
      icon: 'gift' as const,
      cardClass: 'border-primary-200/70 dark:border-primary-800/60',
      iconWrapClass: 'bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400',
      valueClass: 'text-primary-700 dark:text-primary-300',
      badge: source.value ? tr('sources.' + source.value) : '',
      badgeClass: 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300',
    },
    {
      key: 'recovered' as const,
      value: totals ? money(totals.recovered) : '—',
      subtext: tr('recoveredHelp'),
      icon: 'refresh' as const,
      cardClass: '',
      iconWrapClass: 'bg-amber-100 text-amber-600 dark:bg-amber-900/30 dark:text-amber-400',
      valueClass: recoveredVal > 0 ? 'text-amber-700 dark:text-amber-300' : 'text-gray-900 dark:text-white',
      badge: '',
      badgeClass: '',
    },
    {
      key: 'net' as const,
      value: totals ? money(totals.net) : '—',
      subtext: netSharePercent.value !== null ? tr('netShareHint', { percent: netSharePercent.value }) : tr('netHelp'),
      icon: 'dollar' as const,
      cardClass: '',
      iconWrapClass: 'bg-emerald-100 text-emerald-600 dark:bg-emerald-900/30 dark:text-emerald-400',
      valueClass: totals ? netAmountClass(totals.net) : 'text-gray-900 dark:text-white',
      badge: '',
      badgeClass: '',
    },
    {
      key: 'users' as const,
      value: totals ? totals.users.toLocaleString(locale.value) : '—',
      subtext: tr('usersHelp'),
      icon: 'users' as const,
      cardClass: '',
      iconWrapClass: 'bg-sky-100 text-sky-600 dark:bg-sky-900/30 dark:text-sky-400',
      valueClass: 'text-gray-900 dark:text-white',
      badge: '',
      badgeClass: '',
    },
  ]
})

function reportDay(daysAgo: number) {
  return new Date(Date.now() + (8 * 60 - daysAgo * 24 * 60) * 60_000).toISOString().slice(0, 10)
}

const periodFilter = computed(() => {
  if (period.value === 'all') return {}
  if (period.value === 'custom') return { from: customFrom.value || undefined, to: customTo.value || undefined }
  return { from: reportDay(Number(period.value) - 1), to: reportDay(0) }
})

watch(search, (value, _, onCleanup) => {
  const timer = setTimeout(() => { query.value = value }, 250)
  onCleanup(() => clearTimeout(timer))
})
watch([periodFilter, source, query, pageSize], () => { page.value = 1; detailPage.value = 1 }, { flush: 'sync' })

watch([periodFilter, source, query, page, pageSize, revision], (_, __, onCleanup) => {
  const params = { ...periodFilter.value, source: source.value || undefined, search: query.value, page: page.value, page_size: pageSize.value }
  if (invalidRange.value) { loading.value = false; return }
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  loading.value = true
  reportError.value = ''
  void getGiftStatistics(params, controller.signal).then((data) => {
    if (!controller.signal.aborted) report.value = data
  }).catch((error) => {
    if (!controller.signal.aborted) {
      report.value = null
      reportError.value = extractApiErrorMessage(error, t('common.error'))
    }
  }).finally(() => {
    if (!controller.signal.aborted) loading.value = false
  })
}, { immediate: true })

watch([selectedUser, periodFilter, source, detailPage, revision], (_, __, onCleanup) => {
  const user = selectedUser.value
  const params = { ...periodFilter.value, source: source.value || undefined, page: detailPage.value, page_size: detailPageSize }
  if (!user) return
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  detailLoading.value = true
  detailError.value = ''
  void getUserGiftStatistics(user.id, params, controller.signal).then((data) => {
    if (!controller.signal.aborted) detail.value = data
  }).catch((error) => {
    if (!controller.signal.aborted) {
      detail.value = null
      detailError.value = extractApiErrorMessage(error, t('common.error'))
    }
  }).finally(() => {
    if (!controller.signal.aborted) detailLoading.value = false
  })
})

function toggleSource(key: GiftSource) {
  source.value = source.value === key ? '' : key
}

function resetFilters() {
  period.value = 'all'
  source.value = ''
  customFrom.value = ''
  customTo.value = ''
  search.value = ''
  query.value = ''
}

function share(key: GiftSource): number {
  if (!report.value || sourceTotal.value <= 0) return 0
  return Math.max(0, Number(report.value.sources[key] ?? 0)) / sourceTotal.value * 100
}

function shareText(key: GiftSource): string {
  const pct = share(key)
  if (pct === 0) return '0'
  if (pct < 0.1) return '<0.1'
  return pct.toFixed(1)
}

function sourceMeta(key: GiftSource): SourceVisual {
  return allSources.find((item) => item.key === key) ?? allSources[0]
}

function isNonZero(value: string): boolean {
  const numeric = Number(value)
  return Number.isFinite(numeric) && numeric !== 0
}

function netAmountClass(value: string): string {
  if (value.startsWith('-')) return 'text-red-600 dark:text-red-400'
  return 'text-emerald-700 dark:text-emerald-400'
}

function kindBadgeClass(kind: GiftKind): string {
  if (kind === 'grant') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  if (kind === 'recovery') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
}

function eventAmountClass(kind: GiftKind): string {
  if (kind === 'grant') return 'text-emerald-700 dark:text-emerald-400'
  if (kind === 'recovery') return 'text-amber-700 dark:text-amber-300'
  return 'text-red-600 dark:text-red-400'
}

const userLabel = (user: GiftUser) => user.deleted ? tr('deletedUser') : user.username || user.email || String(user.id)

const userInitial = (user: GiftUser) => {
  if (user.deleted) return '?'
  const label = user.username || user.email || String(user.id)
  return label.slice(0, 2).toUpperCase()
}

const dateTime = (value: string) =>
  new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Shanghai' }).format(new Date(value))

function openDetail(user: GiftUser) {
  detail.value = null
  detailPage.value = 1
  selectedUser.value = user
}

const reversalValue = computed(() => parseGiftAmount(reversalAmount.value))
const canReverse = computed(() => {
  const remaining = parseGiftAmount(reversal.value?.reversible ?? '0')
  return reversalValue.value !== null && reversalValue.value > 0n && remaining !== null && reversalValue.value <= remaining && !!reversalNotes.value
})

function openReversal(item: GiftEvent) {
  reversal.value = item
  reversalAmount.value = item.reversible ?? ''
  reversalNotes.value = ''
  reversalAttempts.clear()
}

async function submitReversal() {
  const id = reversal.value?.original_id
  if (!id || reversalValue.value === null || !canReverse.value || reversing.value) return
  const amount = giftAmountDecimal(reversalValue.value)
  const notes = reversalNotes.value
  const intent = JSON.stringify([id, amount, notes])
  const key = reversalAttempts.get(intent) ?? newGiftRequestKey()
  reversalAttempts.set(intent, key)
  reversing.value = true
  try {
    await reverseRechargeGift(id, amount, notes, key)
    reversal.value = null
    revision.value++
    app.showSuccess(t('common.success'))
  } catch (error) {
    app.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    reversing.value = false
  }
}
</script>
