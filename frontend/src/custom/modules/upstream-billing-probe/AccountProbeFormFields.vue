<template>
  <div v-if="mode === 'create'" class="flex items-center justify-between gap-4 border-t border-gray-200 pt-4 dark:border-dark-600">
    <div>
      <label class="input-label mb-0">{{ t('admin.accounts.upstreamBilling.autoProbe') }}</label>
      <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.upstreamBilling.autoProbeHint') }}</p>
    </div>
    <Toggle v-model="autoProbeEnabled" :aria-label="t('admin.accounts.upstreamBilling.autoProbe')" data-testid="upstream-billing-auto-probe" />
  </div>

  <div v-else-if="mode === 'edit'" class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-600">
    <div class="flex items-center justify-between gap-4">
      <div>
        <label class="input-label mb-0">{{ t('admin.accounts.upstreamBilling.autoProbe') }}</label>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.upstreamBilling.autoProbeHint') }}</p>
      </div>
      <Toggle v-model="autoProbeEnabled" :aria-label="t('admin.accounts.upstreamBilling.autoProbe')" data-testid="upstream-billing-auto-probe" />
    </div>
    <div class="flex items-center justify-between gap-4">
      <div>
        <label class="input-label mb-0">{{ t('admin.accounts.upstreamBilling.syncRate') }}</label>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
          {{ modelValue.syncRateEnabled ? t('admin.accounts.upstreamBilling.syncRateManagedHint') : t('admin.accounts.upstreamBilling.syncRateHint') }}
        </p>
      </div>
      <Toggle v-model="syncRateEnabled" :aria-label="t('admin.accounts.upstreamBilling.syncRate')" data-testid="upstream-billing-rate-sync" />
    </div>
  </div>

  <div v-else-if="mode === 'bulk'" class="border-t border-gray-200 pt-4 dark:border-dark-600">
    <div class="mb-3 flex items-center justify-between gap-4">
      <div class="flex-1 pr-4">
        <label class="input-label mb-0">{{ t('admin.accounts.upstreamBilling.autoProbe') }}</label>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.upstreamBilling.autoProbeHint') }}</p>
      </div>
      <input v-model="bulkEnabled" type="checkbox" class="rounded border-gray-300 text-primary-600 focus:ring-primary-500" data-testid="upstream-billing-auto-probe-bulk-enabled" />
    </div>
    <div :class="!bulkEnabled && 'pointer-events-none opacity-50'">
      <select v-model="bulkMode" :disabled="!bulkEnabled" class="input" data-testid="upstream-billing-auto-probe-select">
        <option value="enabled">{{ t('common.enabled') }}</option>
        <option value="disabled">{{ t('common.disabled') }}</option>
      </select>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import type { UpstreamBillingFormValues, UpstreamBillingFormMode } from './accountExtension'

const props = defineProps<{ mode: UpstreamBillingFormMode; modelValue: UpstreamBillingFormValues }>()
const emit = defineEmits<{ (event: 'update:modelValue', value: UpstreamBillingFormValues): void }>()
const { t } = useI18n()

const update = (patch: Partial<UpstreamBillingFormValues>) => emit('update:modelValue', { ...props.modelValue, ...patch })
const autoProbeEnabled = computed({
  get: () => props.modelValue.autoProbeEnabled,
  set: (value: boolean) => update({ autoProbeEnabled: value, ...(value ? {} : { syncRateEnabled: false, groupSyncEnabled: false }) })
})
const syncRateEnabled = computed({
  get: () => props.modelValue.syncRateEnabled,
  set: (value: boolean) => update({ syncRateEnabled: value, ...(value ? { autoProbeEnabled: true } : {}) })
})
const bulkEnabled = computed({
  get: () => props.modelValue.bulkEnabled,
  set: (value: boolean) => update({ bulkEnabled: value })
})
const bulkMode = computed({
  get: () => props.modelValue.bulkMode,
  set: (value: 'enabled' | 'disabled') => update({ bulkMode: value })
})
</script>
