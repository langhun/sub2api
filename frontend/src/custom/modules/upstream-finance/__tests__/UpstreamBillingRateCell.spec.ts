import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { Account } from '@/types'
import { upstreamFinanceLocaleMessages } from '../locales'
import RateCell from '../UpstreamBillingRateCell.vue'
import BalanceCell from '../UpstreamBalanceCell.vue'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))

function options(id: number, overrides: Partial<Account> = {}) {
  const account = {
    id, name: 'upstream', type: 'apikey', platform: 'openai',
    updated_at: '2026-11-14T00:00:00Z', ...overrides
  } as Account
  return {
    props: { account, now: Date.now() },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh', missingWarn: false, fallbackWarn: false, messages: upstreamFinanceLocaleMessages })]
    }
  }
}

describe('Upstream finance account cells', () => {
  afterEach(() => get.mockReset())

  it('reads pending balances again without requesting a force refresh', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    get.mockResolvedValueOnce({ data: { items: [{ account_id: 120, upstream: 'unknown', status: 'pending' }] } })
      .mockResolvedValueOnce({ data: { items: [{ account_id: 120, upstream: 'sub2api', status: 'ok', amount: 20 }] } })
    const wallet = mount(BalanceCell, options(120))
    try {
      await flushPromises()
      expect(wallet.get('[data-testid="upstream-balance-value"]').text()).toBe('读取中…')
      await vi.advanceTimersByTimeAsync(2_000)
      await flushPromises()
      expect(get).toHaveBeenCalledTimes(2)
      expect(get).toHaveBeenLastCalledWith('/custom/admin/upstream-finance/balances', { params: { account_ids: '120' } })
      expect(wallet.get('[data-testid="upstream-balance-value"]').text()).toBe('20')
    } finally {
      wallet.unmount()
      vi.useRealTimers()
    }
  })

  it('updates all rows for the refreshed wallet and keeps other wallets unchanged', async () => {
    const previous = { upstream: 'sub2api', status: 'ok', amount: 12, updated_at: '2026-12-07T01:00:00Z' }
    get.mockResolvedValueOnce({ data: { items: [
      { ...previous, account_id: 121, wallet_id: 'shared' },
      { ...previous, account_id: 122, wallet_id: 'shared' },
      { ...previous, account_id: 123, wallet_id: 'other' }
    ] } }).mockResolvedValueOnce({ data: {
      ...previous, account_id: 121, wallet_id: 'shared', amount: 18, updated_at: '2026-12-07T01:05:00Z'
    } })
    const first = mount(BalanceCell, options(121))
    const duplicate = mount(BalanceCell, options(122))
    const other = mount(BalanceCell, options(123))
    try {
      await flushPromises()
      await first.get('button').trigger('click')
      await flushPromises()
      expect(first.get('[data-testid="upstream-balance-value"]').text()).toBe('18')
      expect(duplicate.get('[data-testid="upstream-balance-value"]').text()).toBe('18')
      expect(other.get('[data-testid="upstream-balance-value"]').text()).toBe('12')
      expect(get).toHaveBeenCalledTimes(2)
      expect(duplicate.get('[data-testid="upstream-balance-value"]').attributes('title')).toContain('上次读取时间')
    } finally {
      first.unmount()
      duplicate.unmount()
      other.unmount()
    }
  })

  it('batches mounted accounts, preserves wallet zero, and only reads logs on demand', async () => {
    get.mockResolvedValueOnce({ data: { items: [
      { account_id: 101, upstream: 'newapi', status: 'ok', amount: 0, currency_symbol: '$' },
      { account_id: 102, upstream: 'newapi', status: 'unavailable', key_quota: 20, display_type: 'TOKENS' }
    ] } })
    const rate = mount(RateCell, options(101))
    const wallet = mount(BalanceCell, options(101))
    const limited = mount(BalanceCell, options(102))
    await flushPromises()
    expect(get).toHaveBeenCalledTimes(1)
    expect(get).toHaveBeenCalledWith('/custom/admin/upstream-finance/balances', { params: { account_ids: '101,102' } })
    expect(wallet.get('[data-testid="upstream-balance-value"]').text()).toBe('$0')
    expect(limited.get('[data-testid="upstream-balance-value"]').text()).toBe('Key 额度 20 额度单位')
    expect(limited.get('[data-testid="upstream-balance-value"]').attributes('title')).toContain('允许查询用户额度')
    expect(rate.text()).toContain('无法确认')

    get.mockResolvedValueOnce({ data: { status: 'observed', value: 0, group: 'vip' } })
    await rate.get('button').trigger('click')
    await flushPromises()
    expect(get).toHaveBeenLastCalledWith('/custom/admin/upstream-finance/accounts/101/rate', { params: { refresh: '1' } })
    expect(rate.text()).toContain('0.0x')
    expect(rate.text()).toContain('最近实扣')
    expect(rate.get('[data-testid="newapi-rate-value"]').attributes('title')).toContain('不能确认当前倍率')
    expect(wallet.get('[data-testid="upstream-balance-value"]').text()).toBe('$0')

    get.mockRejectedValueOnce(new Error('sensitive error body'))
    await rate.get('button').trigger('click')
    await flushPromises()
    expect(rate.text()).toContain('无法确认')
    expect(rate.text()).not.toContain('0.0x')
    expect(rate.html()).not.toContain('sensitive error body')

    get.mockResolvedValueOnce({ data: { account_id: 101, upstream: 'newapi', status: 'ok', amount: 15, currency_symbol: '$' } })
    await wallet.get('button').trigger('click')
    await flushPromises()
    expect(get).toHaveBeenLastCalledWith('/custom/admin/upstream-finance/accounts/101/balance', { params: { refresh: '1' } })
    expect(wallet.get('[data-testid="upstream-balance-value"]').text()).toBe('$15')
    rate.unmount()
    wallet.unmount()
    limited.unmount()
  })

  it('keeps the original Sub2API probe and skips OAuth and shadow balance lookups', async () => {
    get.mockResolvedValueOnce({ data: { items: [{ account_id: 103, upstream: 'sub2api', status: 'ok', amount: 12.5 }] } })
    const rate = mount(RateCell, options(103))
    const oauth = mount(BalanceCell, options(104, { type: 'oauth' }))
    const shadow = mount(BalanceCell, options(105, { parent_account_id: 103 }))
    await flushPromises()
    expect(get).toHaveBeenCalledTimes(1)
    expect(get).toHaveBeenCalledWith('/custom/admin/upstream-finance/balances', { params: { account_ids: '103' } })
    expect(rate.find('[data-testid="newapi-rate-value"]').exists()).toBe(false)
    expect(rate.find('[data-testid="newapi-rate-refresh"]').exists()).toBe(false)
    await rate.get('[data-testid="upstream-billing-probe"]').trigger('click')
    expect(rate.emitted('probe')).toHaveLength(1)
    rate.unmount()
    oauth.unmount()
    shadow.unmount()
  })

  it.each([
    { account_id: 109, upstream: 'unknown', status: 'failed', message: 'upstream returned HTTP 429' },
    { account_id: 109, upstream: 'sub2api', status: 'unavailable', message: 'upstream did not return a balance' }
  ])('reads NewAPI log history on demand when the wallet did not identify a provider', async (balance) => {
    get.mockResolvedValueOnce({ data: { items: [balance] } })
      .mockResolvedValueOnce({ data: { status: 'observed', value: 0.08, source: '/api/log/token' } })
      .mockResolvedValueOnce({ data: balance })
    const rate = mount(RateCell, options(109, { updated_at: balance.upstream }))
    const wallet = mount(BalanceCell, options(109, { updated_at: balance.upstream }))
    try {
      await flushPromises()
      expect(get).toHaveBeenCalledTimes(1)
      expect(rate.find('[data-testid="upstream-billing-probe"]').exists()).toBe(true)
      await rate.get('[data-testid="newapi-rate-refresh"]').trigger('click')
      await flushPromises()
      expect(get).toHaveBeenLastCalledWith('/custom/admin/upstream-finance/accounts/109/rate', { params: { refresh: '1' } })
      expect(rate.get('[data-testid="newapi-rate-value"]').text()).toContain('0.08x')
      expect(rate.text()).toContain('最近实扣')

      await wallet.get('[data-testid="upstream-balance-refresh"]').trigger('click')
      await flushPromises()
      expect(rate.get('[data-testid="newapi-rate-value"]').text()).toContain('0.08x')
    } finally {
      rate.unmount()
      wallet.unmount()
    }
  })

  it('keeps the native probe available when the manual NewAPI lookup cannot confirm a rate', async () => {
    get.mockRejectedValueOnce(new Error('wallet request failed'))
      .mockResolvedValueOnce({ data: { status: 'unavailable', reason: 'rate_limited', source: '/api/log/token' } })
    const rate = mount(RateCell, options(110))
    try {
      await flushPromises()
      expect(get).toHaveBeenCalledTimes(1)
      await rate.get('[data-testid="newapi-rate-refresh"]').trigger('click')
      await flushPromises()
      expect(rate.get('[data-testid="newapi-rate-value"]').text()).toContain('无法确认')
      expect(rate.get('[data-testid="newapi-rate-value"]').attributes('title')).toContain('限制查询频率')
      await rate.get('[data-testid="upstream-billing-probe"]').trigger('click')
      expect(rate.emitted('probe')).toHaveLength(1)
    } finally {
      rate.unmount()
    }
  })

  it('shares an in-flight manual rate refresh between duplicate list cells', async () => {
    let finish!: (response: unknown) => void
    get.mockResolvedValueOnce({ data: { items: [{ account_id: 107, upstream: 'newapi', status: 'ok' }] } })
      .mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const first = mount(RateCell, options(107))
    const second = mount(RateCell, options(107))
    await flushPromises()
    await first.get('button').trigger('click')
    await flushPromises()
    await second.get('button').trigger('click')
    expect(get).toHaveBeenCalledTimes(2) // one batched balance request and one rate request
    expect(get).toHaveBeenLastCalledWith('/custom/admin/upstream-finance/accounts/107/rate', { params: { refresh: '1' } })
    finish({ data: { status: 'observed', value: 0.08 } })
    await flushPromises()
    expect(first.text()).toContain('0.08x')
    expect(second.text()).toContain('0.08x')
    first.unmount()
    second.unmount()
  })

  it('reuses a completed observation after the rate cell remounts but keeps manual refresh explicit', async () => {
    get.mockResolvedValueOnce({ data: { items: [{ account_id: 108, upstream: 'newapi', status: 'ok' }] } })
      .mockResolvedValueOnce({ data: { status: 'observed', value: 0.08 } })
      .mockResolvedValueOnce({ data: { status: 'observed', value: 0.12 } })
    const first = mount(RateCell, options(108))
    await flushPromises()
    await first.get('button').trigger('click')
    await flushPromises()
    first.unmount()
    const remounted = mount(RateCell, options(108))
    await flushPromises()
    expect(remounted.text()).toContain('0.08x')
    expect(get).toHaveBeenCalledTimes(2)
    await remounted.get('button').trigger('click')
    await flushPromises()
    expect(get).toHaveBeenLastCalledWith('/custom/admin/upstream-finance/accounts/108/rate', { params: { refresh: '1' } })
    expect(remounted.text()).toContain('0.12x')
    remounted.unmount()
  })

  it('does not reuse an in-flight balance after the account version changes', async () => {
    let finishOld!: (response: unknown) => void
    get.mockImplementationOnce(() => new Promise(resolve => { finishOld = resolve }))
    get.mockResolvedValueOnce({ data: { items: [{ account_id: 106, upstream: 'newapi', status: 'ok', amount: 30 }] } })
    const wallet = mount(BalanceCell, options(106))
    await flushPromises()
    await wallet.setProps({ account: options(106, { updated_at: '2026-11-14T01:00:00Z' }).props.account })
    finishOld({ data: { items: [{ account_id: 106, upstream: 'newapi', status: 'ok', amount: 10 }] } })
    await flushPromises()
    expect(get).toHaveBeenCalledTimes(2)
    expect(wallet.get('[data-testid="upstream-balance-value"]').text()).toContain('30')
    wallet.unmount()
  })
})
