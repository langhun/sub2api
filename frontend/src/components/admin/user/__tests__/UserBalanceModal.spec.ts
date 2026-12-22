import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import UserBalanceModal from '../UserBalanceModal.vue'
import type { AdminUser } from '@/types'
const mocks = vi.hoisted(() => ({ updateBalance: vi.fn(), showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { users: mocks } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => mocks }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
beforeEach(() => { vi.clearAllMocks(); vi.spyOn(console, 'error').mockImplementation(() => {}) })
afterEach(() => vi.restoreAllMocks())
describe('balance operation error feedback', () => {
  it.each([
    [{ message: 'User balance changed; retry' }, 'User balance changed; retry'],
    [{ response: { data: { detail: 'Legacy detail' } } }, 'Legacy detail'],
    [{}, 'common.error'],
  ])('shows the available API error and keeps the dialog open', async (error, message) => {
    mocks.updateBalance.mockRejectedValueOnce(error)
    const w = mount(UserBalanceModal, { props: { show: true, operation: 'add', user: { id: 1, email: 'a@example.com', balance: 5 } as AdminUser },
      global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } } } })
    await w.get('input[type="number"]').setValue('1')
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.showError).toHaveBeenCalledWith(message)
    expect(w.emitted('success')).toBeUndefined(); expect(w.emitted('close')).toBeUndefined()
    expect(w.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })
})

describe('admin recharge gifts', () => {
  const user = { id: 1, email: 'a@example.com', balance: 38.50 } as AdminUser
  const stubs = { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } }

  it('previews and sends the principal and gift separately, with a stable retry key', async () => {
    mocks.updateBalance.mockRejectedValueOnce(new Error('Interrupted')).mockResolvedValueOnce(user)
    const wrapper = mount(UserBalanceModal, { props: { show: true, operation: 'add', user }, global: { stubs } })
    await wrapper.get('#balance-amount').setValue('100')
    await wrapper.get('#balance-gift').setValue('20')
    expect(wrapper.text()).toContain('$120.00')
    expect(wrapper.text()).toContain('$158.50')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.updateBalance).toHaveBeenCalledTimes(2)
    expect(mocks.updateBalance).toHaveBeenNthCalledWith(1, 1, '100', 'add', '', { bonusAmount: '20', requestKey: expect.any(String) })
    expect(mocks.updateBalance.mock.calls[1]).toEqual(mocks.updateBalance.mock.calls[0])
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('rejects a negative gift and treats a blank gift as zero', async () => {
    mocks.updateBalance.mockResolvedValueOnce(user)
    const wrapper = mount(UserBalanceModal, { props: { show: true, operation: 'add', user }, global: { stubs } })
    await wrapper.get('#balance-amount').setValue('100')
    await wrapper.get('#balance-gift').setValue('-20')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('form').trigger('submit')
    expect(mocks.updateBalance).not.toHaveBeenCalled()
    await wrapper.get('#balance-gift').setValue('')
    expect(wrapper.text()).toContain('$100.00')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.updateBalance).toHaveBeenCalledWith(1, '100', 'add', '', { bonusAmount: '0', requestKey: expect.any(String) })
  })
})
