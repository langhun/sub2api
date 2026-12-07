<template>
  <BaseDialog
    :show="show"
    :title="t('admin.registrationRisk.detailsTitle')"
    width="wide"
    :close-on-click-outside="true"
    @close="emit('close')"
  >
    <div v-if="item" data-testid="risk-detail-panel">
      <RiskDetailContent
        :item="item"
        :audit-items="auditItems"
        :audit-loading="auditLoading"
        :audit-error="auditError"
        :show-inspector-shortcut="true"
        @action="(target, act) => emit('action', target, act)"
        @open-inspector="(target) => emit('open-inspector', target)"
      />
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import RiskDetailContent from './RiskDetailContent.vue'
import type {
  RegistrationRiskAuditItem,
  RegistrationRiskGroupAction,
  RegistrationRiskItem,
} from './admin-api'

withDefaults(defineProps<{
  show: boolean
  item: RegistrationRiskItem | null
  auditItems?: RegistrationRiskAuditItem[]
  auditLoading?: boolean
  auditError?: string
}>(), {
  auditItems: () => [],
  auditLoading: false,
  auditError: '',
})

const emit = defineEmits<{
  close: []
  action: [item: RegistrationRiskItem, action: RegistrationRiskGroupAction]
  'open-inspector': [item: RegistrationRiskItem]
}>()

const { t } = useI18n()
</script>
