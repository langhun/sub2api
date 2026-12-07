<template>
  <section data-testid="risk-inspector-view" class="space-y-4">
    <div class="card p-4 sm:p-5">
      <h2 class="text-base font-semibold text-gray-900 dark:text-white">
        {{ t('admin.registrationRisk.inspectorTitle') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t('admin.registrationRisk.inspectorDescription') }}
      </p>
      <div class="mt-4 flex flex-col gap-2 sm:flex-row">
        <label class="sr-only" for="risk-inspector-query">{{ t('admin.registrationRisk.searchUser') }}</label>
        <input
          id="risk-inspector-query"
          :value="query"
          type="search"
          class="input min-w-0 flex-1"
          :placeholder="t('admin.registrationRisk.searchPlaceholder')"
          @input="emit('update:query', ($event.target as HTMLInputElement).value)"
          @keyup.enter="emit('search')"
        />
        <button
          type="button"
          data-test="risk-inspector-search"
          class="btn btn-primary inline-flex items-center justify-center gap-2"
          :disabled="loading || saving || !query.trim()"
          @click="emit('search')"
        >
          <Icon :name="loading ? 'refresh' : 'search'" size="sm" :class="loading ? 'animate-spin' : ''" />
          {{ t('admin.registrationRisk.searchUser') }}
        </button>
      </div>
      <p v-if="errorMessage" class="mt-3 text-sm text-red-600 dark:text-red-400">{{ errorMessage }}</p>
    </div>

    <div v-if="loading && !item" class="card py-12 text-center text-sm text-gray-500 dark:text-gray-400">
      {{ t('admin.registrationRisk.inspectorLoading') }}
    </div>
    <div v-else-if="item" class="card p-4 sm:p-5">
      <RiskDetailContent
        :item="item"
        :audit-items="auditItems"
        :audit-loading="loading && !auditItems.length"
        @action="(target, act) => emit('action', target, act)"
      />
    </div>
    <div v-else-if="!errorMessage" class="card py-12 text-center text-sm text-gray-500 dark:text-gray-400">
      {{ t('admin.registrationRisk.inspectorEmpty') }}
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
