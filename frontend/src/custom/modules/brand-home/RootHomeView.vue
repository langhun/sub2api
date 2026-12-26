<template>
  <main class="min-h-screen" aria-busy="true"></main>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { normalizeBrandHomepage, resolveHomepageRoute } from './settings'

const router = useRouter()
const appStore = useAppStore()

onMounted(async () => {
  if (!appStore.publicSettingsLoaded) {
    try {
      await appStore.fetchPublicSettings()
    } catch {
      // Failed settings requests retain the backwards-compatible default page.
    }
  }

  const rawHomepage =
    typeof appStore.cachedPublicSettings === 'object' && appStore.cachedPublicSettings !== null
      ? (appStore.cachedPublicSettings as { default_homepage?: unknown }).default_homepage
      : undefined

  const mode = normalizeBrandHomepage(rawHomepage)
  const target = resolveHomepageRoute(mode)
  await router.replace(target)
})
</script>
