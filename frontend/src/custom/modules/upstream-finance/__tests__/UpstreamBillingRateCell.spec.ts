import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import type { Account } from '@/types'
import { upstreamFinanceLocaleMessages } from '../locales'
import RateCell from '../UpstreamBillingRateCell.vue'
import BalanceCell from '../UpstreamBalanceCell.vue'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))

function account(id: number): Account {
 return { id, name: 'upstream', type: 'apikey', platform: 'openai', updated_at: '2026-11-14T00:00:00Z' } as Account
}
function options(id: number) {
 return { props: { account: account(id), now: Date.now() }, global: { plugins: [
  createI18n({ legacy: false, locale: 'zh', missingWarn: false, fallbackWarn: false, messages: upstreamFinanceLocaleMessages })
 ] } }
}
const response = (id: number) => ({
 account_id: id, upstream: 'newapi', status: 'ok', amount: 12.5, multiplier_status: 'not_exposed',
 updated_at: '2026-11-14T00:00:00Z',
 newapi_rate: { status: 'observed', value: 0.08, source: '/api/log/token', group: 'vip', model: 'gpt-5', observed_at: '2026-11-13T23:00:00Z' }
})

describe('Overlay billing rate in the existing column', () => {
 afterEach(() => get.mockReset())

 it.each([403, 429, 502])('retains verified NewAPI identity after HTTP %i without displaying stale rates', async (status) => {
  const id = 1000 + status
  get.mockResolvedValue({ data: response(id) })
  const wrapper = mount(RateCell, options(id))
  const balance = mount(BalanceCell, options(id))
  await flushPromises()
  get.mockResolvedValue({ data: { account_id: id, upstream: 'unknown', status: 'failed', message: `upstream returned HTTP ${status}` } })
  await wrapper.get('button').trigger('click')
  await flushPromises()
  expect(wrapper.get('[data-testid="newapi-rate-value"]').text()).toContain('无法确认')
  expect(wrapper.text()).not.toContain('0.08x')
  expect(balance.get('[data-testid="upstream-balance-value"]').attributes('title')).toContain(`HTTP ${status}`)
  await wrapper.get('button').trigger('click')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(`/custom/admin/upstream-finance/accounts/${id}/balance`, { params: { refresh: '1' } })
  expect(wrapper.emitted('probe')).toBeUndefined()
  wrapper.unmount()
  balance.unmount()
 })

 it('shares balance requests and labels observed rates as historical, never current', async () => {
  get.mockResolvedValue({ data: response(101) })
  const rate = mount(RateCell, options(101))
  const balance = mount(BalanceCell, options(101))
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(1)
  expect(rate.text()).toContain('0.08x')
  expect(rate.text()).toContain('最近实扣')
  expect(rate.get('[data-testid="newapi-rate-value"]').attributes('title')).toContain('不能确认当前倍率')
  expect(rate.get('[data-testid="newapi-rate-value"]').attributes('title')).toContain('vip')
  expect(balance.text()).toContain('12.5')
  expect(balance.text()).not.toContain('0.08x')
  get.mockResolvedValue({ data: { ...response(101), amount: 10, newapi_rate: { status: 'unavailable', reason: 'no_consumption' } } })
  await rate.get('button').trigger('click')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith('/custom/admin/upstream-finance/accounts/101/balance', { params: { refresh: '1' } })
  expect(rate.text()).toContain('无法确认')
  expect(balance.text()).toContain('10')
  expect(rate.emitted('probe')).toBeUndefined()
  rate.unmount(); balance.unmount()
 })

 it('keeps the original Sub2API control and forwards its probe event', async () => {
  get.mockResolvedValue({ data: { ...response(102), upstream: 'sub2api', newapi_rate: undefined } })
  const wrapper = mount(RateCell, options(102))
  await flushPromises()
  expect(wrapper.find('[data-testid="newapi-rate-value"]').exists()).toBe(false)
  await wrapper.get('[data-testid="upstream-billing-probe"]').trigger('click')
  expect(wrapper.emitted('probe')).toHaveLength(1)
  wrapper.unmount()
 })

 it('shows zero as an observed free rate, and hides the feature for OAuth and shadow accounts', async () => {
  get.mockResolvedValue({ data: { ...response(103), newapi_rate: { ...response(103).newapi_rate, value: 0 } } })
  const wrapper = mount(RateCell, options(103))
  await flushPromises()
  expect(wrapper.text()).toContain('0.0x')
  await wrapper.setProps({ account: { ...account(104), type: 'oauth' } })
  await flushPromises()
  expect(wrapper.find('[data-testid="newapi-rate-value"]').exists()).toBe(false)
  await wrapper.setProps({ account: { ...account(105), parent_account_id: 103 } })
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(1)
  wrapper.unmount()
 })

 it('clears data when account identity changes and reports refresh errors without stale success', async () => {
  get.mockResolvedValue({ data: response(106) })
  const wrapper = mount(RateCell, options(106))
  await flushPromises()
  get.mockRejectedValue(new Error('secret must not be rendered'))
  await wrapper.get('button').trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain('无法确认')
  expect(wrapper.text()).not.toContain('0.08x')
  expect(wrapper.html()).not.toContain('secret')
  get.mockResolvedValue({ data: { ...response(107), newapi_rate: { status: 'unavailable', reason: 'access_denied' } } })
  await wrapper.setProps({ account: account(107) })
  await flushPromises()
  expect(wrapper.get('[data-testid="newapi-rate-value"]').attributes('title')).toContain('未授权')
  expect(wrapper.text()).not.toContain('0.08x')
  wrapper.unmount()
 })
})
