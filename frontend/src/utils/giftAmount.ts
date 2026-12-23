const scale = 10n ** 18n

export function parseGiftAmount(value: string): bigint | null {
  if (!/^\d{1,20}(?:\.\d{0,18})?$/.test(value)) return null
  const [whole, fraction = ''] = value.split('.')
  return BigInt(whole) * scale + BigInt(fraction.padEnd(18, '0'))
}

export function giftAmountDecimal(value: bigint): string {
  const sign = value < 0n ? '-' : ''
  const absolute = value < 0n ? -value : value
  const fraction = (absolute % scale).toString().padStart(18, '0').replace(/0+$/, '')
  return `${sign}${absolute / scale}${fraction ? `.${fraction}` : ''}`
}

export function formatGiftAmount(value: string, showPlus = false): string {
  const [whole, fraction = ''] = value.replace(/^-/, '').split('.')
  const sign = value.startsWith('-') ? '−' : showPlus && value !== '0' ? '+' : ''
  const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ',')
  return `${sign}$${grouped}.${fraction.padEnd(2, '0')}`
}

export function newGiftRequestKey(): string {
  return globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2)}`
}
