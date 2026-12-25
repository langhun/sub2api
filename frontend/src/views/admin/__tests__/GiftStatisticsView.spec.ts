import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'

import GiftStatisticsView from '../GiftStatisticsView.vue'

const {
  getGiftStatistics,
  getUserGiftStatistics,
  reverseRechargeGift,
  showSuccess,
  showError,
} = vi.hoisted(() => ({
  getGiftStatistics: vi.fn(),
  getUserGiftStatistics: vi.fn(),
  reverseRechargeGift: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin/giftStatistics', () => ({
  getGiftStatistics,
  getUserGiftStatistics,
  reverseRechargeGift,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showError,
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      locale: { value: 'zh-CN' },
      t: (key: string, params?: Record<string, unknown>) =>
        params && Object.keys(params).length ? `${key}:${JSON.stringify(params)}` : key,
    }),
  }
})

function sampleReport(overrides: Record<string, unknown> = {}) {
  return {
    totals: {
      granted: '452.98',
      recovered: '15',
      net: '437.98',
      users: 5,
    },
    sources: {
      normal: '4.95',
      luck: '160.03',
      online: '233',
      admin: '55',
    },
    luck_loss: '-14.5',
    users: [
      {
        id: 1048,
        username: '星河',
        email: 'xinghe@example.test',
        deleted: false,
        granted: '196.24',
        recovered: '10',
        net: '186.24',
      },
      {
        id: 1072,
        username: '',
        email: '',
        deleted: true,
        granted: '20',
        recovered: '5',
        net: '15',
      },
    ],
    user_count: 2,
    coverage: {
      normal_from: '2026-07-28',
      luck_from: '2026-07-28',
      online_from: '2026-08-13',
      admin_from: '2026-12-10',
      disputed_orders: 0,
      unknown_refunds: 0,
    },
    ...overrides,
  }
}

function mountView() {
  return mount(GiftStatisticsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show" role="dialog"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>',
        },
        Pagination: { template: '<div data-test="pagination" />' },
        RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
        Icon: true,
      },
    },
  })
}

describe('admin GiftStatisticsView', () => {
  enableAutoUnmount(afterEach)

  beforeEach(() => {
    getGiftStatistics.mockReset().mockResolvedValue(sampleReport())
    getUserGiftStatistics.mockReset().mockResolvedValue({
      totals: {
        granted: '196.24',
        recovered: '10',
        net: '186.24',
        luck_loss: '-12',
      },
      items: [
        {
          reference: 'A-1001',
          original_id: 1001,
          occurred_at: '2026-12-12T02:00:00Z',
          source: 'admin',
          kind: 'grant',
          amount: '20',
          principal: '100',
          reversible: '20',
          notes: '线下充值到账',
        },
      ],
      count: 1,
    })
    reverseRechargeGift.mockReset().mockResolvedValue(undefined)
    showSuccess.mockReset()
    showError.mockReset()
  })

  it('renders summary metrics, source breakdown, users, and coverage info', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-glass-content]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="gift-kpi-grid"]').text()).toContain('$452.98')
    expect(wrapper.find('[data-testid="gift-kpi-grid"]').text()).toContain('$437.98')
    expect(wrapper.find('[data-testid="gift-sources-panel"]').text()).toContain('$233.00')
    expect(wrapper.find('[data-testid="gift-users-panel"]').text()).toContain('星河')
    expect(wrapper.find('[data-testid="gift-users-panel"]').text()).toContain('admin.giftStatistics.deletedUser')
    expect(wrapper.find('[data-testid="gift-coverage-banner"]').exists()).toBe(true)
  })

  it('filters by source row click and resets filters cleanly', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="gift-source-row-admin"]').trigger('click')
    await flushPromises()

    expect(getGiftStatistics).toHaveBeenLastCalledWith(
      expect.objectContaining({ source: 'admin', page: 1 }),
      expect.any(AbortSignal),
    )

    await wrapper.find('[data-test="gift-reset-filters"]').trigger('click')
    await flushPromises()

    expect(getGiftStatistics).toHaveBeenLastCalledWith(
      expect.objectContaining({ source: undefined, page: 1 }),
      expect.any(AbortSignal),
    )
  })

  it('validates invalid custom date ranges without requesting the API', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="gift-period-custom"]').trigger('click')
    await wrapper.find('[data-test="gift-custom-from"]').setValue('2026-12-20')
    await flushPromises()
    const callsBeforeInvalid = getGiftStatistics.mock.calls.length

    await wrapper.find('[data-test="gift-custom-to"]').setValue('2026-12-10')
    await flushPromises()

    expect(wrapper.find('[role="alert"]').text()).toContain('admin.giftStatistics.invalidRange')
    expect(getGiftStatistics.mock.calls.length).toBe(callsBeforeInvalid)
  })

  it('opens user detail drawer and submits admin recharge gift reversal', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-test="gift-user-detail-1048"]').trigger('click')
    await flushPromises()

    expect(getUserGiftStatistics).toHaveBeenCalledWith(
      1048,
      expect.objectContaining({ page: 1, page_size: 10 }),
      expect.any(AbortSignal),
    )
    expect(wrapper.text()).toContain('线下充值到账')

    await wrapper.find('[data-test="gift-reverse-A-1001"]').trigger('click')
    await flushPromises()

    await wrapper.find('#gift-reverse-amount').setValue('10')
    await wrapper.find('#gift-reverse-reason').setValue('重复发放冲正')
    await wrapper.find('#gift-reversal-form').trigger('submit')
    await flushPromises()

    expect(reverseRechargeGift).toHaveBeenCalledWith(1001, '10', '重复发放冲正', expect.any(String))
    expect(showSuccess).toHaveBeenCalledWith('common.success')
  })

  it('shows API error banner and retries on demand', async () => {
    getGiftStatistics.mockRejectedValueOnce(new Error('Service unavailable'))
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[role="alert"]').text()).toContain('Service unavailable')

    getGiftStatistics.mockResolvedValueOnce(sampleReport())
    await wrapper.find('[data-test="gift-retry"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="gift-kpi-grid"]').text()).toContain('$452.98')
  })
})
