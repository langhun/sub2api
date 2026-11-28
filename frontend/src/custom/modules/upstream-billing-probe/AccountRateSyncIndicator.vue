<template>
  <span
    v-if="account.extra?.upstream_billing_rate_sync_enabled === true"
    class="inline-flex cursor-help text-emerald-600 dark:text-emerald-400"
    :aria-label="t('admin.accounts.upstreamBilling.syncedRateTooltip')"
    :title="t('admin.accounts.upstreamBilling.syncedRateTooltip')"
    data-testid="account-rate-sync-indicator"
  >
    <Icon name="sync" size="xs" />
  </span>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { Account } from '@/types'

defineProps<{ account: Account }>()
const { t } = useI18n()
</script>
