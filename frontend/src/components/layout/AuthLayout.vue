<template>
  <div class="relative z-10 flex min-h-screen items-center justify-center p-4">

    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-md">
      <div class="relative z-20 mb-2 flex justify-end">
        <ThemeSwitcher />
      </div>
      <!-- Logo/Brand -->
      <div class="mb-8 text-center">
        <!-- Render the fallback branding immediately; public settings may arrive after first paint. -->
        <div
          class="mb-4 inline-flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl shadow-lg shadow-primary-500/30"
        >
          <SiteLogo :src="siteLogo" class="h-full w-full object-contain" />
        </div>
        <h1 class="text-gradient mb-2 text-3xl font-bold">
          {{ siteName }}
        </h1>
        <p class="text-sm text-gray-500 dark:text-dark-400">
          {{ siteSubtitle }}
        </p>
      </div>

      <!-- Card Container -->
      <div class="card-glass rounded-[14px] p-5 shadow-glass sm:p-8">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-8 text-center text-xs text-gray-400 dark:text-dark-500">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { getCopyrightYear, resolveSiteName } from '@/custom/branding'
import SiteLogo from '@/custom/modules/brand-identity/SiteLogo.vue'
import ThemeSwitcher from '@/custom/modules/apple-theme/ThemeSwitcher.vue'

const appStore = useAppStore()

const siteName = computed(() => resolveSiteName(appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const currentYear = getCopyrightYear()

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.text-gradient {
  @apply bg-gradient-to-r from-primary-600 to-primary-500 bg-clip-text text-transparent;
}
</style>
