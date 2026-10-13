import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, fallback?: string) => fallback ?? key,
  }),
}))

describe('PaymentMethodSelector', () => {
  it('wraps large custom method collections without letting labels widen the selector', () => {
    const methods = Array.from({ length: 12 }, (_, index) => ({
      type: `custom_${index}`,
      display_name: `CUSTOM_PAYMENT_METHOD_${index}`,
      fee_rate: 0,
      available: true,
    }))

    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'custom_0',
        methods,
      },
    })

    const grid = wrapper.get('[data-testid="payment-method-grid"]')
    expect(grid.classes()).toContain('payment-method-grid')

    const buttons = wrapper.findAll('button')
    expect(buttons).toHaveLength(methods.length)
    expect(buttons.every(button => button.classes().includes('min-w-0'))).toBe(true)
    expect(buttons.every((button, index) => button.attributes('title') === methods[index].display_name)).toBe(true)
    expect(wrapper.findAll('[data-testid="payment-method-label"]').every(label => label.classes().includes('whitespace-normal'))).toBe(true)
    expect(wrapper.findAll('[data-testid="payment-method-label"]').every(label => label.classes().includes('break-words'))).toBe(true)
  })

  it('can hide the repeated field label when the parent section already provides one', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'wxpay',
        showLabel: false,
        methods: [{ type: 'wxpay', fee_rate: 0, available: true }],
      },
    })

    expect(wrapper.find('label').exists()).toBe(false)
    expect(wrapper.get('button').text()).toContain('wxpay')
  })

  it('shows the configured display name for custom EasyPay methods', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'ldc',
        methods: [{ type: 'ldc', display_name: 'LDC Pay', fee_rate: 0, available: true }],
      },
    })

    expect(wrapper.text()).toContain('LDC Pay')
    expect(wrapper.text()).not.toContain('ldc')
    expect(wrapper.text()).not.toContain('payment.methods.ldc')
  })

  it('uses the generic selected style for custom methods that contain built-in names', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'card_alipay',
        methods: [{ type: 'card_alipay', display_name: 'Card Pay', fee_rate: 0, available: true }],
      },
    })

    const button = wrapper.get('button')
    expect(button.classes()).toContain('border-primary-500')
    expect(button.classes()).not.toContain('border-[#02A9F1]')
  })

  it('keeps a method visible and explains its minimum amount when disabled', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'alipay',
        methods: [{
          type: 'minimum-limited',
          display_name: 'Limited Pay',
          fee_rate: 0,
          available: false,
          unavailable_reason: 'minimum',
          minimum_amount: 20,
          currency: 'CNY',
        }],
      },
    })

    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="payment-method-limit-hint"]').text()).toContain('¥20.00')
  })

  it('keeps limit information present across amount changes and prevents disabled selection', async () => {
    const method = { type: 'alipay', fee_rate: 0, available: false, minimum_amount: 20, maximum_amount: 500, unavailable_reason: 'minimum' as const }
    const wrapper = mount(PaymentMethodSelector, { props: { selected: 'alipay', methods: [method] } })
    const hints = wrapper.findAll('[data-testid="payment-method-limit-hint"]').map(hint => hint.text())
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('select')).toBeUndefined()
    expect(wrapper.get('button').attributes('aria-pressed')).toBe('false')
    await wrapper.setProps({ methods: [{ ...method, available: true, unavailable_reason: undefined }] })
    expect(wrapper.findAll('[data-testid="payment-method-limit-hint"]').map(hint => hint.text())).toEqual(hints)
    expect(wrapper.get('button').attributes('aria-pressed')).toBe('true')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('select')).toEqual([['alipay']])
  })

  it('reserves detail space in the default subscription selector', () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        selected: 'alipay',
        methods: [{ type: 'alipay', fee_rate: 0, available: true }],
      },
    })

    expect(wrapper.get('button').classes()).toContain('min-h-28')
    expect(wrapper.get('.payment-method-details').classes()).toContain('min-h-12')
    expect(wrapper.get('[data-testid="payment-method-grid"]').classes()).not.toContain('payment-method-grid-compact')
  })

  it('shows only the icon and name in compact mode while retaining availability', async () => {
    const wrapper = mount(PaymentMethodSelector, {
      props: {
        compact: true,
        selected: 'alipay',
        methods: [{ type: 'alipay', display_name: 'Alipay', fee_rate: 2.9, minimum_amount: 10, maximum_amount: 5000, available: false }],
      },
    })

    expect(wrapper.get('button').text()).toBe('Alipay')
    expect(wrapper.get('img').exists()).toBe(true)
    expect(wrapper.find('.payment-method-details').exists()).toBe(false)
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    expect(wrapper.get('button').classes()).toContain('payment-method-compact')
    expect(wrapper.get('[data-testid="payment-method-grid"]').classes()).toContain('payment-method-grid-compact')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('select')).toBeUndefined()

    await wrapper.setProps({ methods: [{ type: 'alipay', display_name: 'Alipay', fee_rate: 2.9, available: true }] })
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('select')).toEqual([['alipay']])
  })
})
