<template>
  <header class="home-nav sticky top-3 z-30 mx-3 sm:mx-5">
    <nav class="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-3 sm:px-6" aria-label="主导航">
      <router-link to="/" class="flex min-w-0 items-center gap-3">
        <SiteLogo :src="siteLogo" class="h-9 w-9 shrink-0 rounded-xl object-contain shadow-sm" />
        <span class="truncate text-base font-semibold tracking-tight text-gray-900 dark:text-white">{{ siteName }}</span>
        <span
          v-if="badge"
          class="hidden rounded-full border border-current/15 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wider opacity-70 sm:inline"
        >
          {{ badge }}
        </span>
      </router-link>

      <div v-if="anchors.length" class="hidden items-center gap-1 md:flex">
        <a
          v-for="item in anchors"
          :key="item.href"
          :href="item.href"
          class="btn btn-ghost btn-sm"
        >
          {{ item.label }}
        </a>
      </div>

      <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
        <LocaleSwitcher />
        <a
          v-if="docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="btn btn-ghost btn-sm hidden px-2.5 sm:inline-flex"
          :title="t('home.viewDocs')"
        >
          <Icon name="book" size="sm" />
          <span class="hidden lg:inline">{{ t('home.docs') }}</span>
        </a>
        <router-link
          v-if="showModelPlazaEntry"
          to="/model-plaza"
          class="btn btn-ghost btn-sm hidden px-2.5 sm:inline-flex"
          :title="t('nav.modelPlaza')"
        >
          <Icon name="grid" size="sm" />
          <span class="hidden lg:inline">{{ t('nav.modelPlaza') }}</span>
        </router-link>
        <ThemeSwitcher />
        <router-link
          :to="consolePath"
          class="btn btn-primary btn-sm rounded-full px-4"
        >
          {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
        </router-link>
      </div>
    </nav>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import { resolveSiteName } from '@/custom/branding'
import { sanitizeUrl } from '@/utils/url'
import SiteLogo from '@/custom/modules/brand-identity/SiteLogo.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeSwitcher from '@/custom/modules/apple-theme/ThemeSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'

interface AnchorItem {
  label: string
  href: string
}

withDefaults(defineProps<{
  badge?: string
  anchors?: readonly AnchorItem[]
}>(), {
  badge: '',
  anchors: () => [],
})

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const siteName = computed(() => resolveSiteName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const isAuthenticated = computed(() => authStore.isAuthenticated)
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const showModelPlazaEntry = computed(() => {
  const enabled = appStore.cachedPublicSettings?.model_plaza_enabled === true
  const requireAuth = appStore.cachedPublicSettings?.model_plaza_require_auth === true
  return enabled && (authStore.isAuthenticated || !requireAuth)
})
</script>

<style scoped>
.home-nav {
  border-radius: 20px;
  border: 1px solid var(--ui-border-soft, rgb(229 231 235 / 60%));
  background: var(--ui-nav-surface, rgb(255 255 255 / 72%));
  box-shadow: var(--ui-shadow, 0 8px 28px rgb(15 23 42 / 7%));
  backdrop-filter: var(--ui-nav-filter, blur(24px));
  -webkit-backdrop-filter: var(--ui-nav-filter, blur(24px));
}
</style>
