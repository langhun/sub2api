<template>
  <component
    v-if="rateCellExtension"
    :is="rateCellExtension.component"
    v-bind="props"
    @probe="$emit('probe')"
  />
  <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Account } from '@/types'
import { customAccountCellExtensions } from '@/custom/registry'

const props = defineProps<{ account: Account; now: number; probing?: boolean; globalProbeEnabled?: boolean }>()
defineEmits<{ (event: 'probe'): void }>()
const rateCellExtension = computed(() => customAccountCellExtensions.find(extension => extension.slot === 'upstream-rate'))
</script>
