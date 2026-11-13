/**
 * Keep provider rows together while preserving the backend/catalog provider order.
 * Unknown providers are placed after known providers and then sorted naturally.
 */
export function sortChannelRows<T extends {
  platform: string
  model?: string
  group_id?: number
  group_name?: string
}>(
  rows: T[],
  platformOrder: string[] = [],
): T[] {
  const order = new Map(platformOrder.map((platform, index) => [platform, index]))
  return [...rows].sort((a, b) => {
    const aOrder = order.get(a.platform) ?? Number.MAX_SAFE_INTEGER
    const bOrder = order.get(b.platform) ?? Number.MAX_SAFE_INTEGER
    if (aOrder !== bOrder) return aOrder - bOrder

    const platformCompare = a.platform.localeCompare(b.platform, undefined, { sensitivity: 'base' })
    if (platformCompare !== 0) return platformCompare

    const groupCompare = (a.group_name || '').localeCompare(b.group_name || '', undefined, {
      sensitivity: 'base',
      numeric: true,
    })
    if (groupCompare !== 0) return groupCompare

    if (a.group_id !== b.group_id) return (a.group_id ?? 0) - (b.group_id ?? 0)
    return (a.model || '').localeCompare(b.model || '', undefined, { sensitivity: 'base', numeric: true })
  })
}
