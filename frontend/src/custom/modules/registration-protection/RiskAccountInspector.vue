<template>
  <section data-testid="risk-inspector-view" class="space-y-4">
    <div class="card p-4 sm:p-5">
      <div class="flex items-start gap-3">
        <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
          <Icon name="search" size="md" />
        </span>
        <div class="min-w-0 flex-1">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">
            {{ t('admin.registrationRisk.inspectorTitle') }}
          </h2>
          <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-dark-400 sm:text-sm">
            {{ t('admin.registrationRisk.inspectorDescription') }}
          </p>
        </div>
      </div>

      <div class="mt-4 flex flex-col gap-2.5 sm:flex-row">
        <label class="sr-only" for="risk-inspector-query">{{ t('admin.registrationRisk.searchUser') }}</label>
        <div class="relative min-w-0 flex-1">
          <Icon
            name="user"
            size="sm"
            class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-400 dark:text-dark-400"
          />
          <input
            id="risk-inspector-query"
            :value="query"
            type="search"
            class="input min-w-0 pl-10"
            :placeholder="t('admin.registrationRisk.searchPlaceholder')"
            @input="emit('update:query', ($event.target as HTMLInputElement).value)"
            @keyup.enter="emit('search')"
          />
        </div>
        <button
          type="button"
          data-test="risk-inspector-search"
          class="btn btn-primary inline-flex shrink-0 items-center justify-center gap-2"
          :disabled="loading || saving || !query.trim()"
          @click="emit('search')"
        >
          <Icon :name="loading ? 'refresh' : 'search'" size="sm" :class="loading ? 'animate-spin' : ''" />
          {{ t('admin.registrationRisk.searchUser') }}
        </button>
      </div>

      <div
        v-if="errorMessage"
        class="mt-3 flex items-center gap-2 rounded-xl border border-red-200 bg-red-50/90 px-3.5 py-2.5 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300"
        role="alert"
      >
        <Icon name="exclamationCircle" size="sm" class="shrink-0" />
        <span>{{ errorMessage }}</span>
      </div>
    </div>

    <div v-if="loading && !item" class="card space-y-3 p-5" role="status" :aria-label="t('admin.registrationRisk.inspectorLoading')">
      <div class="skeleton h-20 w-full rounded-xl"></div>
      <div class="grid gap-3 md:grid-cols-2">
        <div class="skeleton h-28 rounded-xl"></div>
        <div class="skeleton h-28 rounded-xl"></div>
      </div>
    </div>
    <div v-else-if="item" class="card p-4 sm:p-5">
      <RiskDetailContent
        :item="item"
        :audit-items="auditItems"
        :audit-loading="loading && !auditItems.length"
        @action="(target, act) => emit('action', target, act)"
      />
    </div>
    <div v-else-if="!errorMessage" class="card flex flex-col items-center justify-center gap-2 py-12 text-center">
      <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-dark-400">
        <Icon name="search" size="lg" />
      </div>
      <p class="text-sm text-gray-500 dark:text-dark-400">
        {{ t('admin.registrationRisk.inspectorEmpty') }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import RiskDetailContent from './RiskDetailContent.vue'
import type {
  RegistrationRiskAuditItem,
  RegistrationRiskGroupAction,
  RegistrationRiskItem,
} from './admin-api'

withDefaults(defineProps<{
  query: string
  loading?: boolean
  saving?: boolean
  errorMessage?: string
  item: RegistrationRiskItem | null
  auditItems?: RegistrationRiskAuditItem[]
}>(), {
  loading: false,
  saving: false,
  errorMessage: '',
  auditItems: () => [],
})

const emit = defineEmits<{
  'update:query': [value: string]
  search: []
  action: [item: RegistrationRiskItem, action: RegistrationRiskGroupAction]
}>()

const { t } = useI18n()
</script>
