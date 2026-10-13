import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { defineComponent } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CheckinCaptchaGate from '../components/CheckinCaptchaGate.vue'

const appStore = vi.hoisted((): {
  cachedPublicSettings: Record<string, unknown> | null
  publicSettingsLoading: boolean
  fetchPublicSettings: ReturnType<typeof vi.fn>
} => ({
  cachedPublicSettings: {
    turnstile_enabled: true,
    turnstile_site_key: 'site-key',
  } as Record<string, unknown>,
  publicSettingsLoading: false,
  fetchPublicSettings: vi.fn(),
}))

vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))

const reset = vi.fn()
const verifyAction = vi.fn()
const CaptchaChallengeStub = defineComponent({
  props: {
    action: String,
    turnstileEnabled: Boolean,
    turnstileSiteKey: String,
  },
  emits: ['verify', 'expire', 'error'],
  setup(_, { expose }) {
    expose({ reset, verifyAction })
    return {}
  },
  template: '<button data-testid="captcha-verify" @click="$emit(\'verify\', \'proof-token\', \'\')">verify</button>',
})

function mountGate() {
  return mount(CheckinCaptchaGate, {
    props: { active: true },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })],
      stubs: { CaptchaChallenge: CaptchaChallengeStub },
    },
  })
}

describe('CheckinCaptchaGate', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    verifyAction.mockReset()
    appStore.cachedPublicSettings = {
      turnstile_enabled: true,
      turnstile_site_key: 'site-key',
    }
    appStore.publicSettingsLoading = false
    appStore.fetchPublicSettings.mockResolvedValue(appStore.cachedPublicSettings)
  })

  it('binds Turnstile to the checkin action and returns a fresh proof', async () => {
    const wrapper = mountGate()
    await flushPromises()
    const challenge = wrapper.getComponent(CaptchaChallengeStub)

    expect(challenge.props('action')).toBe('checkin')
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])

    await wrapper.get('[data-testid="captcha-verify"]').trigger('click')
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([true])
    await expect((wrapper.vm as unknown as { resolveProof: () => Promise<unknown> }).resolveProof()).resolves.toEqual({
      turnstile_token: 'proof-token',
    })
  })

  it('does not silently bypass an enabled provider with missing public configuration', async () => {
    appStore.cachedPublicSettings = {
      turnstile_enabled: true,
      turnstile_site_key: '',
    }
    const wrapper = mountGate()
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toContain('checkin.verificationUnavailable')
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
  })

  it.each([
    {},
    { turnstile_enabled: false, tencent_captcha_enabled: false, aliyun_captcha_enabled: false },
  ])('hides disabled providers and leaves rejection to the backend after settings resolve: %j', async (settings) => {
    appStore.cachedPublicSettings = settings
    const wrapper = mountGate()
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
    await flushPromises()

    expect(wrapper.findComponent(CaptchaChallengeStub).exists()).toBe(false)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.text()).toBe('')
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([true])
    await expect(wrapper.vm.resolveProof()).resolves.toEqual({})
    expect(verifyAction).not.toHaveBeenCalled()

    await wrapper.setProps({ active: false })
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
  })

  it('waits for public settings before allowing a check-in', async () => {
    appStore.cachedPublicSettings = null
    const wrapper = mountGate()

    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
    await flushPromises()
    expect(appStore.fetchPublicSettings).toHaveBeenCalledWith(true)
  })

  it('rejects conflicting providers and stale proofs before settings resolve', async () => {
    appStore.cachedPublicSettings = {
      turnstile_enabled: true, turnstile_site_key: 'site-key',
      tencent_captcha_enabled: true, tencent_captcha_app_id: 'app-id',
    }
    const wrapper = mountGate()
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
    await flushPromises()
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
    expect(wrapper.get('[role="alert"]').text()).toContain('checkin.verificationUnavailable')
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
  })

  it('fails closed when settings reject even with cached enabled settings', async () => {
    appStore.fetchPublicSettings.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountGate()
    await flushPromises()
    expect(wrapper.get('[role="status"]').text()).toContain('checkin.verificationSettingsFailed')
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
  })

  it('does not use disabled-provider compatibility when the settings refresh fails', async () => {
    appStore.cachedPublicSettings = { turnstile_enabled: false }
    appStore.fetchPublicSettings.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountGate()
    await flushPromises()

    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
    expect(wrapper.get('[role="status"]').text()).toContain('checkin.verificationSettingsFailed')
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
  })

  it.each(['expire', 'error'])('invalidates a verified Turnstile proof on %s', async (event) => {
    const wrapper = mountGate()
    await flushPromises()
    await wrapper.get('[data-testid="captcha-verify"]').trigger('click')
    wrapper.getComponent(CaptchaChallengeStub).vm.$emit(event)
    await flushPromises()
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
  })

  it.each(['tencent', 'aliyun'])('resolves %s action proofs without an empty fallback', async (provider) => {
    appStore.cachedPublicSettings = provider === 'tencent'
      ? { tencent_captcha_enabled: true, tencent_captcha_app_id: 'app-id' }
      : { aliyun_captcha_enabled: true, aliyun_captcha_scene_id: 'scene', aliyun_captcha_prefix: 'prefix' }
    verifyAction.mockResolvedValue({ token: 'action-token', randstr: 'rand' })
    const wrapper = mountGate()
    await flushPromises()
    await expect(wrapper.vm.resolveProof()).resolves.toEqual(provider === 'tencent'
      ? { tencent_captcha_ticket: 'action-token', tencent_captcha_randstr: 'rand' }
      : { turnstile_token: 'action-token' })
    verifyAction.mockResolvedValue({ token: '', randstr: '' })
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
    verifyAction.mockRejectedValue(new Error('SDK failed'))
    await expect(wrapper.vm.resolveProof()).resolves.toBeNull()
    expect(wrapper.get('[role="alert"]').text()).toContain('checkin.verificationFailed')
  })

  it('discards an action proof when the dialog closes during verification', async () => {
    appStore.cachedPublicSettings = { tencent_captcha_enabled: true, tencent_captcha_app_id: 'app-id' }
    let resolve!: (proof: { token: string; randstr: string }) => void
    verifyAction.mockReturnValue(new Promise((done) => { resolve = done }))
    const wrapper = mountGate()
    await flushPromises()
    const pending = wrapper.vm.resolveProof()
    await wrapper.setProps({ active: false })
    resolve({ token: 'late-token', randstr: 'rand' })
    await expect(pending).resolves.toBeNull()
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
  })

  it('shows retry when loading public settings fails', async () => {
    appStore.cachedPublicSettings = null
    appStore.fetchPublicSettings.mockResolvedValueOnce(null)
    const wrapper = mountGate()

    await vi.waitFor(() => expect(wrapper.get('[role="status"]').text()).toContain('checkin.verificationSettingsFailed'))
    const retry = wrapper.get('button')
    expect(retry.text()).toContain('common.retry')
    await retry.trigger('click')
    expect(appStore.fetchPublicSettings).toHaveBeenLastCalledWith(true)
  })

  it('replaces stale disabled settings before allowing submission', async () => {
    appStore.cachedPublicSettings = {
      turnstile_enabled: false,
      turnstile_site_key: '',
    }
    appStore.fetchPublicSettings.mockImplementationOnce(async () => {
      appStore.cachedPublicSettings = {
        turnstile_enabled: true,
        turnstile_site_key: 'fresh-site-key',
      }
      return appStore.cachedPublicSettings
    })

    const wrapper = mountGate()
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
    await flushPromises()

    expect(appStore.fetchPublicSettings).toHaveBeenCalledWith(true)
    expect(wrapper.getComponent(CaptchaChallengeStub).props('turnstileEnabled')).toBe(true)
    expect(wrapper.emitted('readyChange')?.at(-1)).toEqual([false])
  })
})
