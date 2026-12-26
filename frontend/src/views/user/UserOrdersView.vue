<template>
  <AppLayout>
    <div class="w-full min-w-0 space-y-4" data-glass-content>
      <!-- Filters -->
      <div class="card p-3.5 sm:p-4">
        <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
          <div class="w-full sm:w-40">
            <Select v-model="currentFilter" :options="statusFilters" @change="handleStatusFilterChange" />
          </div>
          <div class="flex flex-wrap items-center gap-2 sm:justify-end">
            <button class="btn btn-secondary btn-sm sm:btn-md" type="button" @click="invoiceRecordsOpen = true">
              <Icon name="document" size="sm" />
              <span>{{ t('invoices.recordsTitle') }}</span>
            </button>
            <button
              class="btn btn-primary btn-sm sm:btn-md"
              :class="showInvoiceableOnly && !selectedInvoiceOrderIds.length ? 'ring-2 ring-primary-300 dark:ring-primary-700' : ''"
              type="button"
              :aria-pressed="showInvoiceableOnly"
              @click="handleInvoiceAction"
            >
              <Icon name="document" size="sm" />
              <span>{{ t('invoices.apply') }}</span>
            </button>
            <button @click="fetchOrders" :disabled="loading" class="btn btn-secondary btn-sm sm:btn-md" :title="t('common.refresh')">
              <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button class="btn btn-primary btn-sm sm:btn-md" @click="router.push('/purchase')">
              <Icon name="creditCard" size="sm" />
              {{ t('payment.result.backToRecharge') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Table -->
      <div class="card overflow-hidden">
        <OrderTable
          :orders="orders"
          :loading="loading"
          :show-order-id="false"
          :selectable="true"
          :selected-keys="selectedInvoiceOrderIds"
          :selection-disabled="isInvoiceSelectionDisabled"
          :selection-label="t('invoices.selectOrder')"
          @update:selected-keys="updateSelectedInvoiceOrderIds"
        >
          <template #actions="{ row }">
            <div class="flex flex-wrap items-center justify-end gap-2">
              <button v-if="canSelectInvoiceOrder(row)" type="button" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-primary-700 hover:bg-primary-50 dark:text-primary-300 dark:hover:bg-primary-900/20" @click="toggleInvoiceOrder(row)">
                <Icon name="document" size="sm" />
                <span>{{ selectedInvoiceOrderIds.includes(row.id) ? t('invoices.selected') : t('invoices.selectForInvoice') }}</span>
              </button>
              <button @click="openOrderDetail(row)" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-dark-600">
                <Icon name="eye" size="sm" />
                <span>{{ t('common.view') }}</span>
              </button>
              <button v-if="row.status === 'PENDING'" @click="handleCancel(row.id)" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-yellow-600 hover:bg-yellow-50 dark:text-yellow-400 dark:hover:bg-yellow-900/20">
                <Icon name="x" size="sm" />
                <span>{{ t('payment.orders.cancel') }}</span>
              </button>
              <button v-if="canRequestRefund(row)" @click="openRefundDialog(row)" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-purple-600 hover:bg-purple-50 dark:text-purple-400 dark:hover:bg-purple-900/20">
                <Icon name="dollar" size="sm" />
                <span>{{ t('payment.orders.requestRefund') }}</span>
              </button>
            </div>
          </template>
        </OrderTable>
      </div>

      <!-- Pagination -->
      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </div>

    <!-- Cancel Confirm Dialog -->
    <BaseDialog :show="!!cancelTargetId" :title="t('payment.orders.cancel')" width="narrow" @close="cancelTargetId = null">
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('payment.confirmCancel') }}</p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="cancelTargetId = null">{{ t('common.cancel') }}</button>
          <button class="btn btn-danger" :disabled="actionLoading" @click="confirmCancel">{{ actionLoading ? t('common.processing') : t('payment.orders.cancel') }}</button>
        </div>
      </template>
    </BaseDialog>

    <!-- Refund Dialog -->
    <BaseDialog :show="!!refundTarget" :title="t('payment.orders.requestRefund')" @close="refundTarget = null">
      <div v-if="refundTarget" class="space-y-4">
        <div class="rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
          <div class="flex justify-between text-sm">
            <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.amount') }}</span>
            <span class="text-gray-900 dark:text-white">${{ refundTarget.amount.toFixed(2) }}</span>
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('payment.refundReason') }}</label>
          <textarea v-model="refundReason" rows="3" class="input mt-1 w-full" :placeholder="t('payment.refundReasonPlaceholder')" />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="refundTarget = null">{{ t('common.cancel') }}</button>
          <button class="btn btn-primary" :disabled="actionLoading || !refundReason.trim()" @click="confirmRefund">{{ actionLoading ? t('common.processing') : t('payment.orders.requestRefund') }}</button>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog :show="selectedOrder !== null" :title="t('payment.admin.orderDetail')" width="normal" @close="selectedOrder = null">
      <div v-if="selectedOrder" class="space-y-4">
        <div class="grid grid-cols-2 gap-3 text-sm">
          <div class="rounded-xl bg-gray-50/80 p-3 dark:bg-dark-900/50">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.orders.orderNo') }}</p>
            <p class="mt-1 break-all font-mono text-xs font-semibold text-gray-900 dark:text-white">{{ selectedOrder.out_trade_no }}</p>
          </div>
          <div class="rounded-xl bg-gray-50/80 p-3 dark:bg-dark-900/50">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.orders.status') }}</p>
            <div class="mt-1"><OrderStatusBadge :status="selectedOrder.status" /></div>
          </div>
          <div class="rounded-xl bg-gray-50/80 p-3 dark:bg-dark-900/50">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.orders.payAmount') }}</p>
            <p class="mt-1 text-base font-bold tabular-nums text-gray-900 dark:text-white">${{ selectedOrder.pay_amount.toFixed(2) }}</p>
          </div>
          <div class="rounded-xl bg-emerald-50/70 p-3 dark:bg-emerald-950/30">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('payment.orders.amount') }}</p>
            <p class="mt-1 text-base font-bold tabular-nums text-emerald-700 dark:text-emerald-300">${{ selectedOrder.amount.toFixed(2) }}</p>
          </div>
        </div>
        <component
          v-for="extension in customPaymentOrderDetailExtensions"
          :is="extension.component"
          :key="extension.id"
          :order-id="selectedOrder.id"
        />
      </div>
    </BaseDialog>

    <InvoiceApplyDialog :show="invoiceApplyOpen" :orders="selectedInvoiceOrders" @close="invoiceApplyOpen = false" @saved="handleInvoiceSaved" />
    <InvoiceRecordsDialog :show="invoiceRecordsOpen" @close="invoiceRecordsOpen = false" />
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { paymentAPI } from '@/api/payment'
import { invoiceAPI } from '@/custom/modules/xznoauth-invoice/api'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { PaymentOrder } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import OrderTable from '@/components/payment/OrderTable.vue'
import { customPaymentOrderDetailExtensions } from '@/custom/registry'
import InvoiceApplyDialog from '@/custom/modules/xznoauth-invoice/InvoiceApplyDialog.vue'
import InvoiceRecordsDialog from '@/custom/modules/xznoauth-invoice/InvoiceRecordsDialog.vue'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const loading = ref(false)
const actionLoading = ref(false)
const orders = ref<PaymentOrder[]>([])
const refundEligibleProviders = ref<Set<string>>(new Set())
const currentFilter = ref('')
const showInvoiceableOnly = ref(false)
const invoiceableOrderNos = ref(new Set<string>())
const invoiceableOrders = ref<PaymentOrder[]>([])
const cancelTargetId = ref<number | null>(null)
const refundTarget = ref<PaymentOrder | null>(null)
const refundReason = ref('')
const selectedOrder = ref<PaymentOrder | null>(null)
const selectedInvoiceOrderIds = ref<number[]>([])
const selectedInvoiceOrdersById = ref(new Map<number, PaymentOrder>())
const invoiceApplyOpen = ref(false)
const invoiceRecordsOpen = ref(false)
const pagination = reactive({ page: 1, page_size: 20, total: 0 })

const selectedInvoiceOrders = computed(() => [...selectedInvoiceOrdersById.value.values()].filter(order => order.status === 'COMPLETED'))

const statusFilters = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
])

async function fetchOrders() {
  loading.value = true
  try {
    if (showInvoiceableOnly.value) {
      await fetchInvoiceableOrders()
      return
    }
    const res = await paymentAPI.getMyOrders({
      page: pagination.page,
      page_size: pagination.page_size,
      status: currentFilter.value || undefined,
    })
    const fetchedOrders = res.data.items || []
    orders.value = fetchedOrders
    pagination.total = res.data.total || 0
    invoiceableOrderNos.value = new Set()
    invoiceableOrders.value = []
  } catch (err: unknown) {
    orders.value = []
    invoiceableOrderNos.value = new Set()
    invoiceableOrders.value = []
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

async function fetchInvoiceableOrders() {
  const fetchedOrders: PaymentOrder[] = []
  const scanPageSize = 1000
  let page = 1

  while (true) {
    const res = await paymentAPI.getMyOrders({ page, page_size: scanPageSize, status: 'COMPLETED' })
    const pageItems = res.data.items || []
    fetchedOrders.push(...pageItems)
    const pages = res.data.pages || Math.ceil((res.data.total || 0) / scanPageSize)
    if (!pageItems.length || page >= pages || pageItems.length < scanPageSize) break
    page += 1
  }

  const orderNos = fetchedOrders.map(order => order.out_trade_no).filter(Boolean)
  const eligible = orderNos.length ? await invoiceAPI.listEligibleOrderNos(orderNos) : { data: { orderNos: [] } }
  invoiceableOrderNos.value = new Set(eligible.data.orderNos || [])
  invoiceableOrders.value = fetchedOrders.filter(order => invoiceableOrderNos.value.has(order.out_trade_no))
  pagination.total = invoiceableOrders.value.length
  applyInvoiceablePage()
}

function applyInvoiceablePage() {
  const start = (pagination.page - 1) * pagination.page_size
  orders.value = invoiceableOrders.value.slice(start, start + pagination.page_size)
}

function canSelectInvoiceOrder(order: PaymentOrder) {
  return order.status === 'COMPLETED' && showInvoiceableOnly.value && invoiceableOrderNos.value.has(order.out_trade_no)
}

function isInvoiceSelectionDisabled(order: PaymentOrder) { return !canSelectInvoiceOrder(order) }

function updateSelectedInvoiceOrderIds(keys: Array<string | number>) {
  const ids = keys.map(Number)
  const next = new Map(selectedInvoiceOrdersById.value)
  for (const id of next.keys()) {
    if (!ids.includes(id)) next.delete(id)
  }
  for (const order of orders.value) {
    if (ids.includes(order.id) && canSelectInvoiceOrder(order)) next.set(order.id, order)
  }
  selectedInvoiceOrderIds.value = ids
  selectedInvoiceOrdersById.value = next
}

function toggleInvoiceOrder(order: PaymentOrder) {
  if (!canSelectInvoiceOrder(order)) return
  updateSelectedInvoiceOrderIds(selectedInvoiceOrderIds.value.includes(order.id)
    ? selectedInvoiceOrderIds.value.filter(id => id !== order.id)
    : [...selectedInvoiceOrderIds.value, order.id])
}

function openInvoiceApply() {
  if (!selectedInvoiceOrders.value.length) {
    appStore.showError(t('invoices.errors.selectCompleted'))
    return
  }
  invoiceApplyOpen.value = true
}

function clearInvoiceSelection() {
  selectedInvoiceOrderIds.value = []
  selectedInvoiceOrdersById.value = new Map()
}

function handleInvoiceAction() {
  if (selectedInvoiceOrderIds.value.length) {
    openInvoiceApply()
    return
  }
  showInvoiceableOnly.value = !showInvoiceableOnly.value
  currentFilter.value = showInvoiceableOnly.value ? 'COMPLETED' : ''
  pagination.page = 1
  clearInvoiceSelection()
  if (!showInvoiceableOnly.value) invoiceableOrderNos.value = new Set()
  if (!showInvoiceableOnly.value) invoiceableOrders.value = []
  void fetchOrders()
}

function handleInvoiceSaved() {
  invoiceApplyOpen.value = false
  selectedInvoiceOrderIds.value = []
  selectedInvoiceOrdersById.value = new Map()
  invoiceRecordsOpen.value = true
  void fetchOrders()
}

function handlePageChange(page: number) {
  pagination.page = page
  if (showInvoiceableOnly.value) {
    applyInvoiceablePage()
    return
  }
  void fetchOrders()
}
function handlePageSizeChange(size: number) { pagination.page_size = size; pagination.page = 1; fetchOrders() }
function handleStatusFilterChange() {
  showInvoiceableOnly.value = false
  clearInvoiceSelection()
  handlePageChange(1)
}

function handleCancel(orderId: number) { cancelTargetId.value = orderId }
function openOrderDetail(order: PaymentOrder) { selectedOrder.value = order }

async function confirmCancel() {
  if (!cancelTargetId.value) return
  actionLoading.value = true
  try {
    await paymentAPI.cancelOrder(cancelTargetId.value)
    appStore.showSuccess(t('common.success'))
    cancelTargetId.value = null
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function openRefundDialog(order: PaymentOrder) { refundTarget.value = order; refundReason.value = '' }

async function confirmRefund() {
  if (!refundTarget.value || !refundReason.value.trim()) return
  actionLoading.value = true
  try {
    await paymentAPI.requestRefund(refundTarget.value.id, { reason: refundReason.value.trim() })
    appStore.showSuccess(t('common.success'))
    refundTarget.value = null
    refundReason.value = ''
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function canRequestRefund(order: PaymentOrder): boolean {
  if (order.status !== 'COMPLETED') return false
  if (!order.provider_instance_id) return false
  return refundEligibleProviders.value.has(order.provider_instance_id)
}

async function loadRefundEligibility() {
  try {
    const res = await paymentAPI.getRefundEligibleProviders()
    refundEligibleProviders.value = new Set(res.data.provider_instance_ids || [])
  } catch { /* ignore — default to hiding refund button */ }
}

onMounted(() => { fetchOrders(); loadRefundEligibility() })
</script>
