import { describe, expect, it } from 'vitest'
import { settingsForLogin } from '../settings'

describe('login CAPTCHA projection', () => {
  it('leaves shared registration settings and other CAPTCHA providers enabled', () => {
    const original = Object.freeze({
      turnstile_enabled: true,
      tencent_captcha_enabled: true,
      aliyun_captcha_enabled: true,
      registration_enabled: true
    })
    const login = settingsForLogin(original)
    expect(login.turnstile_enabled).toBe(false)
    expect(original.turnstile_enabled).toBe(true)
    expect(login.tencent_captcha_enabled).toBe(true)
    expect(login.aliyun_captcha_enabled).toBe(true)
    expect(login.registration_enabled).toBe(true)
  })
})
