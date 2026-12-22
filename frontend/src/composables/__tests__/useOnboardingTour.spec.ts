import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, disposePinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { mount, type VueWrapper } from '@vue/test-utils'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingStore } from '@/stores/onboarding'
import { useOnboardingTour } from '../useOnboardingTour'

const { login, logout } = vi.hoisted(() => ({
  login: vi.fn(),
  logout: vi.fn()
}))

vi.mock('@/api', () => ({
  authAPI: { login, logout },
  isTotp2FARequired: () => false
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

const seenKey = (id: number) => `admin_guide_${id}_admin_v4_interactive`
const GuidePage = defineComponent({
  setup() {
    useOnboardingTour({ storageKey: 'admin_guide', autoStart: true })
    return () => h('div', [
      h('button', { id: 'sidebar-group-manage' }),
      h('button', { type: 'submit', 'data-tour': 'key-form-submit' })
    ])
  }
})

describe('administrator onboarding', () => {
  let pinia: ReturnType<typeof createPinia>
  let auth: ReturnType<typeof useAuthStore>
  let onboarding: ReturnType<typeof useOnboardingStore>
  let page: VueWrapper | undefined

  async function signIn(id = 1, role = 'admin', runMode = 'standard') {
    login.mockResolvedValue({
      access_token: `token-${id}`,
      user: { id, role, run_mode: runMode }
    })
    await auth.login({ email: `admin-${id}@example.test`, password: 'password' })
  }

  function mountPage() {
    page = mount(GuidePage, { attachTo: document.body })
  }

  function unmountPage() {
    page?.unmount()
    page = undefined
  }

  async function openPage() {
    mountPage()
    await vi.advanceTimersByTimeAsync(1500)
  }

  async function signOut() {
    await auth.logout()
    unmountPage()
  }

  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    pinia = createPinia()
    setActivePinia(pinia)
    auth = useAuthStore()
    onboarding = useOnboardingStore()
    logout.mockResolvedValue(undefined)
  })

  afterEach(async () => {
    onboarding.getDriverInstance()?.destroy()
    await signOut()
    disposePinia(pinia)
    vi.useRealTimers()
    localStorage.clear()
  })

  it('remembers successful completion of the last interactive step across a new login', async () => {
    await signIn()
    await openPage()
    const active = onboarding.getDriverInstance()!
    active.moveTo(active.getConfig().steps!.length - 1)
    // Each route has its own AppLayout, while the in-progress tour is shared.
    unmountPage()
    await openPage()
    expect(onboarding.getDriverInstance()).toBe(active)
    // The actual API key creation view advances the tour through the store.
    const completion = onboarding.nextStep(500)
    await vi.advanceTimersByTimeAsync(500)
    await completion
    expect(onboarding.isDriverActive()).toBe(false)
    expect(localStorage.getItem(seenKey(1))).toBe('true')

    await signOut()
    await signIn()
    await openPage()
    expect(onboarding.isDriverActive()).toBe(false)
  })

  it('allows the first-screen skip button to dismiss the tour for subsequent logins', async () => {
    await signIn()
    await openPage()
    const skip = document.querySelector<HTMLButtonElement>('.driver-popover-prev-btn')!
    expect(skip.disabled).toBe(false)
    skip.click()
    expect(onboarding.isDriverActive()).toBe(false)
    expect(localStorage.getItem(seenKey(1))).toBe('true')

    await signOut()
    await signIn()
    await openPage()
    expect(onboarding.isDriverActive()).toBe(false)
  })

  it('remembers closing the tour and keeps first-time onboarding available for another administrator', async () => {
    await signIn()
    await openPage()
    const close = document.querySelector<HTMLButtonElement>('.driver-popover-close-btn')!
    expect(close.style.display).not.toBe('none')
    close.click()
    expect(localStorage.getItem(seenKey(1))).toBe('true')
    expect(onboarding.isDriverActive()).toBe(false)

    await signOut()
    await signIn(2)
    await openPage()
    expect(onboarding.isDriverActive()).toBe(true)
    expect(localStorage.getItem(seenKey(2))).toBeNull()

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(onboarding.isDriverActive()).toBe(false)
    expect(localStorage.getItem(seenKey(2))).toBe('true')
    await signOut()
    await signIn(2)
    await openPage()
    expect(onboarding.isDriverActive()).toBe(false)
  })

  it('honors existing saved state and preserves it when manually replaying an unfinished tour', async () => {
    localStorage.setItem(seenKey(1), 'true')
    await signIn()
    await openPage()
    expect(onboarding.isDriverActive()).toBe(false)

    onboarding.replay()
    await vi.advanceTimersByTimeAsync(500)
    expect(onboarding.isDriverActive()).toBe(true)
    expect(localStorage.getItem(seenKey(1))).toBe('true')

    await signOut()
    expect(onboarding.isDriverActive()).toBe(false)
    await signIn()
    await openPage()
    expect(onboarding.isDriverActive()).toBe(false)
  })

  it('cancels an active tour on logout and keeps unfinished accounts eligible', async () => {
    await signIn()
    await openPage()
    expect(onboarding.isDriverActive()).toBe(true)
    await signOut()
    expect(onboarding.isDriverActive()).toBe(false)
    expect(localStorage.getItem(seenKey(1))).toBeNull()

    await signIn(2)
    await openPage()
    expect(onboarding.isDriverActive()).toBe(true)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(localStorage.getItem(seenKey(1))).toBeNull()
    expect(localStorage.getItem(seenKey(2))).toBe('true')

    await signOut()
    await signIn()
    await openPage()
    expect(onboarding.isDriverActive()).toBe(true)
  })

  it('does not start a delayed tour after the authenticated session ends', async () => {
    await signIn()
    mountPage()
    await auth.logout()
    await vi.advanceTimersByTimeAsync(1500)
    expect(onboarding.isDriverActive()).toBe(false)
  })

  it('ignores an outstanding step advance from a previous session', async () => {
    await signIn()
    await openPage()
    const advance = onboarding.nextStep(2500)
    await signOut()
    await signIn(2)
    await openPage()
    const newTour = onboarding.getDriverInstance()!
    await vi.advanceTimersByTimeAsync(1000)
    await advance
    expect(newTour.getActiveIndex()).toBe(0)
    expect(localStorage.getItem(seenKey(2))).toBeNull()
  })

  it('uses one keyboard navigation handler and cancels the scheduled auto-start on manual replay', async () => {
    await signIn()
    mountPage()
    onboarding.replay()
    await vi.advanceTimersByTimeAsync(500)
    const active = onboarding.getDriverInstance()!
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight' }))
    await vi.advanceTimersByTimeAsync(500)
    window.dispatchEvent(new KeyboardEvent('keyup', { key: 'ArrowRight' }))
    expect(active.getActiveIndex()).toBe(1)
    await vi.advanceTimersByTimeAsync(500)
    expect(onboarding.getDriverInstance()).toBe(active)
  })

  it.each([['user', 'standard'], ['admin', 'simple']])(
    'does not auto-start for %s in %s mode',
    async (role, mode) => {
      await signIn(1, role, mode)
      await openPage()
      expect(onboarding.isDriverActive()).toBe(false)
    }
  )
})
