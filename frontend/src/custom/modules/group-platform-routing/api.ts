import { apiClient } from '@/api/client'

export async function listCrossPlatformGroupIds(): Promise<number[]> {
  const { data } = await apiClient.get<{ group_ids: number[] }>('/custom/admin/group-platform-routing')
  return data.group_ids
}

export async function setCrossPlatformGroupEnabled(id: number, enabled: boolean): Promise<boolean> {
  const { data } = await apiClient.put<{ enabled: boolean }>(`/custom/admin/group-platform-routing/${id}`, { enabled })
  return data.enabled
}
