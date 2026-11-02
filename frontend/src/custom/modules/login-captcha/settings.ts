// Only the login projection changes. Registration, password recovery and
// reward-bearing actions continue to receive the original public settings.
export function settingsForLogin<T extends { turnstile_enabled: boolean }>(settings: T): T {
  return { ...settings, turnstile_enabled: false }
}
