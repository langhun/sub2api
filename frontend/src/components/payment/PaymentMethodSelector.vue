<template>
  <div>
    <label v-if="showLabel" class="mb-2.5 block text-sm font-semibold text-gray-800 dark:text-gray-200">
      {{ t('payment.paymentMethod') }}
    </label>
    <div
      data-testid="payment-method-grid"
      :class="['payment-method-grid grid gap-2.5 sm:gap-3', compact && 'payment-method-grid-compact']"
    >
      <button
        v-for="method in sortedMethods"
        :key="method.type"
        type="button"
        :title="methodLabel(method)"
        :disabled="!method.available"
        :aria-pressed="selected === method.type && method.available"
        :class="[
          'payment-method relative flex min-h-28 min-w-0 items-start justify-start rounded-xl border px-3.5 py-3 text-left transition-all duration-150 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500',
          compact && 'payment-method-compact',
          !method.available
            ? 'cursor-not-allowed border-gray-200 bg-gray-50 opacity-50 dark:border-dark-700 dark:bg-dark-800/50'
            : selected === method.type
              ? methodSelectedClass(method.type)
              : 'border-gray-200/90 bg-white text-gray-700 hover:-translate-y-0.5 hover:border-gray-300 hover:shadow-sm dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200 dark:hover:border-dark-500',
        ]"
        @click="method.available && emit('select', method.type)"
      >
        <span class="flex w-full min-w-0 items-start gap-2.5 pr-4">
          <img :src="methodIcon(method.type)" :alt="methodLabel(method)" :class="['shrink-0 object-contain', compact ? 'h-6 w-6' : 'h-7 w-7']" />
          <span class="flex min-w-0 flex-1 flex-col items-start gap-1">
            <span data-testid="payment-method-label" class="block w-full whitespace-normal break-words text-sm font-semibold leading-5">
              {{ methodLabel(method) }}
            </span>
            <span v-if="!compact" class="payment-method-details flex min-h-12 w-full flex-col justify-start">
              <span
                v-if="method.fee_rate > 0"
                class="text-xs leading-4 text-gray-500 dark:text-gray-400"
              >
                {{ t('payment.fee') }} {{ method.fee_rate }}%
              </span>
              <span
                v-if="method.minimum_amount != null && method.minimum_amount > 0"
                data-testid="payment-method-limit-hint"
                class="block w-full break-words text-xs leading-4"
                :class="method.unavailable_reason === 'minimum' ? 'text-amber-700 dark:text-amber-300' : 'text-gray-500 dark:text-gray-400'"
              >
                {{ t('payment.minimumToUse', { amount: formatPaymentAmount(method.minimum_amount, method.currency) }) }}
              </span>
              <span
                v-if="method.maximum_amount != null && method.maximum_amount > 0"
                data-testid="payment-method-limit-hint"
                class="block w-full break-words text-xs leading-4"
                :class="method.unavailable_reason === 'maximum' ? 'text-amber-700 dark:text-amber-300' : 'text-gray-500 dark:text-gray-400'"
              >
                {{ t('payment.maximumToUse', { amount: formatPaymentAmount(method.maximum_amount, method.currency) }) }}
              </span>
            </span>
          </span>
        </span>
        <span
          v-if="selected === method.type && method.available"
          class="absolute right-2.5 top-1/2 flex h-4.5 w-4.5 -translate-y-1/2 items-center justify-center rounded-full bg-primary-500 text-white shadow-sm"
          :class="!compact && '!top-2.5 !translate-y-0'"
          aria-hidden="true"
        >
          <Icon name="check" size="xs" />
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { paymentMethodOrder, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from './providerConfig'
import { customPaymentTypeDefinition } from '@/custom/payments'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import stripeIcon from '@/assets/icons/stripe.svg'
import airwallexIcon from '@/assets/icons/airwallex.svg'
import paymentIcon from '@/assets/icons/payment.svg'
import { formatPaymentAmount as formatCurrencyAmount, normalizePaymentCurrency } from './currency'

export interface PaymentMethodOption {
  type: string
  display_name?: string
  fee_rate: number
  available: boolean
  unavailable_reason?: 'minimum' | 'maximum' | 'provider'
  minimum_amount?: number
  maximum_amount?: number
  currency?: string
}

const props = withDefaults(defineProps<{
  methods: PaymentMethodOption[]
  selected: string
  showLabel?: boolean
  compact?: boolean
}>(), {
  showLabel: true,
  compact: false,
})

const emit = defineEmits<{
  select: [type: string]
}>()

const { t } = useI18n()

const METHOD_ICONS: Record<string, string> = {
  alipay: alipayIcon,
  wxpay: wxpayIcon,
  stripe: stripeIcon,
  airwallex: airwallexIcon,
  credit_card: paymentIcon,
}

const sortedMethods = computed(() => {
  return [...props.methods].sort((a, b) => paymentMethodOrder(a.type) - paymentMethodOrder(b.type))
})

function methodIcon(type: string): string {
  if (isBuiltInAlipayMethod(type)) return METHOD_ICONS.alipay
  if (isBuiltInWxpayMethod(type)) return METHOD_ICONS.wxpay
  if (type === 'airwallex') return METHOD_ICONS.airwallex
  const customIcon = customPaymentTypeDefinition(type)?.methodIcon
  if (customIcon) return customIcon
  return METHOD_ICONS[type] || paymentIcon
}

function methodLabel(method: PaymentMethodOption): string {
  return method.display_name || t(`payment.methods.${method.type}`, method.type)
}

function formatPaymentAmount(value: number, currency?: string): string {
  return formatCurrencyAmount(value, normalizePaymentCurrency(currency))
}

function methodSelectedClass(type: string): string {
  if (isBuiltInAlipayMethod(type)) return 'border-brand-alipay bg-blue-50/90 text-gray-900 shadow-sm ring-2 ring-[#00AEEF]/20 dark:bg-blue-950/60 dark:text-gray-100'
  if (isBuiltInWxpayMethod(type)) return 'border-brand-wxpay bg-green-50/90 text-gray-900 shadow-sm ring-2 ring-[#2BB741]/20 dark:bg-green-950/60 dark:text-gray-100'
  if (type === 'stripe') return 'border-brand-stripe bg-indigo-50/90 text-gray-900 shadow-sm ring-2 ring-[#635bff]/20 dark:bg-indigo-950/60 dark:text-gray-100'
  if (type === 'airwallex') return 'border-brand-airwallex bg-orange-50/90 text-gray-900 shadow-sm ring-2 ring-orange-400/20 dark:border-brand-airwallex dark:bg-orange-950/60 dark:text-gray-100'
  const customClass = customPaymentTypeDefinition(type)?.selectedClass
  if (customClass) return customClass
  return 'border-primary-500 bg-primary-50/90 text-gray-900 shadow-sm ring-2 ring-primary-500/20 dark:bg-primary-950/60 dark:text-gray-100'
}
</script>

<style scoped>
.payment-method-grid {
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
}

.payment-method-grid:not(.payment-method-grid-compact) {
  grid-auto-rows: minmax(7rem, 1fr);
}

.payment-method-grid-compact {
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 10.5rem), 1fr));
}

@media (max-width: 1023px) {
  .payment-method-grid-compact {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 360px) {
  .payment-method-grid-compact {
    grid-template-columns: minmax(0, 1fr);
  }
}

.payment-method {
  min-height: 7rem;
}

.payment-method-compact {
  min-height: 3.25rem;
  padding: 0.625rem 0.875rem;
  align-items: center;
}

.payment-method-compact > span:first-child {
  align-items: center;
}
</style>
