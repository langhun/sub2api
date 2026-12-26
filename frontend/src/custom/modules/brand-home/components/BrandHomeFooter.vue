<template>
  <footer class="relative z-10 border-t border-gray-200/50 px-6 py-8 dark:border-dark-800/50">
    <div class="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 text-sm text-gray-500 dark:text-dark-400 sm:flex-row">
      <div class="flex items-center gap-2">
        <strong class="font-semibold text-gray-900 dark:text-white">{{ siteName }}</strong>
        <span>&copy; {{ currentYear }}</span>
      </div>
      <div class="flex flex-wrap items-center justify-center gap-4">
        <a
          v-if="docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="transition-colors hover:text-gray-900 dark:hover:text-white"
        >
          {{ t('home.docs') }}
        </a>
        <router-link to="/model-plaza" class="transition-colors hover:text-gray-900 dark:hover:text-white">
          {{ t('nav.modelPlaza') }}
        </router-link>
        <router-link to="/key-usage" class="transition-colors hover:text-gray-900 dark:hover:text-white">
          Key 用量查询
        </router-link>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { getCopyrightYear, resolveSiteName } from '@/custom/branding'
import { sanitizeUrl } from '@/utils/url'

const { t } = useI18n()
const appStore = useAppStore()
const siteName = computed(() => resolveSiteName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const currentYear = getCopyrightYear()
</script>
