<template>
  <span class="routing-group-label" :style="accentStyle" :title="label">
    <PlatformIcon v-if="platform" :platform="platform" size="sm" />
    <span class="routing-group-name">{{ label }}</span>
    <span v-if="rate != null" :class="['routing-group-rate', rateBadgeClass]">{{ rate }}x</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import type { GroupPlatform } from '@/types'
import { platformAccentColor, platformBadgeLightClass } from '@/utils/platformColors'

const props = defineProps<{ label: string; platform?: GroupPlatform; rate?: number }>()

const accentStyle = computed(() => ({
  '--routing-platform-accent': platformAccentColor(props.platform ?? '')
}))

const rateBadgeClass = computed(() => platformBadgeLightClass(props.platform ?? ''))
</script>

<style scoped>
.routing-group-label { display: inline-flex; min-width: 0; max-width: 100%; align-items: center; gap: 6px; padding: 3px 6px; border-radius: 5px; background: color-mix(in srgb, var(--routing-platform-accent) 8%, var(--route-tint)); color: color-mix(in srgb, var(--routing-platform-accent) 84%, black); font-size: 12px; line-height: 1.55; }
.dark .routing-group-label { background: color-mix(in srgb, var(--routing-platform-accent) 14%, var(--route-surface)); color: color-mix(in srgb, var(--routing-platform-accent) 72%, white); }
.routing-group-label > :not(.routing-group-name) { flex-shrink: 0; }
.routing-group-name { min-width: 0; overflow-wrap: anywhere; }
.routing-group-rate { flex-shrink: 0; padding: 1px 4px; border-radius: 3px; font-size: 11px; font-weight: 600; font-variant-numeric: tabular-nums; }
</style>
