import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import CheckinView from '@/custom/modules/activity/views/CheckinView.vue'

const api = vi.hoisted(() => ({
  getBlindboxRecords: vi.fn(),
  getCheckinCalendar: vi.fn(),
}))

const appStore = vi.hoisted(() => ({
  cachedPublicSettings: { checkin_blindbox_enabled: false } as Record<string, unknown>,
  fetchPublicSettings: vi.fn(),
  showSuccess: vi.fn(),
}))

const checkinStore = vi.hoisted(() => ({
  status: {
    enabled: true,
    luck_enabled: false,
    blindbox_enabled: false,
    can_checkin: true,
    streak_days: 0,
    min_reward: 0.1,
    max_reward: 1,
    balance: 10,
  } as Record<string, unknown>,
  statusLoading: false,
  statusError: null,
  loading: false,
  actionError: null,
  blindboxResult: { rarity: 'rare', prize_name: 'stale prize', reward_type: 'balance', reward_value: 1 },
  enabled: true,
  normalEnabled: true,
  luckEnabled: false,
  canCheckin: true,
  streakDays: 0,
  todayReward: null,
  todayCheckinType: null,
  todayMultiplier: null,
  fetchStatus: vi.fn().mockResolvedValue(true),
  doCheckin: vi.fn(),
  doLuckCheckin: vi.fn(),
  clearBlindboxResult: vi.fn(),
  clearActionError: vi.fn(),
}))

vi.mock('@/custom/modules/activity/api/checkin', () => ({
  getBlindboxRecords: api.getBlindboxRecords,
  getCheckinCalendar: api.getCheckinCalendar,
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { balance: 10, concurrency: 2 } }) }))
vi.mock('@/custom/modules/activity/stores/checkin', () => ({ useCheckinStore: () => checkinStore }))

const AppLayoutStub = defineComponent({ template: '<main><slot /></main>' })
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
const captchaProof = { tencent_captcha_ticket: 'ticket', tencent_captcha_randstr: 'rand' }

function mountView() {
  return mount(CheckinView, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })],
      stubs: { AppLayout: AppLayoutStub, BaseDialog: BaseDialogStub, CaptchaChallenge: CaptchaChallengeStub },
    },
  })
}

describe('CheckinView feature visibility', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    appStore.cachedPublicSettings = { checkin_blindbox_enabled: false, tencent_captcha_enabled: true, tencent_captcha_app_id: 'app-id' }
    appStore.fetchPublicSettings.mockImplementation(async () => appStore.cachedPublicSettings)
    Object.assign(checkinStore.status, {
      enabled: true,
      luck_enabled: false,
      blindbox_enabled: false,
      can_checkin: true,
      streak_days: 0,
      min_reward: 0.1,
      max_reward: 1,
      min_multiplier: 0.5,
      max_multiplier: 1.5,
      balance: 10,
    })
    checkinStore.statusLoading = false
    checkinStore.statusError = null
    checkinStore.loading = false
    checkinStore.actionError = null
    checkinStore.enabled = true
    checkinStore.normalEnabled = true
    checkinStore.luckEnabled = false
    checkinStore.canCheckin = true
    checkinStore.fetchStatus.mockResolvedValue(true)
    checkinStore.doCheckin.mockResolvedValue(null)
    checkinStore.doLuckCheckin.mockResolvedValue(null)
    api.getCheckinCalendar.mockResolvedValue({ days: [] })
    api.getBlindboxRecords.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 })
  })

  it('hides every blind-box surface and skips history requests when disabled', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('h1').exists()).toBe(false)
    expect(api.getBlindboxRecords).not.toHaveBeenCalled()
    expect(wrapper.text()).not.toContain('checkin.page.blindboxCount')
    expect(wrapper.text()).not.toContain('checkin.page.rarityBreakdown')
    expect(wrapper.text()).not.toContain('checkin.page.blindboxInfo')
    expect(wrapper.text()).not.toContain('checkin.blindboxHistory')
    expect(wrapper.text()).not.toContain('stale prize')
  })

  it('loads and renders blind-box sections only when both status and public switch allow them', async () => {
    appStore.cachedPublicSettings = { checkin_blindbox_enabled: true }
    checkinStore.status.blindbox_enabled = true

    const wrapper = mountView()
    await flushPromises()

    expect(api.getBlindboxRecords).toHaveBeenCalledWith(1, 20)
    expect(wrapper.text()).toContain('checkin.page.blindboxCount')
    expect(wrapper.text()).toContain('checkin.blindboxHistory')
  })

  it('shows a status error and lets the user retry loading it', async () => {
    checkinStore.statusError = new Error('status service offline')

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('status service offline')
    await wrapper.get('[data-testid="checkin-status-retry"]').trigger('click')
    expect(checkinStore.fetchStatus).toHaveBeenCalledTimes(2)
  })

  it('shows a failed normal check-in and reopens the verification dialog', async () => {
    checkinStore.actionError = new Error('normal check-in failed')

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.text()).toContain('normal check-in failed')
    await wrapper.get('[data-testid="checkin-action-retry"]').trigger('click')
    await flushPromises()
    expect(checkinStore.doCheckin).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="normal-checkin-confirm"]').exists()).toBe(true)
  })

  it('keeps lucky check-in disabled when captcha is unavailable', async () => {
    appStore.cachedPublicSettings = { checkin_blindbox_enabled: false, tencent_captcha_enabled: true, tencent_captcha_app_id: '' }
    checkinStore.status.enabled = false
    checkinStore.status.luck_enabled = true
    checkinStore.normalEnabled = false
    checkinStore.luckEnabled = true
    checkinStore.doLuckCheckin.mockResolvedValue({ reward_amount: 1, streak_days: 1, checked_at: '2026-07-20', checkin_type: 'luck' })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="luck-checkin-open"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="luck-risk-notice"]').text()).toContain('checkin.luckRiskNotice')
    expect(wrapper.get('[data-testid="luck-risk-balance"]').text()).toContain('checkin.luckRiskBalance')
    await wrapper.get('[data-testid="luck-bet-input"]').setValue('4')
    expect(wrapper.get('[data-testid="luck-submit"]').attributes('disabled')).toBeDefined()
    expect(checkinStore.doLuckCheckin).not.toHaveBeenCalled()
    expect(appStore.showSuccess).not.toHaveBeenCalled()
  })

  it('resolves MAX against the current server balance', async () => {
    checkinStore.status.enabled = false
    checkinStore.status.luck_enabled = true
    checkinStore.status.balance = 81058106150981.25
    checkinStore.normalEnabled = false
    checkinStore.luckEnabled = true
    checkinStore.doLuckCheckin.mockResolvedValue({ reward_amount: 1, streak_days: 1, checked_at: '2026-07-20', checkin_type: 'luck' })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="luck-checkin-open"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="luck-bet-max"]').trigger('click')
    await wrapper.get('[data-testid="luck-submit"]').trigger('click')
    await flushPromises()
    expect(checkinStore.doLuckCheckin).toHaveBeenCalledWith(81058106150981.25, true, captchaProof)
    expect(appStore.showSuccess).toHaveBeenCalledWith('checkin.success')
  })

  it('returns to strict manual mode after editing a MAX amount', async () => {
    checkinStore.status.enabled = false
    checkinStore.status.luck_enabled = true
    checkinStore.status.balance = 100
    checkinStore.normalEnabled = false
    checkinStore.luckEnabled = true
    checkinStore.doLuckCheckin.mockResolvedValue({ reward_amount: 1, streak_days: 1, checked_at: '2026-07-20', checkin_type: 'luck' })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="luck-checkin-open"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="luck-bet-max"]').trigger('click')
    await wrapper.get('[data-testid="luck-bet-input"]').setValue('42')
    await wrapper.get('[data-testid="luck-submit"]').trigger('click')
    await flushPromises()
    expect(checkinStore.doLuckCheckin).toHaveBeenCalledWith(42, false, captchaProof)
  })

  it('opens the normal verification dialog instead of sending an empty proof', async () => {
    checkinStore.doCheckin.mockResolvedValue({ reward_amount: 1, streak_days: 1, checked_at: '2026-07-20', checkin_type: 'normal' })

    const wrapper = mountView()
    await flushPromises()

    const normalButton = wrapper.findAll('button').find((button) => button.text().includes('checkin.normalCheckin'))
    expect(normalButton).toBeDefined()
    await normalButton!.trigger('click')
    await flushPromises()

    expect(checkinStore.doCheckin).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="normal-checkin-confirm"]').exists()).toBe(true)
    await wrapper.get('[data-testid="normal-checkin-confirm"]').trigger('click')
    await flushPromises()
    expect(checkinStore.doCheckin).toHaveBeenCalledWith(captchaProof)
    expect(appStore.showSuccess).toHaveBeenCalledWith('checkin.success')
  })

  it('refreshes stale settings before submitting a normal check-in', async () => {
    appStore.cachedPublicSettings = {
      checkin_blindbox_enabled: false,
      turnstile_enabled: false,
    }
    appStore.fetchPublicSettings.mockImplementationOnce(async () => {
      appStore.cachedPublicSettings = {
        checkin_blindbox_enabled: false,
        turnstile_enabled: true,
      }
      return appStore.cachedPublicSettings
    })
    const wrapper = mountView()
    await flushPromises()

    const normalButton = wrapper.findAll('button').find((button) => button.text().includes('checkin.normalCheckin'))
    expect(normalButton).toBeDefined()
    await normalButton!.trigger('click')
    await flushPromises()

    expect(appStore.fetchPublicSettings).toHaveBeenCalledWith(true)
    expect(checkinStore.doCheckin).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="normal-checkin-confirm"]').exists()).toBe(true)
  })
})
