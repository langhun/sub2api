<template>
  <BaseDialog :show="show" :title="dialogTitle" width="normal" @close="handleClose">
    <div class="space-y-4">
      <div v-if="mode === 'single' && item" class="rounded-xl border border-gray-200/80 bg-gray-50/80 p-3.5 dark:border-dark-700 dark:bg-dark-900/60">
        <p class="text-sm font-semibold text-gray-900 dark:text-white">#{{ item.user_id }} {{ item.email || '-' }}</p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{ reviewStatusLabel(item, t) }}
          <template v-if="!item.event_only"> · {{ t('admin.registrationRisk.score') }} {{ item.score }}</template>
        </p>
        <div class="mt-2.5 space-y-1 text-xs text-gray-600 dark:text-gray-300">
          <p v-if="!item.event_only"><span class="font-medium">{{ t('admin.registrationRisk.expires') }}:</span> {{ formatRiskDate(item.expires_at, t) }}</p>
          <p v-if="!item.event_only"><span class="font-medium">{{ t('admin.registrationRisk.paymentStatus') }}:</span> {{ paymentStatusLabel(item, t) }}</p>
          <p v-if="hasPolicyAction(item)"><span class="font-medium">{{ t('admin.registrationRisk.riskPolicyActionRecord') }}:</span> {{ policyRestrictionDetail(item, t) }}</p>
          <p v-if="item.manual_checkin_blocked"><span class="font-medium">{{ t('admin.registrationRisk.manualCheckinCurrentReason') }}:</span> {{ item.manual_checkin_reason || '-' }}</p>
        </div>
        <p v-if="item.evidence?.length" class="mt-2.5 text-xs leading-5 text-gray-600 dark:text-gray-300">
          {{ t('admin.registrationRisk.decisionEvidence') }}: {{ item.evidence.map((entry) => evidenceDetail(entry.detail, t, te)).join('；') }}
        </p>
      </div>

      <div v-if="mode === 'group' && group" class="space-y-2.5 text-sm text-gray-700 dark:text-gray-300">
        <p class="leading-6">
          {{
            t('admin.registrationRisk.groupConfirmHint', {
              count: targetMembers.length,
              actions: groupActions.map((action) => groupActionLabel(action, t)).join('、'),
            })
          }}
        </p>
        <ul class="max-h-44 divide-y divide-gray-100 overflow-auto rounded-xl border border-gray-200/80 px-3 dark:divide-dark-700 dark:border-dark-700">
          <li v-for="member in targetMembers" :key="member.user_id" class="flex items-center justify-between gap-2 py-2 text-xs">
            <span class="truncate font-medium text-gray-900 dark:text-white">#{{ member.user_id }} {{ member.email || '-' }}</span>
            <span class="shrink-0 text-gray-500 dark:text-dark-400">{{ reviewStatusLabel(member, t) }}</span>
          </li>
        </ul>
      </div>

      <p class="rounded-xl border border-amber-200/80 bg-amber-50/80 px-3.5 py-2.5 text-xs leading-5 text-amber-900 dark:border-amber-900/40 dark:bg-amber-900/20 dark:text-amber-200">
        {{ actionHint }}
      </p>

      <div>
        <label class="input-label" for="registration-risk-reason">{{ t('admin.registrationRisk.reason') }}</label>
        <textarea
          id="registration-risk-reason"
          v-model="reason"
          class="input min-h-24 w-full"
          :placeholder="t('admin.registrationRisk.reasonPlaceholder')"
          maxlength="500"
          required
        />
        <p v-if="reasonTouched && !reason.trim()" class="mt-1 text-xs text-red-600 dark:text-red-400">
          {{ t('admin.registrationRisk.reasonRequired') }}
        </p>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="handleClose">
          {{ t('admin.registrationRisk.cancel') }}
        </button>
        <button
          type="button"
          class="btn"
          :class="isDestructiveAction ? 'btn-danger' : 'btn-primary'"
          data-test="risk-action-confirm"
          :disabled="saving"
          @click="submit"
        >
          {{ saving ? t('common.saving') : t('admin.registrationRisk.confirm') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { RegistrationRiskGroup, RegistrationRiskGroupAction, RegistrationRiskItem } from './admin-api'
import {
  evidenceDetail,
  formatRiskDate,
  groupActionLabel,
  hasPolicyAction,
  paymentStatusLabel,
  policyRestrictionDetail,
  reviewStatusLabel,
} from './risk-helpers'

const props = withDefaults(defineProps<{
  show: boolean
  mode: 'single' | 'group'
  singleAction?: RegistrationRiskGroupAction
  item?: RegistrationRiskItem | null
  group?: RegistrationRiskGroup | null
  userIds?: number[]
  groupActions?: RegistrationRiskGroupAction[]
  saving?: boolean
}>(), {
  singleAction: 'lock',
  item: null,
  group: null,
  userIds: () => [],
  groupActions: () => [],
  saving: false,
})

const emit = defineEmits<{
  close: []
  confirm: [reason: string]
}>()

const { t, te } = useI18n()
const reason = ref('')
const reasonTouched = ref(false)

watch(() => props.show, (open) => {
  if (open) {
    reason.value = ''
    reasonTouched.value = false
  }
})

const targetMembers = computed(() => {
  if (!props.group) return []
  const selected = new Set(props.userIds)
  return props.group.members.filter((member) => selected.has(member.user_id))
})

const isDestructiveAction = computed(() => {
  if (props.mode === 'group') {
    return props.groupActions.includes('lock') || props.groupActions.includes('checkin_block')
  }
  return props.singleAction === 'lock' || props.singleAction === 'checkin_block'
})

const dialogTitle = computed(() => {
  if (props.mode === 'group') return t('admin.registrationRisk.groupConfirmTitle')
  switch (props.singleAction) {
    case 'lock':
      return t('admin.registrationRisk.lockTitle')
    case 'unlock':
      return t('admin.registrationRisk.unlockTitle')
    case 'checkin_block':
      return t('admin.registrationRisk.manualCheckinConfirmTitle')
    default:
      return t('admin.registrationRisk.manualCheckinUnblock')
  }
})

const actionHint = computed(() => {
  if (props.mode === 'group') {
    return props.groupActions
      .map((action) => {
        if (action === 'lock') return t('admin.registrationRisk.lockHint')
        if (action === 'unlock') return t('admin.registrationRisk.unlockHintShort')
        if (action === 'checkin_block') return t('admin.registrationRisk.checkinBlockHint')
        return t('admin.registrationRisk.checkinUnblockHint')
      })
      .join(' ')
  }
  switch (props.singleAction) {
    case 'lock':
      return t('admin.registrationRisk.lockHint')
    case 'unlock':
      return t('admin.registrationRisk.unlockHint')
    case 'checkin_block':
      return t('admin.registrationRisk.manualCheckinConfirmHint', { userID: props.item?.user_id })
    default:
      return t('admin.registrationRisk.checkinUnblockHint')
  }
})

function handleClose() {
  if (!props.saving) emit('close')
}

function submit() {
  reasonTouched.value = true
  const trimmed = reason.value.trim()
  if (!trimmed || props.saving) return
  emit('confirm', trimmed)
}
</script>
