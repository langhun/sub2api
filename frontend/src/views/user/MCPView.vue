<template>
  <AppLayout>
    <div class="mx-auto min-w-0 max-w-5xl space-y-5 text-gray-900 dark:text-gray-100" data-glass-content>
      <section class="card p-5 sm:p-6" aria-labelledby="mcp-connection-title" :aria-busy="connectionLoading">
        <div class="flex items-start gap-3.5">
          <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
            <Icon name="mcp" size="md" />
          </div>
          <div class="min-w-0">
            <h2 id="mcp-connection-title" class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">{{ t('mcp.connectionTitle') }}</h2>
            <p class="mt-1 text-sm leading-5 text-gray-500 dark:text-dark-400">{{ t('mcp.connectionDescription') }}</p>
          </div>
        </div>
        <div class="mt-5">
          <label for="mcp-endpoint" class="input-label">{{ t('mcp.endpoint') }}</label>
          <div class="flex flex-col gap-2.5 sm:flex-row">
            <input id="mcp-endpoint" :value="endpoint" :placeholder="connectionLoading ? t('mcp.connectionLoading') : ''" class="input min-w-0 flex-1 font-mono text-sm" readonly />
            <button data-testid="copy-endpoint" class="btn btn-primary shrink-0" type="button" :disabled="!endpoint || connectionLoading" @click="copyToClipboard(endpoint)">
              <Icon name="copy" size="sm" />
              {{ t('mcp.copyEndpoint') }}
            </button>
          </div>
          <div v-if="connectionError" class="mt-3 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-red-200 bg-red-50/90 px-3.5 py-2.5 dark:border-red-900/50 dark:bg-red-900/20">
            <p role="alert" class="text-sm text-red-700 dark:text-red-300">{{ connectionError }}</p>
            <button data-testid="retry-connection" class="btn btn-secondary btn-sm" type="button" :disabled="connectionLoading" @click="loadConnection">{{ t('common.refresh') }}</button>
          </div>
          <ol class="mt-5 grid gap-2.5 sm:grid-cols-3">
            <li class="flex items-start gap-2.5 rounded-xl bg-gray-50/80 p-3.5 text-sm text-gray-700 dark:bg-dark-900/45 dark:text-gray-200">
              <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-primary-600 text-[11px] font-bold text-white">1</span>
              <span class="leading-5">{{ t('mcp.connectStep1') }}</span>
            </li>
            <li class="flex items-start gap-2.5 rounded-xl bg-gray-50/80 p-3.5 text-sm text-gray-700 dark:bg-dark-900/45 dark:text-gray-200">
              <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-primary-600 text-[11px] font-bold text-white">2</span>
              <span class="leading-5">{{ t('mcp.connectStep2') }}</span>
            </li>
            <li class="flex items-start gap-2.5 rounded-xl bg-gray-50/80 p-3.5 text-sm text-gray-700 dark:bg-dark-900/45 dark:text-gray-200">
              <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-primary-600 text-[11px] font-bold text-white">3</span>
              <span class="leading-5">{{ t('mcp.connectStep3') }}</span>
            </li>
          </ol>
        </div>
        <p class="mt-5 flex items-start gap-2 border-t border-gray-100 pt-4 text-xs leading-5 text-gray-500 dark:border-dark-700/80 dark:text-dark-400 sm:text-sm">
          <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-primary-500" />
          <span>{{ t('mcp.capabilities') }}</span>
        </p>
      </section>

      <section class="card overflow-hidden" aria-labelledby="mcp-grants-title">
        <div class="flex flex-wrap items-start justify-between gap-4 border-b border-gray-100 p-5 dark:border-dark-700/80 sm:p-6">
          <div class="max-w-xl">
            <h2 id="mcp-grants-title" class="text-lg font-semibold tracking-tight text-gray-900 dark:text-white">{{ t('mcp.grantsTitle') }}</h2>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ t('mcp.grantsDescription') }}</p>
          </div>
          <button data-testid="refresh-grants" type="button" class="btn btn-secondary btn-sm" :disabled="loading || revoking" @click="loadGrants">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            {{ t('common.refresh') }}
          </button>
        </div>
        <div class="p-5 sm:p-6" :aria-busy="loading">
          <p v-if="loadError" role="alert" class="rounded-xl border border-red-200 bg-red-50/90 px-4 py-3 text-sm text-red-700 dark:border-red-900/50 dark:bg-red-900/20 dark:text-red-300">{{ loadError }}</p>
          <div v-else-if="loading" role="status" class="space-y-3" :aria-label="t('mcp.loading')">
            <div v-for="i in 3" :key="i" class="skeleton h-16 w-full rounded-xl"></div>
          </div>
          <div v-else-if="grants.length === 0" class="flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-gray-200 px-4 py-12 text-center dark:border-dark-700">
            <span class="flex h-11 w-11 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-dark-800 dark:text-dark-400">
              <Icon name="shield" size="md" />
            </span>
            <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('mcp.empty') }}</p>
          </div>
          <ul v-else class="divide-y divide-gray-100 dark:divide-dark-700/80">
            <li v-for="grant in grants" :key="grant.id" class="flex items-start justify-between gap-4 py-4 first:pt-0 last:pb-0" :data-grant-id="grant.id">
              <div class="min-w-0 space-y-2">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="break-all font-semibold text-gray-900 dark:text-white">{{ grant.client_name }}</span>
                  <span class="rounded-full bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-600 dark:bg-dark-700 dark:text-gray-300">{{ grant.scope === 'admin' ? t('mcp.adminScope') : t('mcp.userScope') }}</span>
                  <span class="rounded-full bg-primary-50 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/25 dark:text-primary-300">{{ grant.read_only ? t('mcp.readOnly') : t('mcp.readWrite') }}</span>
                  <span
                    class="rounded-full px-2.5 py-0.5 text-xs font-semibold"
                    :class="isActive(grant) ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300' : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-400'"
                  >{{ grantStatus(grant) }}</span>
                </div>
                <p class="truncate font-mono text-xs text-gray-500 dark:text-dark-400" :title="grant.client_id">{{ grant.client_id }}</p>
                <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs tabular-nums text-gray-500 dark:text-dark-400">
                  <span>{{ t('mcp.createdAt', { date: formatDate(grant.created_at) }) }}</span>
                  <span>{{ t('mcp.expiresAt', { date: formatDate(grant.expires_at) }) }}</span>
                  <span>{{ grant.last_used_at ? t('mcp.lastUsedAt', { date: formatDate(grant.last_used_at) }) : t('mcp.neverUsed') }}</span>
                </div>
              </div>
              <button v-if="!grant.revoked_at" type="button" class="btn btn-secondary btn-sm shrink-0 text-red-600 hover:text-red-700 dark:text-red-400 dark:hover:text-red-300" :aria-label="`${t('mcp.revoke')} ${grant.client_name}`" @click="revokeTarget = grant">{{ t('mcp.revoke') }}</button>
            </li>
          </ul>
        </div>
      </section>
    </div>

    <BaseDialog :show="!!revokeTarget" :title="t('mcp.revokeTitle')" width="narrow" :close-on-escape="!revoking" :show-close-button="!revoking" @close="closeRevoke">
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('mcp.revokeConfirm', { name: revokeTarget?.client_name || '' }) }}</p>
      <p v-if="revokeError" role="alert" class="mt-3 text-sm text-red-600 dark:text-red-400">{{ revokeError }}</p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button type="button" class="btn btn-secondary" :disabled="revoking" @click="closeRevoke">{{ t('common.cancel') }}</button>
          <button data-testid="confirm-revoke" type="button" class="btn btn-danger" :disabled="revoking || loading" @click="revokeGrant">{{ revoking ? t('common.processing') : t('mcp.revoke') }}</button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mcpAPI, type MCPGrant } from '@/api/mcp'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { Icon } from '@/components/icons'
import AppLayout from '@/components/layout/AppLayout.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores/app'
import { formatDate } from '@/utils/format'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const endpoint = ref('')
const connectionLoading = ref(false)
const connectionError = ref('')
const grants = ref<MCPGrant[]>([])
const loading = ref(false)
const loadError = ref('')
const revokeTarget = ref<MCPGrant | null>(null)
const revoking = ref(false)
const revokeError = ref('')
let unmounted = false

function errorMessage(error: unknown, fallback: string): string {
  const message = (error as { message?: unknown } | null)?.message
  return typeof message === 'string' && message ? message : fallback
}

async function loadConnection(): Promise<void> {
  if (connectionLoading.value) return
  connectionLoading.value = true
  connectionError.value = ''
  endpoint.value = ''
  try {
    const result = await mcpAPI.getConnectionConfig()
    if (!unmounted) endpoint.value = result.resource
  } catch (error) {
    if (!unmounted) connectionError.value = errorMessage(error, t('mcp.connectionLoadFailed'))
  } finally {
    connectionLoading.value = false
  }
}

function isActive(grant: MCPGrant): boolean {
  return !grant.revoked_at && !grant.invalidated && new Date(grant.expires_at).getTime() > Date.now()
}

function grantStatus(grant: MCPGrant): string {
  if (grant.revoked_at) return t('mcp.revoked')
  if (grant.invalidated) return t('mcp.invalidated')
  return isActive(grant) ? t('mcp.active') : t('mcp.expired')
}

async function loadGrants(): Promise<void> {
  if (loading.value || revoking.value) return
  loading.value = true
  loadError.value = ''
  try {
    const result = await mcpAPI.listGrants()
    if (!unmounted) grants.value = result
  } catch (error) {
    if (!unmounted) loadError.value = errorMessage(error, t('mcp.loadFailed'))
  } finally {
    loading.value = false
  }
}

function closeRevoke(): void {
  if (revoking.value) return
  revokeTarget.value = null
  revokeError.value = ''
}

async function revokeGrant(): Promise<void> {
  if (!revokeTarget.value || revoking.value || loading.value) return
  revoking.value = true
  revokeError.value = ''
  const id = revokeTarget.value.id
  try {
    await mcpAPI.revokeGrant(id)
    if (unmounted) return
    grants.value = grants.value.map(grant => grant.id === id ? { ...grant, revoked_at: new Date().toISOString() } : grant)
    revokeTarget.value = null
    appStore.showSuccess(t('mcp.revokeSuccess'))
  } catch (error) {
    if (!unmounted) revokeError.value = errorMessage(error, t('mcp.revokeFailed'))
  } finally {
    revoking.value = false
  }
}

onMounted(() => {
  void loadConnection()
  void loadGrants()
})
onBeforeUnmount(() => { unmounted = true })
</script>
