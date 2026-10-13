import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent } from 'vue'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import NormalCheckinDialog from '../components/NormalCheckinDialog.vue'
import LuckyCheckinDialog from '../components/LuckyCheckinDialog.vue'
import { useCheckinStore } from '../stores/checkin'

const api = vi.hoisted(() => ({ checkin: vi.fn(), luckCheckin: vi.fn() }))
const appStore = vi.hoisted(() => ({
  cachedPublicSettings: { turnstile_enabled: false, tencent_captcha_enabled: false, aliyun_captcha_enabled: false },
  fetchPublicSettings: vi.fn(),
}))
vi.mock('@/custom/modules/activity/api/checkin', () => ({ checkinAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))

const BaseDialogStub = defineComponent({
  props: { show: Boolean },
  template: '<section v-if="show"><slot /><footer><slot name="footer" /></footer></section>',
})

describe('disabled check-in captcha compatibility', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.resetAllMocks()
    appStore.fetchPublicSettings.mockResolvedValue(appStore.cachedPublicSettings)
  })

  it.each(['normal', 'luck'])('keeps %s state unchanged and shows the backend rejection', async (kind) => {
    const store = useCheckinStore()
    store.status = {
      enabled: true, luck_enabled: true, blindbox_enabled: false, can_checkin: true,
      streak_days: 3, today_reward: null, min_reward: 1, max_reward: 5,
      min_multiplier: 0.1, max_multiplier: 1.7, balance: 10,
    }
    const initialStatus = { ...store.status }
    const rejection = new Error('turnstile not configured')
    api.checkin.mockRejectedValue(rejection)
    api.luckCheckin.mockRejectedValue(rejection)
    const wrapper = mount(kind === 'normal' ? NormalCheckinDialog : LuckyCheckinDialog, {
      props: { show: true },
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })],
        stubs: { BaseDialog: BaseDialogStub, CaptchaChallenge: true },
      },
    })
    await flushPromises()
    expect(wrapper.get('[data-testid="checkin-captcha-gate"]').text()).toBe('')
    expect(wrapper.find('captcha-challenge-stub').exists()).toBe(false)
    if (kind === 'luck') await wrapper.get('[data-testid="luck-bet-input"]').setValue('2')
    const button = wrapper.get(kind === 'normal' ? '[data-testid="normal-checkin-confirm"]' : '[data-testid="luck-submit"]')
    expect(button.attributes('disabled')).toBeUndefined()
    await button.trigger('click')
    await flushPromises()

    if (kind === 'normal') {
      expect(api.checkin).toHaveBeenCalledTimes(1)
      expect(api.checkin).toHaveBeenCalledWith({})
      expect(api.luckCheckin).not.toHaveBeenCalled()
    } else {
      expect(api.luckCheckin).toHaveBeenCalledTimes(1)
      expect(api.luckCheckin).toHaveBeenCalledWith(2, false, {})
      expect(api.checkin).not.toHaveBeenCalled()
    }
    expect(wrapper.get('[role="alert"]').text()).toBe('turnstile not configured')
    expect(store.status).toEqual(initialStatus)
    expect(store.checkinResult).toBeNull()
    expect(store.blindboxResult).toBeNull()
    expect(store.loading).toBe(false)
    expect(wrapper.emitted('success')).toBeUndefined()
    expect(wrapper.emitted('close')).toBeUndefined()
    wrapper.unmount()
  })
})
