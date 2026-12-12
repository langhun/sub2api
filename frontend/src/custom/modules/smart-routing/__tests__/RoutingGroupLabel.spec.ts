import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import RoutingGroupLabel from '../RoutingGroupLabel.vue'

describe('RoutingGroupLabel', () => {
  it('uses the platform accent for the label and light platform badge classes for the rate', () => {
    const wrapper = mount(RoutingGroupLabel, {
      props: { label: 'OpenAI standard', platform: 'openai', rate: 1.25 }
    })

    expect(wrapper.get('.routing-group-label').attributes('style')).toContain('--routing-platform-accent: #22c55e')
    expect(wrapper.get('.routing-group-name').text()).toBe('OpenAI standard')
    expect(wrapper.get('.routing-group-rate').classes()).toEqual(expect.arrayContaining([
      'bg-green-500/10',
      'text-green-600',
      'dark:bg-green-500/10',
      'dark:text-green-300'
    ]))
    expect(wrapper.get('.routing-group-rate').text()).toBe('1.25x')
  })

  it('falls back to the shared accent and neutral badge for an unknown platform', () => {
    const wrapper = mount(RoutingGroupLabel, {
      props: { label: 'Unknown group', platform: 'future_platform' as never, rate: 2 }
    })

    expect(wrapper.get('.routing-group-label').attributes('style')).toContain('--routing-platform-accent: #14b8a6')
    expect(wrapper.get('.routing-group-rate').classes()).toEqual(expect.arrayContaining([
      'bg-slate-500/10',
      'text-slate-600'
    ]))
  })
})
