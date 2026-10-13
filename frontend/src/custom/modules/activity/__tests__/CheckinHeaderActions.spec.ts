import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import CheckinHeaderActions from '../components/CheckinHeaderActions.vue'

const checkinStore = vi.hoisted(() => ({
  status: {
    enabled: true,
    luck_enabled: true,
    can_checkin: true,
    balance: 20,
    min_multiplier: 0.5,
    max_multiplier: 1.5,
  } as Record<string, unknown> | null,
  statusLoading: false,
  loading: false,
  actionError: null,
  enabled: true,
  normalEnabled: true,
  luckEnabled: true,
  canCheckin: true,
  checkedInToday: false,
  fetchStatus: vi.fn().mockResolvedValue(true),
  doCheckin: vi.fn(),
  doLuckCheckin: vi.fn(),
  clearActionError: vi.fn(),
}))

const appStore = vi.hoisted(() => ({
  contactInfo: '',
  docUrl: '',
  cachedPublicSettings: { custom_menu_items: [] } as Record<string, unknown>,
  fetchPublicSettings: vi.fn(),
  toggleMobileSidebar: vi.fn(),
  showSuccess: vi.fn(),
}))
const authStore = vi.hoisted(() => ({
  user: { id: 1, username: 'alice', email: 'alice@example.com', role: 'user', balance: 20, frozen_balance: 0 },
  isAdmin: false,
  isSimpleMode: false,
  logout: vi.fn(),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
  useOnboardingStore: () => ({ replay: vi.fn() }),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))
vi.mock('@/custom/modules/activity/stores/checkin', () => ({ useCheckinStore: () => checkinStore }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ name: 'Dashboard', params: {}, meta: {} }),
}))

const BaseDialogStub = defineComponent({
  props: { show: Boolean },
  template: '<section v-if="show"><slot /><footer><slot name="footer" /></footer></section>',
})
const CaptchaChallengeStub = defineComponent({
  setup(_, { expose }) {
    expose({ reset: vi.fn(), verifyAction: async () => ({ token: 'ticket', randstr: 'rand' }) })
    return {}
  },
  template: '<div />',
})

function mountActions() {
  return mount(CheckinHeaderActions, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })],
      stubs: {
        BaseDialog: BaseDialogStub,
        CaptchaChallenge: CaptchaChallengeStub,
        Icon: true,
      },
    },
  })
}

describe('CheckinHeaderActions', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    checkinStore.status = { enabled: true, luck_enabled: true, can_checkin: true, balance: 20, min_multiplier: 0.5, max_multiplier: 1.5 }
    checkinStore.enabled = true
    checkinStore.normalEnabled = true
    checkinStore.luckEnabled = true
    checkinStore.canCheckin = true
    checkinStore.checkedInToday = false
    checkinStore.loading = false
    checkinStore.actionError = null
    authStore.user.frozen_balance = 0
    appStore.cachedPublicSettings = { custom_menu_items: [] }
    appStore.fetchPublicSettings.mockImplementation(async () => appStore.cachedPublicSettings)
    checkinStore.doCheckin.mockImplementation(async () => {
      checkinStore.canCheckin = false
      checkinStore.checkedInToday = true
      return { reward_amount: 1 }
    })
    checkinStore.doLuckCheckin.mockImplementation(async () => {
      checkinStore.canCheckin = false
      checkinStore.checkedInToday = true
      return { reward_amount: 2, checkin_type: 'luck', multiplier: 1.5 }
    })
  })

  it('renders both header actions and opens the verification gate for normal check-in', async () => {
    const wrapper = mountActions()
    await flushPromises()

    expect(wrapper.find('[data-testid="header-normal-checkin"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="header-luck-checkin"]').exists()).toBe(true)
    await wrapper.get('[data-testid="header-normal-checkin"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="normal-checkin-confirm"]').exists()).toBe(true)
    expect(checkinStore.doCheckin).not.toHaveBeenCalled()
    expect(appStore.fetchPublicSettings).toHaveBeenCalledWith(true)
  })

  it.each(['normal', 'luck'])('leaves disabled-provider %s rejection to the backend without showing success', async (kind) => {
    const submit = kind === 'normal' ? checkinStore.doCheckin : checkinStore.doLuckCheckin
    submit.mockResolvedValueOnce(null)
    const wrapper = mountActions()
    await wrapper.get(`[data-testid="header-${kind}-checkin"]`).trigger('click')
    await flushPromises()
    expect(wrapper.findComponent(CaptchaChallengeStub).exists()).toBe(false)
    const submitSelector = kind === 'luck' ? '[data-testid="luck-submit"]' : '[data-testid="normal-checkin-confirm"]'
    if (kind === 'luck') await wrapper.get('[data-testid="luck-bet-input"]').setValue('5')
    expect(wrapper.get(submitSelector).attributes('disabled')).toBeUndefined()
    await wrapper.get(submitSelector).trigger('click')
    await flushPromises()

    if (kind === 'luck') {
      expect(checkinStore.doLuckCheckin).toHaveBeenCalledTimes(1)
      expect(checkinStore.doLuckCheckin).toHaveBeenCalledWith(5, false, {})
      expect(checkinStore.doCheckin).not.toHaveBeenCalled()
    } else {
      expect(checkinStore.doCheckin).toHaveBeenCalledTimes(1)
      expect(checkinStore.doCheckin).toHaveBeenCalledWith({})
      expect(checkinStore.doLuckCheckin).not.toHaveBeenCalled()
    }
    expect(wrapper.find(submitSelector).exists()).toBe(true)
    expect(checkinStore.canCheckin).toBe(true)
    expect(appStore.showSuccess).not.toHaveBeenCalled()
  })

  it('opens verification instead of submitting when captcha is enabled', async () => {
    appStore.cachedPublicSettings = {
      custom_menu_items: [],
      turnstile_enabled: true,
      turnstile_site_key: 'site-key',
    }
    const wrapper = mountActions()

    await wrapper.get('[data-testid="header-normal-checkin"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="normal-checkin-confirm"]').exists()).toBe(true)
    expect(checkinStore.doCheckin).not.toHaveBeenCalled()
  })

  it('refreshes stale settings before deciding whether verification is required', async () => {
    appStore.cachedPublicSettings = { custom_menu_items: [], turnstile_enabled: false }
    appStore.fetchPublicSettings.mockImplementationOnce(async () => {
      appStore.cachedPublicSettings = {
        custom_menu_items: [],
        turnstile_enabled: true,
        turnstile_site_key: 'fresh-site-key',
      }
      return appStore.cachedPublicSettings
    })
    const wrapper = mountActions()

    await wrapper.get('[data-testid="header-normal-checkin"]').trigger('click')
    await flushPromises()

    expect(appStore.fetchPublicSettings).toHaveBeenCalledWith(true)
    expect(wrapper.find('[data-testid="normal-checkin-confirm"]').exists()).toBe(true)
    expect(checkinStore.doCheckin).not.toHaveBeenCalled()
  })

  it('hides header actions when check-in is disabled', () => {
    checkinStore.enabled = false
    const wrapper = mountActions()
    expect(wrapper.find('[data-testid="header-normal-checkin"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="header-luck-checkin"]').exists()).toBe(false)
  })

  it('does not submit normal check-in while verification is unavailable', async () => {
    appStore.cachedPublicSettings = { turnstile_enabled: true, turnstile_site_key: '' }
    const wrapper = mountActions()
    await wrapper.get('[data-testid="header-normal-checkin"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="normal-checkin-confirm"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="normal-checkin-confirm"]').attributes('disabled')).toBeDefined()
    expect(checkinStore.doCheckin).not.toHaveBeenCalled()
    expect(appStore.showSuccess).not.toHaveBeenCalled()
  })

  it.each(['normal', 'luck'])('submits verified %s check-in and shows the success toast', async (kind) => {
    appStore.cachedPublicSettings = { tencent_captcha_enabled: true, tencent_captcha_app_id: 'app-id' }
    const wrapper = mountActions()
    await wrapper.get(`[data-testid="header-${kind}-checkin"]`).trigger('click')
    await flushPromises()
    const proof = { tencent_captcha_ticket: 'ticket', tencent_captcha_randstr: 'rand' }
    if (kind === 'luck') {
      await wrapper.get('[data-testid="luck-bet-input"]').setValue('5')
      await wrapper.get('[data-testid="luck-submit"]').trigger('click')
      await flushPromises()
      expect(checkinStore.doLuckCheckin).toHaveBeenCalledWith(5, false, proof)
      expect(appStore.showSuccess).toHaveBeenCalledWith('checkin.success checkin.luckSuccess')
    } else {
      await wrapper.get('[data-testid="normal-checkin-confirm"]').trigger('click')
      await flushPromises()
      expect(checkinStore.doCheckin).toHaveBeenCalledWith(proof)
      expect(appStore.showSuccess).toHaveBeenCalledWith('checkin.success +$1.00')
    }
    wrapper.vm.$forceUpdate()
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-testid="header-normal-checkin"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="header-luck-checkin"]').exists()).toBe(false)
  })

})
