<template>
  <div ref="switcherRef" class="relative" :class="sidebar ? 'mb-2 w-full' : 'inline-block'" @keydown.esc="onEscape">
    <button
      ref="triggerRef"
      type="button"
      @click="toggleDropdown"
      class="focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 dark:focus-visible:ring-offset-dark-800"
      :class="sidebar
        ? ['sidebar-link w-full', { 'justify-center !px-0': collapsed }]
        : 'theme-mode-trigger btn-ghost btn-icon'"
      :aria-label="t('theme.toggle')"
      :aria-expanded="isOpen"
      :title="!sidebar || collapsed ? t('theme.toggle') : undefined"
    >
      <Icon :name="effectiveMode === 'dark' ? 'moon' : 'sun'" size="md" class="shrink-0" aria-hidden="true" />
      <span v-if="sidebar && !collapsed">{{ t('theme.toggle') }}</span>
    </button>

    <!-- Dropdown -->
    <Transition name="dropdown">
      <div
        v-if="isOpen"
        ref="menuRef"
        class="dropdown absolute w-48 max-w-[calc(100vw-1rem)] overflow-y-auto sm:w-60"
        :class="openAbove ? 'bottom-full mb-2 origin-bottom-left' : 'top-full mt-2'"
        :style="menuStyle"
        role="group"
        :aria-label="t('theme.modeLabel')"
      >
        <div class="px-3 py-2 text-xs font-semibold text-gray-500 dark:text-dark-400">
          {{ t('theme.modeLabel') }}
        </div>

        <button
          v-for="mode in themeModes"
          :key="mode.value"
          type="button"
          @click="selectMode(mode.value)"
          class="theme-mode-option dropdown-item min-h-11 w-full text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500 sm:min-h-10"
          :aria-pressed="themeMode === mode.value"
        >
          <Icon :name="mode.icon" size="sm" class="shrink-0" aria-hidden="true" />
          <span class="min-w-0 flex-1">
            {{ t(mode.label) }}
            <span v-if="mode.value === 'time'" class="block text-xs text-gray-500 dark:text-dark-400">
              {{ t('theme.modeTimeHint') }}
            </span>
          </span>
          <Icon
            v-if="themeMode === mode.value"
            name="check"
            size="sm"
            class="shrink-0 text-primary-600 dark:text-primary-400"
            aria-hidden="true"
          />
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, type CSSProperties } from 'vue'
import { onClickOutside, useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useTheme, type ThemeMode } from './useTheme'

const { t } = useI18n()
const { themeMode, effectiveMode, setThemeMode } = useTheme()

const props = defineProps<{ sidebar?: boolean; collapsed?: boolean }>()

const isOpen = ref(false)
const switcherRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLButtonElement | null>(null)
const menuRef = ref<HTMLElement | null>(null)
const openAbove = ref(Boolean(props.sidebar))
const menuStyle = ref<CSSProperties>({})

const themeModes = [
  { value: 'light' as ThemeMode, label: 'theme.modeLight', icon: 'sun' as const },
  { value: 'dark' as ThemeMode, label: 'theme.modeDark', icon: 'moon' as const },
  { value: 'auto' as ThemeMode, label: 'theme.modeAuto', icon: 'globe' as const },
  { value: 'time' as ThemeMode, label: 'theme.modeTime', icon: 'clock' as const },
]

onClickOutside(switcherRef, closeDropdown)
useEventListener('resize', positionMenu)
watch(isOpen, positionMenu, { flush: 'post' })

function positionMenu() {
  const anchor = switcherRef.value
  const menu = menuRef.value
  if (!isOpen.value || !anchor || !menu) return

  const { clientWidth, clientHeight } = document.documentElement
  const { left, right, top, bottom } = anchor.getBoundingClientRect()
  const gap = 8
  const width = menu.offsetWidth
  const idealLeft = props.sidebar ? left : right - width
  const clampedLeft = Math.max(gap, Math.min(idealLeft, clientWidth - width - gap))
  const above = top - gap * 2
  const below = clientHeight - bottom - gap * 2
  const height = menu.scrollHeight + menu.offsetHeight - menu.clientHeight
  const preferredSpace = props.sidebar ? above : below
  openAbove.value = preferredSpace >= height ? Boolean(props.sidebar) : above > below
  menuStyle.value = {
    left: `${clampedLeft - left}px`,
    maxHeight: `${Math.max(0, openAbove.value ? above : below)}px`,
  }
}

function toggleDropdown() {
  isOpen.value = !isOpen.value
}

function closeDropdown() {
  isOpen.value = false
}

function onEscape(event: KeyboardEvent) {
  if (!isOpen.value) return
  event.stopPropagation()
  event.preventDefault()
  closeDropdown()
  triggerRef.value?.focus()
}

function selectMode(mode: ThemeMode) {
  setThemeMode(mode)
  closeDropdown()
  triggerRef.value?.focus()
}
</script>

<style scoped>
.theme-mode-option[aria-pressed="true"] {
  @apply bg-gray-100 dark:bg-dark-700;
}

:global(:is(html[data-theme="apple"], html[data-glass]) .theme-mode-option[aria-pressed="true"]) {
  background-color: color-mix(in srgb, var(--ui-primary) 14%, transparent);
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 0.2s, transform 0.2s;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

@media (prefers-reduced-motion: reduce) {
  .dropdown {
    animation: none;
    transition: none;
  }
}

@media (max-width: 767px), (hover: none) and (pointer: coarse) {
  .theme-mode-trigger {
    min-width: 44px;
    min-height: 44px;
  }
}
</style>
