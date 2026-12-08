<template>
  <img :src="logo" alt="Logo" :class="{ 'site-dg-logo': logo === defaultSiteLogo }" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { sanitizeUrl } from '@/utils/url'
import { defaultSiteLogo, resolveSiteLogo } from './identity'

const props = defineProps<{ src?: string }>()
const logo = computed(() => sanitizeUrl(resolveSiteLogo(props.src), {
  allowRelative: true,
  allowDataUrl: true,
}) || defaultSiteLogo)
</script>

<style scoped>
.site-dg-logo {
  /* The transparent artwork is deep green. Keep it legible on dark glass. */
  background-color: #edf5ef;
}
</style>
