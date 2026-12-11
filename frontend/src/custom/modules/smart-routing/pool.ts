import type { Group } from '@/types'
import { getKeyGroupProvider, type KeyGroupProvider } from '@/utils/keyGroupProviders'

export function isRoutingGroupOption(group: Group, primary: Group | null, initialProvider: KeyGroupProvider): boolean {
  if (group.status !== 'active' || group.platform === 'typesafe' ||
      (group.subscription_type !== 'standard' && group.subscription_type !== 'subscription')) return false

  if (!primary) {
    return group.platform !== 'composite' && getKeyGroupProvider(group.platform) === initialProvider
  }
  return primary.platform !== 'composite' && primary.platform !== 'typesafe' &&
    group.subscription_type === primary.subscription_type &&
    (group.platform === primary.platform || (!primary.claude_code_only && !group.claude_code_only))
}

// The API stores a primary separately; the editor exposes one complete pool.
export function routingPool(primary: number | null, candidates: number[]): number[] {
  return [...new Set([...(primary == null ? [] : [primary]), ...candidates])]
}

export function splitRoutingPool(ids: number[]): { primary: number | null; candidates: number[] } {
  const pool = [...new Set(ids)]
  return { primary: pool[0] ?? null, candidates: pool.slice(1) }
}
