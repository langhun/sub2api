<template>
  <div class="space-y-4">
    <!-- Quick Amount Buttons -->
    <div>
      <div class="mb-2.5 flex items-center justify-between gap-2">
        <label class="text-sm font-semibold text-gray-800 dark:text-gray-200">
          {{ t('payment.quickAmounts') }}
        </label>
        <span
          v-if="rangeHint"
          class="rounded-full bg-gray-100 px-2.5 py-0.5 text-[11px] font-medium tabular-nums text-gray-500 dark:bg-dark-700/80 dark:text-dark-300"
        >
          {{ rangeHint }}
        </span>
      </div>
      <div class="grid grid-cols-3 gap-2.5 pt-1 sm:gap-3 [@media(max-width:359px)]:grid-cols-2">
        <button
          v-for="amt in filteredAmounts"
          :key="amt"
          type="button"
          :data-testid="`quick-amount-${amt}`"
          :aria-pressed="modelValue === amt"
          :class="[
            'amount-preset group relative flex min-h-[3.35rem] min-w-0 flex-col items-center justify-center rounded-xl border px-2.5 py-2.5 text-center transition-all duration-150 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500',
            modelValue === amt
              ? 'border-primary-500 bg-primary-50/90 text-primary-700 shadow-sm ring-2 ring-primary-500/20 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-200'
              : quoteFor(amt).percent > 0
                ? 'border-red-200/90 bg-white text-gray-800 hover:-translate-y-0.5 hover:border-red-300 hover:shadow-sm dark:border-red-500/35 dark:bg-dark-800 dark:text-gray-100 dark:hover:border-red-400/60'
                : 'border-gray-200/90 bg-white text-gray-800 hover:-translate-y-0.5 hover:border-gray-300 hover:shadow-sm dark:border-dark-600 dark:bg-dark-800 dark:text-gray-100 dark:hover:border-dark-500',
          ]"
          @click="selectAmount(amt)"
        >
          <!-- 促销价签（单行）：仅命中档位的金额显示 -->
          <span
            v-if="quoteFor(amt).percent > 0"
            class="pointer-events-none absolute -right-1.5 -top-2.5 z-10 rotate-6"
            data-testid="quick-amount-bonus-badge"
          >
            <span
              class="relative flex items-center gap-1 whitespace-nowrap rounded-md bg-gradient-to-r from-red-500 to-rose-600 px-1.5 py-0.5 text-[10px] font-bold leading-tight tracking-tight text-white shadow-sm ring-2 ring-white dark:ring-dark-800"
            >
              <span>{{ badgeText(amt) }}</span>
              <span class="h-1 w-1 shrink-0 rounded-full bg-white/90"></span>
            </span>
          </span>
          <span class="block text-base font-bold tracking-tight tabular-nums">{{ currencyMark }}{{ amt }}</span>
          <!-- 配置了优惠阶梯时，所有按钮都显示第二行，保持高度一致 -->
          <span
            v-if="showSecondLine"
            :class="[
              'mt-0.5 block break-words text-[11px] font-medium leading-tight tabular-nums',
              quoteFor(amt).percent > 0 ? 'text-red-600 dark:text-red-300' : 'text-gray-400 dark:text-dark-400',
            ]"
            data-testid="quick-amount-credited"
          >{{ secondLine(amt) }}</span>
        </button>
      </div>
    </div>

    <!-- Custom Amount Input -->
    <div>
      <label class="mb-2 block text-sm font-semibold text-gray-800 dark:text-gray-200">
        {{ t('payment.customAmount') }}
      </label>
      <div class="relative">
        <span class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-base font-semibold text-gray-400 dark:text-dark-400">
          {{ currencyMark }}
        </span>
        <input
          data-testid="amount-input"
          type="text"
          inputmode="decimal"
          :value="customText"
          :placeholder="placeholderText"
          class="input w-full py-3 pl-9 pr-16 text-base font-semibold tabular-nums"
          :aria-label="t('payment.amountLabel')"
          :aria-invalid="!!error"
          @input="handleInput"
        />
        <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 rounded-md bg-gray-100 px-2 py-0.5 text-[11px] font-semibold tracking-wide text-gray-500 dark:bg-dark-700 dark:text-dark-300">
          {{ normalizedCurrency }}
        </span>
      </div>
      <p class="mt-2 text-xs font-medium text-amber-600 empty:hidden dark:text-amber-300" role="status">{{ error }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { currencySymbol, normalizePaymentCurrency, formatPaymentAmount } from './currency'
import type { RechargeBonusTier } from '@/types/payment'
import { formatRechargeBonusNumber, quoteRechargeBonus, type RechargeBonusMode } from '@/utils/rechargeBonus'

const props = withDefaults(defineProps<{
  amounts?: number[]
  modelValue: number | null
  min?: number
  max?: number
  /** 充值优惠阶梯（按 min_amount 升序）；为空时不显示价签与第二行 */
  bonusTiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣 */
  bonusMode?: RechargeBonusMode
  /** 充值倍率（1 支付币种 = multiplier USD），用于计算到账金额 */
  multiplier?: number
  /** 支付币种（折扣模式第二行实付金额的币种与精度） */
  currency?: string
  error?: string
}>(), {
  amounts: () => [10, 20, 50, 100, 200, 500],
  min: 0,
  max: 0,
  bonusTiers: () => [],
  bonusMode: 'bonus',
  multiplier: 1,
  currency: 'USD',
  error: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()

const customText = ref('')
const normalizedCurrency = computed(() => normalizePaymentCurrency(props.currency))
const currencyMark = computed(() => currencySymbol(normalizedCurrency.value))

// 0 = no limit
const filteredAmounts = computed(() =>
  props.amounts.filter((a) => (props.min <= 0 || a >= props.min) && (props.max <= 0 || a <= props.max))
)

const showSecondLine = computed(() => props.bonusTiers.length > 0)

const rangeHint = computed(() => {
  if (props.min > 0 && props.max > 0) return `${currencyMark.value}${props.min} – ${currencyMark.value}${props.max}`
  if (props.min > 0) return `≥ ${currencyMark.value}${props.min}`
  if (props.max > 0) return `≤ ${currencyMark.value}${props.max}`
  return ''
})

function currencyDigits(): number {
  if (!props.currency) return 2
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: props.currency }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function quoteFor(amt: number) {
  return quoteRechargeBonus(props.bonusTiers, amt, {
    multiplier: props.multiplier,
    mode: props.bonusMode,
    currencyDigits: currencyDigits(),
  })
}

// 价签文案：赠金「+20%」，折扣「20% OFF」
function badgeText(amt: number): string {
  const percent = formatRechargeBonusNumber(quoteFor(amt).percent)
  return props.bonusMode === 'discount' ? `${percent}% OFF` : `+${percent}%`
}

function secondLine(amt: number): string {
  const quote = quoteFor(amt)
  if (props.bonusMode === 'discount') {
    return t('payment.rechargeBonus.payShort', { amount: formatPaymentAmount(quote.payBase, props.currency) })
  }
  return t('payment.rechargeBonus.creditedShort', { amount: '$' + quote.credited.toFixed(2) })
}

const placeholderText = computed(() => {
  if (props.min > 0 && props.max > 0) return `${props.min} - ${props.max}`
  if (props.min > 0) return `≥ ${props.min}`
  if (props.max > 0) return `≤ ${props.max}`
  return t('payment.enterAmount')
})

const AMOUNT_PATTERN = /^\d*(\.\d{0,2})?$/

function selectAmount(amt: number) {
  customText.value = String(amt)
  emit('update:modelValue', amt)
}

function handleInput(e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value
  if (!AMOUNT_PATTERN.test(val) || (val !== '' && val !== '.' && !Number.isFinite(Number(val)))) {
    input.value = customText.value
    return
  }
  customText.value = val
  if (val === '') {
    emit('update:modelValue', null)
    return
  }
  const num = parseFloat(val)
  if (!isNaN(num) && num > 0) {
    emit('update:modelValue', num)
  } else {
    emit('update:modelValue', null)
  }
}

watch(() => props.modelValue, (v) => {
  const nextText = v === null ? '' : String(v)
  if (nextText !== customText.value) {
    customText.value = nextText
  }
}, { immediate: true })
</script>
