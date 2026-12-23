<template>
  <BaseDialog
    :show="show"
    :title="isDeposit ? t('admin.giftStatistics.adminDeposit') : t('admin.users.withdraw')"
    :close-on-escape="!submitting"
    :show-close-button="!submitting"
    width="narrow"
    @close="$emit('close')"
  >
    <form v-if="user" id="balance-form" class="space-y-4" @submit.prevent="handleBalanceSubmit">
      <div class="flex items-center gap-3 rounded-xl bg-gray-50 p-4 dark:bg-dark-700">
        <div class="flex h-10 w-10 items-center justify-center rounded-full bg-primary-100 text-lg font-medium text-primary-700">{{ user.email.charAt(0).toUpperCase() }}</div>
        <div class="min-w-0">
          <p class="break-all font-medium text-gray-900 dark:text-gray-100">{{ user.email }}</p>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.users.currentBalance') }} {{ formatBalance(user.balance) }}</p>
        </div>
      </div>
      <div>
        <label class="input-label" for="balance-amount">{{ isDeposit ? t('admin.giftStatistics.principal') : t('admin.users.withdrawAmount') }}</label>
        <div class="flex gap-2">
          <div class="relative flex-1">
            <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">$</span>
            <input id="balance-amount" :value="form.amount" type="number" inputmode="decimal" step="any" min="0" required class="input pl-8" :disabled="submitting" @input="form.amount = ($event.target as HTMLInputElement).value" />
          </div>
          <button v-if="!isDeposit" type="button" class="btn btn-secondary whitespace-nowrap" :disabled="submitting" @click="form.amount = String(user.balance)">{{ t('admin.users.withdrawAll') }}</button>
        </div>
      </div>
      <div v-if="isDeposit">
        <label class="input-label" for="balance-gift">{{ t('admin.giftStatistics.bonusOptional') }}</label>
        <div class="relative">
          <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">$</span>
          <input id="balance-gift" v-model.trim="form.bonus" inputmode="decimal" class="input pl-8" :placeholder="t('admin.giftStatistics.bonusPlaceholder')" :disabled="submitting" />
        </div>
        <p v-if="bonus === null" class="mt-1 text-xs text-red-600 dark:text-red-400" role="alert">{{ t('admin.giftStatistics.invalidAmount') }}</p>
      </div>
      <div>
        <label class="input-label" for="balance-notes">{{ t('admin.users.notes') }}</label>
        <textarea id="balance-notes" v-model="form.notes" rows="2" class="input" :maxlength="isDeposit ? 200 : undefined" :disabled="submitting"></textarea>
      </div>
      <dl v-if="isDeposit && arrival !== null" class="space-y-1 rounded-xl border border-primary-100 bg-primary-50 p-4 text-sm dark:border-primary-900 dark:bg-primary-950" aria-live="polite">
        <div class="flex justify-between gap-3"><dt>{{ t('admin.giftStatistics.principalShort') }}</dt><dd class="break-all text-right font-semibold">{{ displayAmount(principal!) }}</dd></div>
        <div class="flex justify-between gap-3"><dt>{{ t('admin.giftStatistics.bonusShort') }}</dt><dd class="break-all text-right font-semibold">{{ displayAmount(bonus!) }}</dd></div>
        <div class="flex items-center justify-between gap-3 border-t border-primary-200 pt-2 font-bold dark:border-primary-800"><dt>{{ t('admin.giftStatistics.arrival') }}</dt><dd class="break-all text-right text-lg text-primary-700 dark:text-primary-300">{{ displayAmount(arrival) }}</dd></div>
        <div class="flex justify-between gap-3"><dt>{{ t('admin.giftStatistics.projectedBalance') }}</dt><dd class="break-all text-right font-semibold">{{ projectedBalance }}</dd></div>
      </dl>
      <div v-else-if="!isDeposit && Number(form.amount) > 0" class="flex justify-between gap-3 rounded-xl bg-primary-50 p-4 text-sm dark:bg-primary-950">
        <span>{{ t('admin.users.newBalance') }}</span><strong>{{ formatBalance(user.balance - Number(form.amount)) }}</strong>
      </div>
      <p v-if="isDeposit" class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.giftStatistics.bonusHint') }}</p>
    </form>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button class="btn btn-secondary" :disabled="submitting" @click="$emit('close')">{{ t('common.cancel') }}</button>
        <button type="submit" form="balance-form" :disabled="submitting || !canSubmit" class="btn" :class="isDeposit ? 'bg-emerald-600 text-white' : 'btn-danger'">
          {{ submitting ? t('common.saving') : isDeposit ? t('admin.giftStatistics.confirmDeposit') : t('common.confirm') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatGiftAmount, giftAmountDecimal, newGiftRequestKey, parseGiftAmount } from '@/utils/giftAmount'
import type { AdminUser } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'

const props = defineProps<{ show: boolean; user: AdminUser | null; operation: 'add' | 'subtract' }>()
const emit = defineEmits(['close', 'success'])
const { t } = useI18n()
const appStore = useAppStore()
const submitting = ref(false)
const form = reactive({ amount: '', bonus: '', notes: '' })
const attempts = new Map<string, string>()

watch([() => props.show, () => props.user?.id, () => props.operation], ([show]) => {
  if (!show) return
  Object.assign(form, { amount: '', bonus: '', notes: '' })
  attempts.clear()
})

const isDeposit = computed(() => props.operation === 'add')
const principal = computed(() => parseGiftAmount(form.amount))
const bonus = computed(() => parseGiftAmount(form.bonus || '0'))
const arrival = computed(() => principal.value !== null && principal.value > 0n && bonus.value !== null ? principal.value + bonus.value : null)
const canSubmit = computed(() => isDeposit.value ? arrival.value !== null && parseGiftAmount(giftAmountDecimal(arrival.value)) !== null : Number(form.amount) > 0)
const displayAmount = (amount: bigint) => formatGiftAmount(giftAmountDecimal(amount))
const numberAsDecimal = (value: number) => value.toLocaleString('en-US', { useGrouping: false, maximumFractionDigits: 18 })
const formatBalance = (value: number) => formatGiftAmount(numberAsDecimal(value))
const projectedBalance = computed(() => {
  if (arrival.value === null || !props.user) return '—'
  const current = parseGiftAmount(numberAsDecimal(props.user.balance))
  return current === null ? '—' : displayAmount(current + arrival.value)
})

async function handleBalanceSubmit() {
  const user = props.user
  if (!user || submitting.value) return
  if (!canSubmit.value) {
    appStore.showError(t(isDeposit.value ? 'admin.giftStatistics.invalidAmount' : 'admin.users.amountRequired'))
    return
  }
  if (!isDeposit.value && Number(form.amount) > user.balance) {
    appStore.showError(t('admin.users.insufficientBalance'))
    return
  }
  submitting.value = true
  try {
    if (isDeposit.value && principal.value !== null && bonus.value !== null) {
      const amount = giftAmountDecimal(principal.value)
      const bonusAmount = giftAmountDecimal(bonus.value)
      const intent = JSON.stringify([amount, bonusAmount, form.notes])
      const requestKey = attempts.get(intent) ?? newGiftRequestKey()
      attempts.set(intent, requestKey)
      await adminAPI.users.updateBalance(user.id, amount, 'add', form.notes, { bonusAmount, requestKey })
    } else {
      await adminAPI.users.updateBalance(user.id, Number(form.amount), props.operation, form.notes)
    }
    appStore.showSuccess(t('common.success'))
    emit('success')
    emit('close')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    submitting.value = false
  }
}
</script>
