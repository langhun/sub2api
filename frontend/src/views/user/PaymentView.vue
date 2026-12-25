<template>
  <AppLayout>
    <div class="mx-auto w-full min-w-0 max-w-6xl space-y-5 text-gray-900 dark:text-gray-100" data-glass-content>
      <!-- Loading Skeleton -->
      <div v-if="loading" class="space-y-4" role="status" :aria-label="t('common.loading')">
        <div class="card p-6">
          <div class="flex flex-wrap items-center justify-between gap-4 border-b border-gray-100 pb-5 dark:border-dark-700">
            <div class="space-y-2">
              <div class="skeleton h-6 w-36"></div>
              <div class="skeleton h-4 w-72"></div>
            </div>
            <div class="flex gap-3">
              <div class="skeleton h-12 w-32 rounded-xl"></div>
              <div class="skeleton h-12 w-32 rounded-xl"></div>
            </div>
          </div>
          <div class="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
            <div class="space-y-4">
              <div class="grid grid-cols-3 gap-3">
                <div v-for="i in 6" :key="i" class="skeleton h-14 rounded-xl"></div>
              </div>
              <div class="skeleton h-12 w-full rounded-xl"></div>
              <div class="grid grid-cols-2 gap-3">
                <div class="skeleton h-14 rounded-xl"></div>
                <div class="skeleton h-14 rounded-xl"></div>
              </div>
            </div>
            <div class="skeleton h-72 rounded-2xl"></div>
          </div>
        </div>
      </div>

      <template v-else>
        <!-- Tab Switcher (hide during payment and subscription confirm) -->
        <div
          v-if="tabs.length > 1 && paymentPhase === 'select' && !selectedPlan"
          data-testid="payment-tabs"
          class="inline-flex w-fit items-center rounded-xl border border-gray-200/80 bg-gray-100/80 p-1 dark:border-dark-700 dark:bg-dark-900/70"
        >
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            class="min-h-9 rounded-lg px-4 py-1.5 text-sm font-medium transition-all"
            :class="activeTab === tab.key
              ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
              : 'text-gray-600 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
            @click="activeTab = tab.key"
          >{{ tab.label }}</button>
        </div>

        <!-- Payment in progress (shared by recharge and subscription) -->
        <template v-if="paymentPhase === 'paying'">
          <PaymentStatusPanel
            :order-id="paymentState.orderId"
            :amount="paymentState.amount"
            :pay-amount="paymentState.payAmount"
            :qr-code="paymentState.qrCode"
            :expires-at="paymentState.expiresAt"
            :payment-type="paymentState.paymentType"
            :pay-url="paymentState.payUrl"
            :order-type="paymentState.orderType"
            :currency="paymentState.currency || selectedCurrency"
            :out-trade-no="paymentState.outTradeNo"
            :mobile-alipay-deep-link="paymentState.alipayMobilePrecreateDeepLink"
            @done="onPaymentDone"
            @success="onPaymentSuccess"
            @settled="onPaymentSettled"
          />
        </template>

        <!-- Tab content (select phase) -->
        <template v-else>
          <!-- Neither top-up nor subscriptions available -->
          <div v-if="tabs.length === 0" class="card flex flex-col items-center justify-center gap-2 py-16 text-center">
            <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-dark-400">
              <Icon name="creditCard" size="lg" />
            </div>
            <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('payment.billingUnavailable') }}</p>
          </div>

          <!-- Top-up Tab -->
          <template v-else-if="activeTab === 'recharge'">
            <div v-if="enabledMethods.length === 0" class="card flex flex-col items-center justify-center gap-2 py-16 text-center">
              <div class="flex h-12 w-12 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-dark-400">
                <Icon name="creditCard" size="lg" />
              </div>
              <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('payment.notAvailable') }}</p>
            </div>

            <template v-else>
              <section class="recharge-panel overflow-hidden rounded-2xl border border-gray-200/80 bg-white shadow-card dark:border-dark-700/80 dark:bg-dark-800/80">
                <!-- Elevated Account & Balance Header -->
                <header class="recharge-divider flex flex-col gap-4 border-b border-gray-100 px-4 py-4 dark:border-dark-700/80 sm:px-6 lg:flex-row lg:items-center lg:justify-between lg:py-5">
                  <div class="flex min-w-0 items-start gap-3">
                    <span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
                      <Icon name="creditCard" size="md" :stroke-width="1.8" />
                    </span>
                    <div class="min-w-0">
                      <h2 class="text-xl font-bold tracking-tight text-gray-950 dark:text-white">{{ t('payment.rechargeTitle') }}</h2>
                      <p class="mt-0.5 max-w-2xl text-xs leading-5 text-gray-500 dark:text-dark-400 sm:text-sm">{{ t('payment.rechargeSubtitle') }}</p>
                    </div>
                  </div>

                  <div class="flex flex-wrap items-center gap-2.5 sm:gap-3">
                    <div class="flex min-w-0 flex-1 items-center gap-2.5 rounded-xl border border-gray-200/70 bg-gray-50/80 px-3 py-2 dark:border-dark-700 dark:bg-dark-900/50 sm:flex-initial">
                      <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary-100 text-xs font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
                        {{ rechargeAccountInitial }}
                      </span>
                      <div class="min-w-0">
                        <p class="text-[11px] font-medium text-gray-500 dark:text-dark-400">{{ t('payment.rechargeAccount') }}</p>
                        <p class="truncate text-sm font-semibold text-gray-900 dark:text-white">{{ user?.username || '' }}</p>
                      </div>
                    </div>

                    <div class="flex min-w-0 flex-1 items-center gap-2.5 rounded-xl border border-emerald-200/70 bg-emerald-50/70 px-3.5 py-2 dark:border-emerald-900/40 dark:bg-emerald-950/30 sm:flex-initial">
                      <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-emerald-100 text-emerald-600 dark:bg-emerald-900/40 dark:text-emerald-300">
                        <Icon name="dollar" size="sm" />
                      </span>
                      <div class="min-w-0">
                        <p class="text-[11px] font-medium text-gray-500 dark:text-dark-400">{{ t('payment.currentBalance') }}</p>
                        <p class="text-base font-bold leading-tight tabular-nums text-emerald-700 dark:text-emerald-300">
                          ${{ user?.balance?.toFixed(2) || '0.00' }}
                        </p>
                      </div>
                    </div>

                    <button
                      type="button"
                      class="btn btn-secondary btn-sm hidden shrink-0 sm:inline-flex"
                      @click="router.push('/orders')"
                    >
                      <Icon name="document" size="xs" />
                      {{ t('payment.viewOrders') }}
                    </button>
                  </div>
                </header>

                <!-- 2-Column Checkout Workspace -->
                <div class="p-4 sm:p-6">
                  <div class="recharge-workspace">
                    <!-- Left: Promotion + Amount + Payment Method -->
                    <div class="recharge-fields space-y-6">
                      <!-- Promotion Notice Callout -->
                      <div
                        v-if="renderedBonusNotice"
                        class="flex items-start gap-3 rounded-xl border border-amber-200/90 bg-amber-50/90 px-4 py-3 text-sm leading-relaxed text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-100"
                        data-testid="recharge-bonus-notice"
                      >
                        <span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-amber-100 text-amber-600 dark:bg-amber-500/20 dark:text-amber-300">
                          <Icon name="sparkles" size="sm" />
                        </span>
                        <div class="min-w-0 flex-1 [&>p:first-child]:mt-0 [&_a]:font-medium [&_a]:underline [&_h1]:text-base [&_h1]:font-semibold [&_h2]:text-base [&_h2]:font-semibold [&_h3]:text-sm [&_h3]:font-semibold [&_ol]:my-1 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:my-1 [&_strong]:font-semibold [&_ul]:my-1 [&_ul]:ml-5 [&_ul]:list-disc" v-html="renderedBonusNotice"></div>
                      </div>

                      <!-- Step 1: Amount Selection -->
                      <div class="space-y-3">
                        <div class="flex items-center gap-2">
                          <span class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 text-[11px] font-bold text-white">1</span>
                          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.selectAmountStep') }}</h3>
                        </div>
                        <AmountInput
                          v-model="amount"
                          :amounts="quickRechargeAmounts"
                          :min="globalMinAmount"
                          :max="globalMaxAmount"
                          :bonus-tiers="rechargeBonusTiers"
                          :bonus-mode="rechargeBonusMode"
                          :multiplier="balanceRechargeMultiplier"
                          :currency="selectedCurrency"
                          :error="amountError"
                        />
                      </div>

                      <!-- Step 2: Payment Method -->
                      <div class="space-y-3 border-t border-gray-100 pt-5 dark:border-dark-700/70">
                        <div class="flex items-center gap-2">
                          <span class="flex h-5 w-5 items-center justify-center rounded-full bg-primary-600 text-[11px] font-bold text-white">2</span>
                          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.paymentMethod') }}</h3>
                        </div>
                        <PaymentMethodSelector
                          compact
                          :show-label="false"
                          :methods="methodOptions"
                          :selected="selectedMethod"
                          @select="selectedMethod = $event"
                        />
                      </div>
                    </div>

                    <!-- Right: Sticky Order Summary & Primary Checkout CTA -->
                    <aside
                      data-testid="recharge-summary"
                      class="recharge-summary flex flex-col justify-between rounded-2xl border border-gray-200/80 bg-gray-50/85 p-5 dark:border-dark-700/80 dark:bg-dark-900/45 lg:sticky lg:top-24"
                    >
                      <div>
                        <div class="flex items-center justify-between gap-2 pb-3.5 border-b border-gray-200/70 dark:border-dark-700/80">
                          <div class="flex items-center gap-2">
                            <Icon name="dollar" size="sm" class="text-primary-600 dark:text-primary-400" />
                            <h3 class="text-base font-semibold text-gray-950 dark:text-white">{{ t('payment.orderSummary') }}</h3>
                          </div>
                          <span
                            v-if="selectedMethodLabel"
                            class="rounded-full bg-white px-2.5 py-0.5 text-xs font-medium text-gray-600 shadow-sm dark:bg-dark-800 dark:text-dark-200"
                          >
                            {{ selectedMethodLabel }}
                          </span>
                        </div>

                        <div class="mt-4 space-y-3 text-sm">
                          <div class="flex items-center justify-between gap-4">
                            <span class="text-gray-500 dark:text-dark-400">{{ t('payment.paymentAmount') }}</span>
                            <span
                              data-testid="summary-payment-amount"
                              :class="['font-medium tabular-nums', discountAmount > 0 ? 'text-gray-400 line-through dark:text-gray-500' : 'text-gray-900 dark:text-white']"
                            >{{ formatSelectedPaymentAmount(validAmount) }}</span>
                          </div>
                          <div v-if="discountAmount > 0" class="flex items-center justify-between gap-4" data-testid="recharge-discount-row">
                            <span class="text-gray-500 dark:text-dark-400">{{ t('payment.rechargeBonus.discountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</span>
                            <span class="rounded-md bg-red-50 px-1.5 py-0.5 text-xs font-semibold tabular-nums text-red-600 dark:bg-red-900/25 dark:text-red-300">-{{ formatSelectedPaymentAmount(discountAmount) }}</span>
                          </div>
                          <div v-if="feeRate > 0" class="flex items-center justify-between gap-4">
                            <span class="text-gray-500 dark:text-dark-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                            <span data-testid="summary-fee-amount" class="font-medium tabular-nums text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(feeAmount) }}</span>
                          </div>
                          <div v-if="showBonusRow" class="flex items-center justify-between gap-4" data-testid="recharge-bonus-row">
                            <span class="text-gray-500 dark:text-dark-400">{{ t('payment.rechargeBonus.amountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</span>
                            <span class="rounded-md bg-red-50 px-1.5 py-0.5 text-xs font-semibold tabular-nums text-red-600 dark:bg-red-900/25 dark:text-red-300">+${{ bonusQuote.bonus.toFixed(2) }}</span>
                          </div>
                          <div v-if="showCreditedBalance" class="flex items-center justify-between gap-4">
                            <span class="text-gray-500 dark:text-dark-400">{{ t('payment.creditedBalance') }}</span>
                            <span data-testid="summary-credited-amount" class="font-semibold tabular-nums text-emerald-700 dark:text-emerald-300">${{ creditedAmount.toFixed(2) }}</span>
                          </div>

                          <!-- Actual Pay Total -->
                          <div class="recharge-total border-t border-gray-200/80 pt-4 dark:border-dark-700">
                            <div class="flex items-baseline justify-between gap-4">
                              <span class="text-sm font-semibold text-gray-700 dark:text-gray-200">{{ t('payment.actualPay') }}</span>
                              <span
                                data-testid="summary-total-amount"
                                class="text-2xl font-bold tracking-tight tabular-nums text-primary-600 dark:text-primary-400 sm:text-3xl"
                              >{{ formatSelectedPaymentAmount(totalAmount) }}</span>
                            </div>
                            <div
                              v-if="validAmount > 0"
                              class="mt-2.5 flex items-center justify-between gap-2 rounded-xl bg-emerald-50/75 px-3 py-2 text-xs text-emerald-800 dark:bg-emerald-950/35 dark:text-emerald-300"
                            >
                              <span>{{ t('payment.projectedBalance') }}</span>
                              <strong class="font-semibold tabular-nums">${{ projectedBalance.toFixed(2) }}</strong>
                            </div>
                            <p v-else class="mt-2 text-xs leading-5 text-gray-500 dark:text-dark-400">
                              {{ t('payment.enterAmountHint') }}
                            </p>
                          </div>
                        </div>
                      </div>

                      <!-- Primary Checkout Button -->
                      <div class="recharge-action mt-5 space-y-3">
                        <button
                          data-testid="recharge-submit"
                          :class="['btn w-full rounded-xl px-5 py-3 text-sm font-semibold sm:text-base', paymentButtonClass]"
                          :disabled="!canSubmit || submitting"
                          @click="handleSubmitRecharge"
                        >
                          <span v-if="submitting" class="flex items-center justify-center gap-2">
                            <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                            {{ t('common.processing') }}
                          </span>
                          <span v-else class="flex items-center justify-center gap-2">
                            {{ t('payment.createOrder') }} {{ formatSelectedPaymentAmount(totalAmount) }}
                            <Icon name="arrowRight" size="sm" />
                          </span>
                        </button>
                        <div class="flex items-start gap-2 text-[11px] leading-4 text-gray-500 dark:text-dark-400">
                          <Icon name="shield" size="xs" class="mt-0.5 shrink-0 text-emerald-600 dark:text-emerald-400" />
                          <span>{{ t('payment.instantCreditHint') }}</span>
                        </div>
                      </div>
                    </aside>
                  </div>
                </div>
              </section>
            </template>
          </template>

          <!-- Subscribe Tab -->
          <template v-if="isSubscriptionActive()">
            <!-- Subscription confirm (inline, replaces plan list) -->
            <template v-if="selectedPlan">
              <section class="recharge-panel overflow-hidden rounded-2xl border border-gray-200/80 bg-white shadow-card dark:border-dark-700/80 dark:bg-dark-800/80">
                <header class="recharge-divider border-b border-gray-100 px-5 py-5 dark:border-dark-700/80 sm:px-7">
                  <h2 class="text-xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-2xl">{{ t('payment.subscriptionCheckoutTitle') }}</h2>
                  <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-dark-400">{{ t('payment.subscriptionCheckoutSubtitle') }}</p>
                </header>
                <div class="grid gap-6 p-5 sm:p-7 lg:grid-cols-[minmax(0,1fr)_360px]">
                  <div>
                    <div class="mb-3 flex flex-wrap items-center gap-2">
                      <span :class="['rounded-lg border px-2.5 py-0.5 text-xs font-medium', planBadgeClass]">
                        {{ platformLabel(selectedPlan.group_platform || '') }}
                      </span>
                      <h3 class="text-lg font-bold text-gray-900 dark:text-white">{{ selectedPlan.name }}</h3>
                    </div>
                    <div class="flex flex-wrap items-baseline gap-2">
                      <span v-if="selectedPlan.original_price" class="text-sm text-gray-400 line-through dark:text-gray-500">
                        {{ formatSelectedSubscriptionPaymentAmount(selectedPlan.original_price) }}
                      </span>
                      <span :class="['text-3xl font-bold tabular-nums', planTextClass]">{{ formatSelectedSubscriptionPaymentAmount(selectedPlan.price) }}</span>
                      <span class="text-sm text-gray-500 dark:text-dark-400">/ {{ planValiditySuffix }}</span>
                    </div>
                    <p v-if="selectedPlan.description" class="mt-2 text-sm leading-relaxed text-gray-500 dark:text-dark-400">{{ selectedPlan.description }}</p>

                    <div class="mt-5 grid grid-cols-2 gap-4 rounded-xl border border-gray-100 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-900/40">
                      <div>
                        <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.planCard.rate') }}</span>
                        <div :class="['mt-0.5 text-lg font-bold tabular-nums', planTextClass]">×{{ selectedPlan.rate_multiplier ?? 1 }}</div>
                      </div>
                      <div v-if="planHasPeakRate(selectedPlan)">
                        <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.planCard.peakRate') }}</span>
                        <div class="mt-0.5 text-sm font-semibold text-amber-700 dark:text-amber-300">{{ planPeakRateLabel(selectedPlan) }}</div>
                      </div>
                      <div v-if="selectedPlan.daily_limit_usd != null">
                        <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.planCard.dailyLimit') }}</span>
                        <div class="mt-0.5 text-lg font-semibold tabular-nums text-gray-800 dark:text-gray-200">${{ selectedPlan.daily_limit_usd }}</div>
                      </div>
                      <div v-if="selectedPlan.weekly_limit_usd != null">
                        <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.planCard.weeklyLimit') }}</span>
                        <div class="mt-0.5 text-lg font-semibold tabular-nums text-gray-800 dark:text-gray-200">${{ selectedPlan.weekly_limit_usd }}</div>
                      </div>
                      <div v-if="selectedPlan.monthly_limit_usd != null">
                        <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.planCard.monthlyLimit') }}</span>
                        <div class="mt-0.5 text-lg font-semibold tabular-nums text-gray-800 dark:text-gray-200">${{ selectedPlan.monthly_limit_usd }}</div>
                      </div>
                      <div v-if="selectedPlan.daily_limit_usd == null && selectedPlan.weekly_limit_usd == null && selectedPlan.monthly_limit_usd == null">
                        <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.planCard.quota') }}</span>
                        <div class="mt-0.5 text-lg font-semibold text-gray-800 dark:text-gray-200">{{ t('payment.planCard.unlimited') }}</div>
                      </div>
                    </div>

                    <div v-if="enabledMethods.length >= 1" class="mt-6">
                      <PaymentMethodSelector
                        :methods="subMethodOptions"
                        :selected="selectedMethod"
                        @select="selectedMethod = $event"
                      />
                    </div>
                  </div>

                  <aside class="recharge-summary flex flex-col justify-between rounded-2xl border border-gray-200/80 bg-gray-50/85 p-5 dark:border-dark-700/80 dark:bg-dark-900/45">
                    <div>
                      <h3 class="border-b border-gray-200/70 pb-3.5 text-base font-semibold text-gray-950 dark:border-dark-700/80 dark:text-white">{{ t('payment.orderSummary') }}</h3>
                      <div class="mt-4 space-y-3.5 text-sm">
                        <div class="flex justify-between gap-4">
                          <span class="text-gray-500 dark:text-dark-400">{{ t('payment.amountLabel') }}</span>
                          <span class="font-medium tabular-nums text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(subPaymentAmount) }}</span>
                        </div>
                        <div v-if="feeRate > 0 && selectedPlan.price > 0" class="flex justify-between gap-4">
                          <span class="text-gray-500 dark:text-dark-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                          <span class="font-medium tabular-nums text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(subFeeAmount) }}</span>
                        </div>
                        <div class="recharge-total flex items-baseline justify-between gap-4 border-t border-gray-200/80 pt-4 dark:border-dark-700">
                          <span class="font-semibold text-gray-700 dark:text-gray-200">{{ t('payment.actualPay') }}</span>
                          <span class="text-2xl font-bold tabular-nums text-primary-600 dark:text-primary-400">{{ formatSelectedPaymentAmount(subTotalAmount) }}</span>
                        </div>
                      </div>
                    </div>
                    <div class="mt-6 space-y-2.5">
                      <button :class="['btn w-full rounded-xl py-3 text-base font-semibold', paymentButtonClass]" :disabled="!canSubmitSubscription || submitting" @click="confirmSubscribe">
                        <span v-if="submitting" class="flex items-center justify-center gap-2">
                          <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                          {{ t('common.processing') }}
                        </span>
                        <span v-else>{{ t('payment.createOrder') }} {{ formatSelectedPaymentAmount(subTotalAmount) }}</span>
                      </button>
                      <button class="btn btn-secondary w-full rounded-xl" @click="selectedPlan = null">{{ t('common.cancel') }}</button>
                    </div>
                  </aside>
                </div>
              </section>
            </template>

            <!-- Plan list -->
            <template v-else>
              <section class="recharge-panel overflow-hidden rounded-2xl border border-gray-200/80 bg-white shadow-card dark:border-dark-700/80 dark:bg-dark-800/80">
                <header class="recharge-divider border-b border-gray-100 px-5 py-5 dark:border-dark-700/80 sm:px-7">
                  <h2 class="text-xl font-bold tracking-tight text-gray-950 dark:text-white sm:text-2xl">{{ t('payment.subscriptionTitle') }}</h2>
                  <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-dark-400">{{ t('payment.subscriptionSubtitle') }}</p>
                </header>
                <div class="px-5 py-6 sm:px-7">
                  <div v-if="checkout.plans.length === 0" class="py-12 text-center">
                    <Icon name="gift" size="xl" class="mx-auto mb-3 text-gray-300 dark:text-dark-600" />
                    <p class="text-gray-500 dark:text-dark-400">{{ t('payment.noPlans') }}</p>
                  </div>
                  <div v-else :class="planGridClass">
                    <SubscriptionPlanCard v-for="plan in checkout.plans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlan" />
                  </div>
                  <div v-if="activeSubscriptions.length > 0" class="mt-8 border-t border-gray-100 pt-6 dark:border-dark-700">
                    <p class="mb-3 text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.activeSubscription') }}</p>
                    <div class="space-y-2.5">
                      <div
                        v-for="sub in activeSubscriptions"
                        :key="sub.id"
                        class="flex items-center gap-3 rounded-xl border border-gray-200/80 bg-gray-50/75 px-3.5 py-2.5 dark:border-dark-700 dark:bg-dark-900/40"
                      >
                        <div :class="['h-7 w-1 shrink-0 rounded-full', platformAccentBarClass(sub.group?.platform || '')]" />
                        <div class="min-w-0 flex-1">
                          <div class="flex items-center gap-1.5">
                            <span class="truncate text-xs font-semibold text-gray-900 dark:text-white">{{ sub.group?.name || t('payment.groupFallback', { id: sub.group_id }) }}</span>
                            <span :class="['shrink-0 rounded-full px-1.5 py-0.5 text-[10px] font-medium', platformBadgeLightClass(sub.group?.platform || '')]">{{ platformLabel(sub.group?.platform || '') }}</span>
                          </div>
                          <div class="mt-0.5 flex flex-wrap gap-x-3 text-[11px] text-gray-500 dark:text-dark-400">
                            <span>{{ t('payment.planCard.rate') }}: ×{{ sub.group?.rate_multiplier ?? 1 }}</span>
                            <span v-if="subscriptionHasPeakRate(sub)">{{ t('payment.planCard.peakRate') }}: {{ subscriptionPeakRateLabel(sub) }}</span>
                            <span v-if="sub.group?.daily_limit_usd == null && sub.group?.weekly_limit_usd == null && sub.group?.monthly_limit_usd == null">{{ t('payment.planCard.quota') }}: {{ t('payment.planCard.unlimited') }}</span>
                            <span v-if="sub.expires_at">{{ t('userSubscriptions.daysRemaining', { days: getDaysRemaining(sub.expires_at) }) }}</span>
                            <span v-else>{{ t('userSubscriptions.noExpiration') }}</span>
                          </div>
                        </div>
                        <span class="badge badge-success shrink-0 text-[10px]">{{ t('userSubscriptions.status.active') }}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </section>
            </template>
          </template>
        </template>

        <!-- Help / Guide Card -->
        <section
          v-if="(checkout.help_text || checkout.help_image_url) && paymentPhase === 'select' && !selectedPlan"
          class="card p-4 sm:p-5"
        >
          <div class="mb-3 flex items-center gap-2 text-sm font-semibold text-gray-900 dark:text-white">
            <Icon name="infoCircle" size="sm" class="text-primary-600 dark:text-primary-400" />
            <span>{{ t('payment.helpTitle') }}</span>
          </div>
          <div class="flex flex-col items-center gap-4">
            <img
              v-if="checkout.help_image_url"
              :src="checkout.help_image_url"
              alt=""
              class="h-44 max-w-full cursor-pointer rounded-xl object-contain transition-opacity hover:opacity-85"
              @click="previewImage = checkout.help_image_url"
            />
            <div v-if="checkout.help_text" class="markdown-body w-full overflow-x-auto break-words" v-html="renderedHelpText"></div>
          </div>
        </section>
      </template>
    </div>
    <!-- Renewal Plan Selection Modal -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="showRenewalModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4" @click.self="closeRenewalModal">
          <div class="relative flex max-h-full w-full max-w-lg flex-col rounded-2xl border border-gray-200 bg-white p-6 shadow-2xl dark:border-dark-700 dark:bg-dark-900">
            <!-- Close button -->
            <button class="absolute right-4 top-4 rounded-lg p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700 dark:hover:text-gray-200" @click="closeRenewalModal">
              <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
            <h3 class="mb-4 shrink-0 text-lg font-semibold text-gray-900 dark:text-white">{{ t('payment.selectPlan') }}</h3>
            <div class="min-h-0 space-y-4 overflow-y-auto">
              <SubscriptionPlanCard v-for="plan in renewalPlans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlanFromModal" />
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
    <!-- Image Preview Overlay -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="previewImage" class="fixed inset-0 z-[60] flex items-center justify-center bg-black/70 backdrop-blur-sm" @click="previewImage = ''">
          <img :src="previewImage" alt="" class="max-h-[85vh] max-w-[90vw] rounded-xl object-contain shadow-2xl" />
        </div>
      </Transition>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import '@/styles/announcement-markdown.css'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { usePaymentStore } from '@/stores/payment'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { useAppStore } from '@/stores'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { paymentAPI } from '@/api/payment'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import { isMobileDevice } from '@/utils/device'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel, type PeakRateFields } from '@/utils/peak-rate'
import type { SubscriptionPlan, CheckoutInfoResponse, CreateOrderResult, OrderType } from '@/types/payment'
import { formatRechargeBonusNumber, normalizeRechargeBonusMode, normalizeRechargeBonusTiers, quoteRechargeBonus } from '@/utils/rechargeBonus'
import AppLayout from '@/components/layout/AppLayout.vue'
import AmountInput from '@/components/payment/AmountInput.vue'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'
import { paymentMethodOrder, getPaymentPopupFeatures, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/components/payment/providerConfig'
import {
  PAYMENT_RECOVERY_STORAGE_KEY,
  buildCreateOrderPayload,
  clearPaymentRecoverySnapshot,
  decidePaymentLaunch,
  getVisibleMethods,
  normalizeVisibleMethod,
  readPaymentRecoverySnapshot,
  type PaymentRecoverySnapshot,
  writePaymentRecoverySnapshot,
} from '@/components/payment/paymentFlow'
import { platformAccentBarClass, platformBadgeLightClass, platformBadgeClass, platformTextClass, platformLabel } from '@/utils/platformColors'
import SubscriptionPlanCard from '@/components/payment/SubscriptionPlanCard.vue'
import PaymentStatusPanel from '@/components/payment/PaymentStatusPanel.vue'
import Icon from '@/components/icons/Icon.vue'
import { DEFAULT_PAYMENT_CURRENCY, formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import { planValiditySuffix as validitySuffixOf } from '@/components/payment/validity'
import type { PaymentMethodOption } from '@/components/payment/PaymentMethodSelector.vue'
import { buildPaymentErrorToastMessage, describePaymentScenarioError } from './paymentUx'
import { hasWechatResumeQuery, parseWechatResumeRoute, stripWechatResumeQuery } from './paymentWechatResume'
import { customPaymentTypeDefinition } from '@/custom/payments'
import { filterQuickRechargeAmounts } from '@/custom/modules/payment-display/quickAmounts'

const i18n = useI18n()
const { t } = i18n
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const paymentStore = usePaymentStore()
const subscriptionStore = useSubscriptionStore()
const appStore = useAppStore()

const user = computed(() => authStore.user)
const rechargeAccountInitial = computed(() => {
  const name = user.value?.username || user.value?.email || ''
  return name ? name.slice(0, 2).toUpperCase() : 'U'
})
const activeSubscriptions = computed(() => subscriptionStore.activeSubscriptions)

function getDaysRemaining(expiresAt: string): number {
  const diff = new Date(expiresAt).getTime() - Date.now()
  return Math.max(0, Math.ceil(diff / (1000 * 60 * 60 * 24)))
}

function subscriptionHasPeakRate(sub: { group?: PeakRateFields | null }): boolean {
  return hasPeakRate(sub.group)
}

function subscriptionPeakRateLabel(sub: { group?: PeakRateFields | null }): string {
  return formatPeakRateWindow(sub.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

const loading = ref(true)
const submitting = ref(false)
const errorMessage = ref('')
const errorHintMessage = ref('')
const activeTab = ref<'recharge' | 'subscription'>('recharge')
const amount = ref<number | null>(null)
const selectedMethod = ref('')
const selectedPlan = ref<SubscriptionPlan | null>(null)
const previewImage = ref('')

const paymentPhase = ref<'select' | 'paying'>('select')

interface CreateOrderOptions {
  openid?: string
  wechatResumeToken?: string
  paymentType?: string
  isResume?: boolean
  mobileQrFallbackAttempted?: boolean
}

interface WeixinJSBridgeLike {
  invoke(
    action: string,
    payload: Record<string, unknown>,
    callback: (result: Record<string, unknown>) => void,
  ): void
}

function emptyPaymentState(): PaymentRecoverySnapshot {
  return {
    orderId: 0,
    amount: 0,
    qrCode: '',
    expiresAt: '',
    paymentType: '',
    payUrl: '',
    outTradeNo: '',
    clientSecret: '',
    intentId: '',
    currency: '',
    countryCode: '',
    paymentEnv: '',
    payAmount: 0,
    orderType: '',
    paymentMode: '',
    resumeToken: '',
    alipayMobilePrecreateDeepLink: false,
    createdAt: 0,
  }
}

function getWeixinJSBridge(): WeixinJSBridgeLike | undefined {
  return (window as Window & { WeixinJSBridge?: WeixinJSBridgeLike }).WeixinJSBridge
}

function waitForWeixinJSBridge(timeoutMs = 4000): Promise<WeixinJSBridgeLike | null> {
  const existing = getWeixinJSBridge()
  if (existing) return Promise.resolve(existing)

  return new Promise((resolve) => {
    let settled = false
    const finish = (bridge: WeixinJSBridgeLike | null) => {
      if (settled) return
      settled = true
      document.removeEventListener('WeixinJSBridgeReady', handleReady)
      document.removeEventListener('onWeixinJSBridgeReady', handleReady)
      window.clearTimeout(timer)
      resolve(bridge)
    }
    const handleReady = () => finish(getWeixinJSBridge() ?? null)
    const timer = window.setTimeout(() => finish(getWeixinJSBridge() ?? null), timeoutMs)
    document.addEventListener('WeixinJSBridgeReady', handleReady, false)
    document.addEventListener('onWeixinJSBridgeReady', handleReady, false)
  })
}

async function invokeWechatJsapiPayment(payload: Record<string, unknown>): Promise<Record<string, unknown>> {
  const bridge = await waitForWeixinJSBridge()
  if (!bridge) {
    throw new Error('WECHAT_JSAPI_UNAVAILABLE')
  }
  return new Promise((resolve) => {
    bridge.invoke('getBrandWCPayRequest', payload, (result) => resolve(result || {}))
  })
}

const paymentState = ref<PaymentRecoverySnapshot>(emptyPaymentState())

function persistRecoverySnapshot(snapshot: PaymentRecoverySnapshot) {
  if (typeof window === 'undefined' || !snapshot.orderId) return
  writePaymentRecoverySnapshot(window.localStorage, snapshot, PAYMENT_RECOVERY_STORAGE_KEY)
}

function removeRecoverySnapshot() {
  if (typeof window === 'undefined') return
  clearPaymentRecoverySnapshot(window.localStorage, PAYMENT_RECOVERY_STORAGE_KEY)
}

function resetPayment() {
  paymentPhase.value = 'select'
  paymentState.value = emptyPaymentState()
  removeRecoverySnapshot()
}

async function redirectToPaymentResult(state: PaymentRecoverySnapshot): Promise<void> {
  const query: Record<string, string | undefined> = {}
  if (state.orderId > 0) {
    query.order_id = String(state.orderId)
  }
  if (state.outTradeNo) {
    query.out_trade_no = state.outTradeNo
  }
  if (state.resumeToken) {
    query.resume_token = state.resumeToken
  }
  await router.push({
    path: '/payment/result',
    query,
  })
}

function buildWechatOAuthAuthorizeUrl(
  authorizeUrl: string,
  context: { paymentType: string; orderType: OrderType; planId?: number; orderAmount: number },
): string {
  const normalizedUrl = authorizeUrl.trim()
  if (!normalizedUrl || typeof window === 'undefined') {
    return normalizedUrl
  }

  try {
    const targetUrl = new URL(normalizedUrl, window.location.origin)
    const redirectPath = targetUrl.searchParams.get('redirect') || '/purchase'
    const redirectUrl = new URL(redirectPath, window.location.origin)
    const paymentType = normalizeVisibleMethod(context.paymentType) || context.paymentType.trim() || 'wxpay'

    redirectUrl.searchParams.set('payment_type', paymentType)
    redirectUrl.searchParams.set('order_type', context.orderType)

    if (context.planId) {
      redirectUrl.searchParams.set('plan_id', String(context.planId))
    } else {
      redirectUrl.searchParams.delete('plan_id')
    }

    if (context.orderAmount > 0) {
      redirectUrl.searchParams.set('amount', String(context.orderAmount))
    } else {
      redirectUrl.searchParams.delete('amount')
    }

    targetUrl.searchParams.set('redirect', `${redirectUrl.pathname}${redirectUrl.search}`)
    return targetUrl.toString()
  } catch {
    return normalizedUrl
  }
}

function onPaymentDone() {
  const wasSubscription = paymentState.value.orderType === 'subscription'
  resetPayment()
  selectedPlan.value = null
  if (wasSubscription) {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
}

async function onPaymentSuccess() {
  const completedPayment = { ...paymentState.value }
  removeRecoverySnapshot()
  authStore.refreshUser()
  if (paymentState.value.orderType === 'subscription') {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
  await redirectToPaymentResult(completedPayment)
}

function onPaymentSettled() {
  removeRecoverySnapshot()
}

// All checkout data from single API call
const checkout = ref<CheckoutInfoResponse>({
  methods: {}, global_min: 0, global_max: 0,
  plans: [], balance_disabled: false, balance_recharge_multiplier: 1, subscription_usd_to_cny_rate: 0, recharge_fee_rate: 0, help_text: '', help_image_url: '', stripe_publishable_key: '',
  recharge_bonus_tiers: [], recharge_bonus_mode: 'bonus', recharge_bonus_notice: '',
})

const renderedHelpText = computed(() => DOMPurify.sanitize(
  marked.parse(checkout.value.help_text || '', { async: false, gfm: true, breaks: false }),
))

// 充值赠送活动文案：后台 Markdown 配置，空字符串时金额卡顶部不渲染
const renderedBonusNotice = computed(() => {
  const raw = (checkout.value.recharge_bonus_notice || '').trim()
  if (!raw) return ''
  return DOMPurify.sanitize(marked.parse(raw, { async: false, gfm: true, breaks: true }))
})

// 订阅功能开关（public settings 的 subscription_enabled，opt-out）。关闭后购买页只保留充值：
// 不再渲染「订阅」tab，只剩单个 tab 时顶部切换器也随之隐藏。
const subscriptionEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))

const tabs = computed(() => {
  const result: { key: 'recharge' | 'subscription'; label: string }[] = []
  if (!checkout.value.balance_disabled) result.push({ key: 'recharge', label: t('payment.tabTopUp') })
  if (subscriptionEnabled.value) result.push({ key: 'subscription', label: t('payment.tabSubscribe') })
  return result
})

function isSubscriptionActive(): boolean {
  return activeTab.value === 'subscription'
}

// tab 列表随 checkout（balance_disabled）与订阅开关变化。当前 tab 不在列表里时收敛到第一个可用 tab，
// 两个方向都覆盖：关闭订阅 → 回到充值；仅订阅站点重新打开订阅 → 进入订阅。列表为空时模板展示不可用提示。
watch(tabs, (available) => {
  if (available.some((tab) => tab.key === activeTab.value)) return
  const leavingSubscription = activeTab.value === 'subscription'
  activeTab.value = available[0]?.key ?? 'recharge'
  if (leavingSubscription) selectedPlan.value = null
})

const visibleMethods = computed(() => getVisibleMethods(checkout.value.methods))
const enabledMethods = computed(() => Object.keys(visibleMethods.value))
const validAmount = computed(() => amount.value ?? 0)
const balanceRechargeMultiplier = computed(() => {
  const multiplier = checkout.value.balance_recharge_multiplier
  return Number.isFinite(multiplier) && multiplier > 0 ? multiplier : 1
})
// 订阅 CNY 换算汇率（1 USD = X CNY）。0 = 未配置，订阅保持 price 直付（与后端 opt-in 条件严格镜像）。
const subscriptionUsdToCnyRate = computed(() => {
  const rate = checkout.value.subscription_usd_to_cny_rate
  return Number.isFinite(rate) && rate > 0 ? rate : 0
})
const rechargeBonusTiers = computed(() => normalizeRechargeBonusTiers(checkout.value.recharge_bonus_tiers))
const rechargeBonusMode = computed(() => normalizeRechargeBonusMode(checkout.value.recharge_bonus_mode))
const quickRechargeAmountMax = computed(() => {
  const value = Number(appStore.cachedPublicSettings?.payment_quick_amount_max)
  return Number.isFinite(value) && value >= 0 ? value : 500
})
const quickRechargeAmounts = computed(() => filterQuickRechargeAmounts(quickRechargeAmountMax.value))

// Adaptive grid: center single card, 2-col for 2 plans, 3-col for 3+
const planGridClass = computed(() => {
  const n = checkout.value.plans.length
  if (n <= 2) return 'grid grid-cols-1 gap-6 sm:grid-cols-2'
  return 'grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3'
})

// Check if an amount fits a method's [min, max]. 0 = no limit.
function amountFitsMethod(amt: number, methodType: string): boolean {
  if (amt <= 0) return true
  const ml = visibleMethods.value[methodType]
  if (!ml) return false
  if (ml.single_min > 0 && amt < ml.single_min) return false
  if (ml.single_max > 0 && amt > ml.single_max) return false
  return true
}

function paymentMethodAvailability(amt: number, methodType: string): Pick<PaymentMethodOption, 'available' | 'unavailable_reason'> {
  const limit = visibleMethods.value[methodType]
  if (!limit || limit.available === false) return { available: false, unavailable_reason: 'provider' }
  if (amt > 0 && limit.single_min > 0 && amt < limit.single_min) return { available: false, unavailable_reason: 'minimum' }
  if (amt > 0 && limit.single_max > 0 && amt > limit.single_max) return { available: false, unavailable_reason: 'maximum' }
  return { available: true }
}

// Visible methods decide the amount range shown to users.
const globalMinAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_min <= 0)) return 0
  return Math.min(...limits.map(limit => limit.single_min))
})
const globalMaxAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_max <= 0)) return 0
  return Math.max(...limits.map(limit => limit.single_max))
})

// Selected method's limits (for validation and error messages)
const selectedLimit = computed(() => visibleMethods.value[selectedMethod.value])
const selectedCurrency = computed(() => normalizePaymentCurrency(selectedLimit.value?.currency))
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

function currencyFractionDigits(currency: string): number {
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency,
    }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function roundPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.round(value * factor) / factor
}

function ceilPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.ceil(value * factor) / factor
}

function subscriptionPaymentAmountForCurrency(value: number, currency: string): number {
  const rate = subscriptionUsdToCnyRate.value
  if (rate <= 0 || currency !== DEFAULT_PAYMENT_CURRENCY) return roundPaymentAmount(value, currency)
  return roundPaymentAmount(value * rate, currency)
}

function formatSelectedPaymentAmount(value: number): string {
  return formatPaymentAmount(value, selectedCurrency.value, localeCode.value)
}

function formatSelectedSubscriptionPaymentAmount(value: number): string {
  return formatSelectedPaymentAmount(subscriptionPaymentAmountForCurrency(value, selectedCurrency.value))
}

// 充值优惠：阈值按输入金额命中；赠金模式按到账基数（输入 × 倍率）加赠送，折扣模式按百分比减实付。
// 与后端 quoteRechargeBonus 一致；渠道限额、手续费、实付都按折后基数（payBaseAmount）计算，提交仍发送输入金额。
const bonusQuote = computed(() => quoteRechargeBonus(rechargeBonusTiers.value, validAmount.value, {
  multiplier: balanceRechargeMultiplier.value,
  mode: rechargeBonusMode.value,
  currencyDigits: currencyFractionDigits(selectedCurrency.value),
}))
const payBaseAmount = computed(() => bonusQuote.value.payBase)
const discountAmount = computed(() => roundPaymentAmount(validAmount.value - payBaseAmount.value, selectedCurrency.value))
const creditedAmount = computed(() => bonusQuote.value.credited)
const projectedBalance = computed(() => {
  const current = Number(user.value?.balance ?? 0)
  return (Number.isFinite(current) ? current : 0) + creditedAmount.value
})
const selectedMethodLabel = computed(() => {
  const type = selectedMethod.value
  if (!type) return ''
  const ml = visibleMethods.value[type]
  return ml?.display_name || t(`payment.methods.${type}`, type)
})
const showBonusRow = computed(() => bonusQuote.value.mode !== 'discount' && bonusQuote.value.bonus > 0)
const showCreditedBalance = computed(() => balanceRechargeMultiplier.value !== 1 || bonusQuote.value.percent > 0)

const methodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    const currency = normalizePaymentCurrency(ml?.currency)
    // Single-transaction limits cap the recharge amount the user enters; the
    // fee is the site's surcharge on top and must not shrink the usable range
    // (a 200 cap would otherwise reject an exactly-200 recharge).
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      ...paymentMethodAvailability(payBaseAmount.value, type),
      minimum_amount: ml?.single_min,
      maximum_amount: ml?.single_max,
      currency,
    }
  })
)

const feeRate = computed(() => checkout.value?.recharge_fee_rate ?? 0)
const feeAmount = computed(() =>
  feeRate.value > 0 && payBaseAmount.value > 0
    ? Math.ceil(((payBaseAmount.value * feeRate.value) / 100) * 100) / 100
    : 0
)
const totalAmount = computed(() =>
  feeRate.value > 0 && payBaseAmount.value > 0
    ? Math.round((payBaseAmount.value + feeAmount.value) * 100) / 100
    : payBaseAmount.value
)
const amountError = computed(() => {
  if (validAmount.value <= 0) return ''
  // No method can handle this amount
  if (!enabledMethods.value.some((m) => amountFitsMethod(payBaseAmount.value, m))) {
    return t('payment.amountNoMethod')
  }
  // Selected method can't handle this amount (but others can)
  const ml = selectedLimit.value
  if (ml) {
    if (ml.single_min > 0 && payBaseAmount.value < ml.single_min) return t('payment.amountTooLow', { min: formatSelectedPaymentAmount(ml.single_min) })
    if (ml.single_max > 0 && payBaseAmount.value > ml.single_max) return t('payment.amountTooHigh', { max: formatSelectedPaymentAmount(ml.single_max) })
  }
  return ''
})

const canSubmit = computed(() =>
  validAmount.value > 0
    && amountFitsMethod(payBaseAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

const subPaymentAmount = computed(() => {
  const price = selectedPlan.value?.price ?? 0
  return subscriptionPaymentAmountForCurrency(price, selectedCurrency.value)
})

const subFeeAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return 0
  return ceilPaymentAmount((subPaymentAmount.value * feeRate.value) / 100, selectedCurrency.value)
})

const subTotalAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return subPaymentAmount.value
  return roundPaymentAmount(subPaymentAmount.value + subFeeAmount.value, selectedCurrency.value)
})

function subscriptionTotalAmountForCurrency(value: number, currency: string): number {
  const paymentAmount = subscriptionPaymentAmountForCurrency(value, currency)
  if (feeRate.value <= 0 || paymentAmount <= 0) return paymentAmount
  const fee = ceilPaymentAmount((paymentAmount * feeRate.value) / 100, currency)
  return roundPaymentAmount(paymentAmount + fee, currency)
}

// Subscription-specific: method options based on gateway pay amount
const subMethodOptions = computed<PaymentMethodOption[]>(() => {
  const price = selectedPlan.value?.price ?? 0
  return enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    const currency = normalizePaymentCurrency(ml?.currency)
    const payAmount = subscriptionTotalAmountForCurrency(price, currency)
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      ...paymentMethodAvailability(payAmount, type),
      minimum_amount: ml?.single_min,
      maximum_amount: ml?.single_max,
      currency,
    }
  })
})

const canSubmitSubscription = computed(() =>
  selectedPlan.value !== null
    && amountFitsMethod(subTotalAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

// Auto-switch to first available method when current selection can't handle the amount
watch(() => [payBaseAmount.value, selectedMethod.value] as const, ([amt, method]) => {
  if (amt <= 0 || amountFitsMethod(amt, method)) return
  const available = enabledMethods.value.find((m) => amountFitsMethod(amt, m))
  if (available) selectedMethod.value = available
})

// Payment button class: follows selected payment method color
const paymentButtonClass = computed(() => {
  const m = selectedMethod.value
  if (!m) return 'btn-primary'
  if (isBuiltInAlipayMethod(m)) return 'btn-alipay'
  if (isBuiltInWxpayMethod(m)) return 'btn-wxpay'
  if (m === 'stripe') return 'btn-stripe'
  if (m === 'airwallex') return 'btn-airwallex'
  const customClass = customPaymentTypeDefinition(m)?.buttonClass
  if (customClass) return customClass
  return 'btn-primary'
})

// Subscription confirm: platform accent colors (clean card, no gradient)
const planBadgeClass = computed(() => platformBadgeClass(selectedPlan.value?.group_platform || ''))
const planTextClass = computed(() => platformTextClass(selectedPlan.value?.group_platform || ''))

// Renewal modal state
const showRenewalModal = ref(false)
const renewGroupId = ref<number | null>(null)
const renewalPlans = computed(() => {
  if (renewGroupId.value == null) return []
  return checkout.value.plans.filter(p => p.group_id === renewGroupId.value)
})

const planValiditySuffix = computed(() => {
  if (!selectedPlan.value) return ''
  return validitySuffixOf(selectedPlan.value, t)
})

function planHasPeakRate(plan: SubscriptionPlan): boolean {
  return hasPeakRate(plan)
}

function planPeakRateLabel(plan: SubscriptionPlan): string {
  return formatPeakRateWindow(plan, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

function selectPlan(plan: SubscriptionPlan) {
  selectedPlan.value = plan
  errorMessage.value = ''
}

function selectPlanFromModal(plan: SubscriptionPlan) {
  showRenewalModal.value = false
  renewGroupId.value = null
  selectedPlan.value = plan
  errorMessage.value = ''
}

function closeRenewalModal() {
  showRenewalModal.value = false
  renewGroupId.value = null
}

async function handleSubmitRecharge() {
  if (!canSubmit.value || submitting.value) return
  await createOrder(validAmount.value, 'balance')
}

async function confirmSubscribe() {
  if (!selectedPlan.value || submitting.value) return
  await createOrder(selectedPlan.value.price, 'subscription', selectedPlan.value.id)
}

async function createOrder(orderAmount: number, orderType: OrderType, planId?: number, options: CreateOrderOptions = {}) {
  submitting.value = true
  errorMessage.value = ''
  errorHintMessage.value = ''
  const requestType = normalizeVisibleMethod(options.paymentType || selectedMethod.value) || options.paymentType || selectedMethod.value
  try {
    const payload = buildCreateOrderPayload({
      amount: orderAmount,
      paymentType: requestType,
      orderType,
      planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && normalizeVisibleMethod(requestType) === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
    })
    if (options.openid) {
      payload.openid = options.openid
    }
    if (options.wechatResumeToken) {
      payload.wechat_resume_token = options.wechatResumeToken
    }

    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const openWindow = (url: string) => {
      const win = window.open(url, 'paymentPopup', getPaymentPopupFeatures())
      if (!win || win.closed) {
        window.location.href = url
      }
    }
    const visibleMethod = normalizeVisibleMethod(requestType) || requestType
    // When user clicks the dedicated Stripe button, leave method blank so the
    // landing page renders Stripe's full Payment Element (card/link/alipay/wxpay).
    const stripeMethod = visibleMethod === 'stripe'
      ? ''
      : visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret && visibleMethod !== 'airwallex'
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const airwallexRouteUrl = result.client_secret && result.intent_id
      ? router.resolve({
        path: '/payment/airwallex',
        query: {
          order_id: String(result.order_id),
          out_trade_no: result.out_trade_no || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType,
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && visibleMethod === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
      airwallexRouteUrl,
    })

    if (decision.kind === 'wechat_oauth' && decision.oauth?.authorize_url) {
      window.location.href = buildWechatOAuthAuthorizeUrl(decision.oauth.authorize_url, {
        paymentType: visibleMethod,
        orderType,
        planId,
        orderAmount,
      })
      return
    }

    if (decision.kind === 'unhandled') {
      applyScenarioError({ reason: 'UNHANDLED_PAYMENT_SCENARIO' }, visibleMethod)
      return
    }

    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)

    if (decision.kind === 'stripe_popup') {
      openWindow(decision.paymentState.payUrl)
      return
    }
    if (decision.kind === 'stripe_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'airwallex_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'wechat_jsapi' && decision.jsapi) {
      try {
        const jsapiResult = await invokeWechatJsapiPayment(decision.jsapi as Record<string, unknown>)
        const errMsg = String(jsapiResult.err_msg || '').toLowerCase()
        if (errMsg.includes('cancel')) {
          appStore.showInfo(t('payment.qr.cancelled'))
          resetPayment()
        } else if (errMsg && !errMsg.includes('ok')) {
          resetPayment()
          const fallbackApplied = await attemptMobileQrFallback(
            { reason: 'WECHAT_JSAPI_FAILED', message: errMsg },
            {
              orderAmount,
              orderType,
              planId,
              paymentType: visibleMethod,
              attempted: options.mobileQrFallbackAttempted === true,
            },
          )
          if (!fallbackApplied) {
            applyScenarioError({ reason: 'WECHAT_JSAPI_FAILED', message: errMsg }, visibleMethod)
          }
        } else {
          const resultState = { ...decision.paymentState }
          resetPayment()
          await redirectToPaymentResult(resultState)
        }
      } catch (err: unknown) {
        resetPayment()
        const fallbackApplied = await attemptMobileQrFallback(err, {
          orderAmount,
          orderType,
          planId,
          paymentType: visibleMethod,
          attempted: options.mobileQrFallbackAttempted === true,
        })
        if (!fallbackApplied) {
          throw err
        }
      }
      return
    }
    if (decision.kind === 'redirect_waiting' && decision.paymentState.payUrl) {
      if (isMobileDevice()) {
        window.location.href = decision.paymentState.payUrl
        return
      }
      openWindow(decision.paymentState.payUrl)
    }
  } catch (err: unknown) {
    const apiErr = err as Record<string, unknown>
    if (apiErr.reason === 'TOO_MANY_PENDING') {
      const metadata = apiErr.metadata as Record<string, unknown> | undefined
      errorMessage.value = t('payment.errors.tooManyPending', { max: metadata?.max || '' })
      errorHintMessage.value = ''
    } else if (apiErr.reason === 'CANCEL_RATE_LIMITED') {
      errorMessage.value = t('payment.errors.cancelRateLimited')
      errorHintMessage.value = ''
    } else if (await attemptMobileQrFallback(err, {
      orderAmount,
      orderType,
      planId,
      paymentType: requestType,
      attempted: options.mobileQrFallbackAttempted === true,
    })) {
      return
    } else {
      const handled = applyScenarioError(
        err,
        normalizeVisibleMethod(options.paymentType || selectedMethod.value) || selectedMethod.value,
      )
      if (!handled) {
        errorMessage.value = extractI18nErrorMessage(err, t, 'payment.errors', extractApiErrorMessage(err, t('payment.result.failed')))
        errorHintMessage.value = ''
      }
      if (handled) {
        return
      }
    }
    appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  } finally {
    submitting.value = false
  }
}

interface MobileQrFallbackContext {
  orderAmount: number
  orderType: OrderType
  planId?: number
  paymentType: string
  attempted: boolean
}

function shouldFallbackToDesktopQr(err: unknown, paymentMethod: string, attempted: boolean): boolean {
  if (attempted || !isMobileDevice()) {
    return false
  }

  const normalizedMethod = normalizeVisibleMethod(paymentMethod) || paymentMethod
  const reason = typeof err === 'object' && err && 'reason' in err && typeof err.reason === 'string'
    ? err.reason
    : ''
  const message = err instanceof Error
    ? err.message
    : (typeof err === 'object' && err && 'message' in err && typeof err.message === 'string'
      ? err.message
      : '')
  const normalizedMessage = message.toLowerCase()

  if (normalizedMethod === 'wxpay') {
    return reason === 'WECHAT_H5_NOT_AUTHORIZED'
      || reason === 'WECHAT_PAYMENT_MP_NOT_CONFIGURED'
      || reason === 'WECHAT_JSAPI_FAILED'
      || reason === 'PAYMENT_GATEWAY_ERROR'
      || reason === 'UNHANDLED_PAYMENT_SCENARIO'
      || normalizedMessage.includes('weixinjsbridge is unavailable')
      || normalizedMessage.includes('wechat_jsapi_unavailable')
  }

  if (normalizedMethod === 'alipay') {
    return reason === 'PAYMENT_GATEWAY_ERROR' || reason === 'UNHANDLED_PAYMENT_SCENARIO'
  }

  return false
}

async function attemptMobileQrFallback(err: unknown, context: MobileQrFallbackContext): Promise<boolean> {
  if (!shouldFallbackToDesktopQr(err, context.paymentType, context.attempted)) {
    return false
  }

  try {
    const visibleMethod = normalizeVisibleMethod(context.paymentType) || context.paymentType
    const payload = buildCreateOrderPayload({
      amount: context.orderAmount,
      paymentType: visibleMethod,
      orderType: context.orderType,
      planId: context.planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: false,
      isWechatBrowser: false,
    })
    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const stripeMethod = visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType: context.orderType,
      isMobile: false,
      isWechatBrowser: false,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
    })

    if (decision.kind !== 'qr_waiting' || !decision.paymentState.qrCode) {
      return false
    }

    errorMessage.value = ''
    errorHintMessage.value = ''
    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)
    appStore.showWarning(t('payment.errors.mobilePaymentFallbackToQr'))
    return true
  } catch {
    return false
  }
}

function applyScenarioError(err: unknown, paymentMethod: string): boolean {
  const descriptor = describePaymentScenarioError(err, {
    paymentMethod,
    isMobile: isMobileDevice(),
    isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
  })
  if (!descriptor) {
    errorMessage.value = ''
    errorHintMessage.value = ''
    return false
  }
  errorMessage.value = t(descriptor.messageKey)
  errorHintMessage.value = descriptor.hintKey ? t(descriptor.hintKey) : ''
  appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  return true
}

async function resumeWechatPaymentFromQuery() {
  const resume = parseWechatResumeRoute(route.query, checkout.value.plans, validAmount.value)
  if (!resume) {
    return
  }

  selectedMethod.value = resume.paymentType
  if (resume.orderType === 'balance' && resume.orderAmount > 0) {
    amount.value = resume.orderAmount
  }
  if (resume.orderType === 'subscription' && resume.planId) {
    selectedPlan.value = checkout.value.plans.find(plan => plan.id === resume.planId) ?? null
  }

  await router.replace({ path: route.path, query: stripWechatResumeQuery(route.query) })

  if (resume.wechatResumeToken) {
    await createOrder(0, resume.orderType, resume.planId, {
      wechatResumeToken: resume.wechatResumeToken,
      paymentType: resume.paymentType,
      isResume: true,
    })
    return
  }

  if (resume.orderAmount > 0 && resume.openid) {
    await createOrder(resume.orderAmount, resume.orderType, resume.planId, {
      openid: resume.openid,
      paymentType: resume.paymentType,
      isResume: true,
    })
  }
}

onMounted(async () => {
  try {
    const res = await paymentAPI.getCheckoutInfo()
    checkout.value = res.data
    if (enabledMethods.value.length) {
      const sorted = [...enabledMethods.value].sort((a, b) => paymentMethodOrder(a) - paymentMethodOrder(b))
      selectedMethod.value = sorted[0]
    }
    if (typeof window !== 'undefined') {
      if (hasWechatResumeQuery(route.query)) {
        removeRecoverySnapshot()
      }
      const routeResumeToken = typeof route.query.resume_token === 'string'
        ? route.query.resume_token
        : typeof route.query.wechat_resume_token === 'string'
          ? route.query.wechat_resume_token
          : undefined
      const restored = readPaymentRecoverySnapshot(
        window.localStorage.getItem(PAYMENT_RECOVERY_STORAGE_KEY),
        { resumeToken: routeResumeToken },
      )
      if (restored) {
        paymentState.value = restored
        paymentPhase.value = 'paying'
        const restoredMethod = normalizeVisibleMethod(restored.paymentType)
          || (visibleMethods.value[restored.paymentType] ? restored.paymentType : '')
        if (restoredMethod) {
          selectedMethod.value = restoredMethod
        }
      } else {
        removeRecoverySnapshot()
      }
    }
    await resumeWechatPaymentFromQuery()
    // balance_disabled → the tabs watcher above moves activeTab to the subscription tab (when enabled).
    // Handle renewal navigation: ?tab=subscription&group=123 (ignored when subscriptions are disabled)
    if (route.query.tab === 'subscription' && subscriptionEnabled.value) {
      activeTab.value = 'subscription'
      if (route.query.group) {
        const groupId = Number(route.query.group)
        const groupPlans = checkout.value.plans.filter(p => p.group_id === groupId)
        if (groupPlans.length === 1) {
          selectedPlan.value = groupPlans[0]
        } else if (groupPlans.length > 1) {
          renewGroupId.value = groupId
          showRenewalModal.value = true
        }
      }
    }
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { loading.value = false }
  // Fetch active subscriptions (uses cache, non-blocking); skipped when the subscription feature is off
  if (subscriptionEnabled.value) {
    subscriptionStore.fetchActiveSubscriptions().catch(() => {})
  }
})
</script>

<style scoped>
.recharge-workspace {
  display: grid;
  min-width: 0;
  align-items: start;
  grid-template-columns: minmax(0, 1fr);
  gap: 1.5rem;
}

.recharge-fields {
  min-width: 0;
}

.recharge-summary {
  min-width: 0;
  overflow-wrap: anywhere;
}

.recharge-summary .tabular-nums {
  text-align: right;
}

.recharge-action button {
  min-height: 2.85rem;
  overflow-wrap: anywhere;
}

@media (min-width: 1024px) {
  .recharge-workspace {
    grid-template-columns: minmax(0, 1fr) 23rem;
    column-gap: 1.75rem;
  }
}
</style>
