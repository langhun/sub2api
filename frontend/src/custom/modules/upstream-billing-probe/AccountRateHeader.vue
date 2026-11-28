<template>
  <div class="flex items-center gap-1">
    <span>{{ column.label }}</span>
    <span @click.stop>
      <HelpTooltip :content="t('admin.accounts.upstreamBilling.trustWarning')" width-class="w-80" />
    </span>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import HelpTooltip from '@/components/common/HelpTooltip.vue'

defineProps<{ column: { label: string } }>()
const { t } = useI18n()
</script>
