<template>
  <section class="card overflow-hidden" data-testid="upstream-billing-probe-settings">
    <header class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('admin.settings.upstreamBillingProbe.title') }}</h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.settings.upstreamBillingProbe.description') }}</p>
    </header>
    <div class="space-y-5 p-6">
      <div v-if="loading" class="flex items-center gap-2 text-gray-500">
        <span class="h-4 w-4 animate-spin rounded-full border-b-2 border-primary-600" />
        <span>{{ t('common.loading') }}</span>
      </div>
      <template v-else>
        <div class="flex items-center justify-between gap-4">
          <div>
            <label class="font-medium text-gray-900 dark:text-white">{{ t('admin.settings.upstreamBillingProbe.enabled') }}</label>
            <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.settings.upstreamBillingProbe.enabledHint') }}</p>
          </div>
          <Toggle v-model="form.enabled" :aria-label="t('admin.settings.upstreamBillingProbe.enabled')" data-testid="upstream-billing-probe-enabled" />
        </div>
        <div v-if="form.enabled" class="border-t border-gray-100 pt-4 dark:border-dark-700">
          <label class="mb-2 block text-sm font-medium text-gray-700 dark:text-gray-300" for="upstream-billing-probe-interval">
            {{ t('admin.settings.upstreamBillingProbe.intervalMinutes') }}
          </label>
          <input id="upstream-billing-probe-interval" v-model.number="form.interval_minutes" type="number" min="5" max="1440" class="input w-32" data-testid="upstream-billing-probe-interval" @keydown.enter.prevent="save" />
          <p class="mt-1.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.settings.upstreamBillingProbe.intervalHint') }}</p>
        </div>
        <div class="flex justify-end border-t border-gray-100 pt-4 dark:border-dark-700">
          <button type="button" class="btn btn-primary btn-sm" :disabled="saving" data-testid="upstream-billing-probe-save" @click="save">
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { getUpstreamBillingProbeSettings, updateUpstreamBillingProbeSettings } from './api'

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(true)
const saving = ref(false)
const form = reactive({ enabled: true, interval_minutes: 30 })

onMounted(async () => {
  try {
    Object.assign(form, await getUpstreamBillingProbeSettings())
  } catch {
    // Keep defaults while allowing the rest of SettingsView to remain usable.
  } finally {
    loading.value = false
  }
})

async function save() {
  saving.value = true
  try {
    Object.assign(form, await updateUpstreamBillingProbeSettings({ ...form }))
    appStore.showSuccess(t('admin.settings.upstreamBillingProbe.saved'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.settings.upstreamBillingProbe.saveFailed')))
  } finally {
    saving.value = false
  }
}
</script>
