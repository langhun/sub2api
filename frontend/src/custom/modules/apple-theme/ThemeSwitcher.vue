<template>
  <div class="relative inline-block" @keydown.esc.stop.prevent="closeDropdownAndFocusTrigger">
    <button
      ref="triggerRef"
      @click.stop="toggleDropdown"
      class="btn-ghost btn-icon focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2 dark:focus-visible:ring-offset-dark-800"
      :aria-label="t('theme.toggle')"
      :aria-expanded="isOpen"
    >
      <Icon v-if="effectiveMode === 'dark'" name="moon" size="md" />
      <Icon v-else name="sun" size="md" />
    </button>

    <!-- Dropdown -->
    <Transition name="dropdown">
      <div
        v-if="isOpen"
        v-click-outside="closeDropdown"
        class="dropdown absolute right-0 top-full mt-2 w-56 max-w-[calc(100vw-1rem)]"
        role="group"
        :aria-label="t('theme.modeLabel')"
      >
        <div class="px-3 py-2 text-xs font-semibold text-gray-500 dark:text-dark-400">
          {{ t('theme.modeLabel') }}
        </div>

        <button
          v-for="mode in themeModes"
          :key="mode.value"
          @click="selectMode(mode.value)"
          class="dropdown-item focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary-500"
          :aria-pressed="themeMode === mode.value"
          :class="{ 'bg-gray-100 dark:bg-dark-700': themeMode === mode.value }"
        >
          <Icon :name="mode.icon" size="sm" />
          <span>{{ t(mode.label) }}</span>
          <Icon
            v-if="themeMode === mode.value"
            name="check"
            size="sm"
            class="ml-auto text-primary-600 dark:text-primary-400"
          />
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useTheme, type ThemeMode } from './useTheme'

const { t } = useI18n()
const { themeMode, effectiveMode, setThemeMode } = useTheme()

const isOpen = ref(false)
const triggerRef = ref<HTMLButtonElement | null>(null)

const themeModes = [
  { value: 'light' as ThemeMode, label: 'theme.modeLight', icon: 'sun' as const },
  { value: 'dark' as ThemeMode, label: 'theme.modeDark', icon: 'moon' as const },
  { value: 'auto' as ThemeMode, label: 'theme.modeAuto', icon: 'globe' as const },
  { value: 'time' as ThemeMode, label: 'theme.modeTime', icon: 'clock' as const },
]

function toggleDropdown() {
  isOpen.value = !isOpen.value
}

function closeDropdown() {
  isOpen.value = false
}

function closeDropdownAndFocusTrigger() {
  if (!isOpen.value) return
  closeDropdown()
  triggerRef.value?.focus()
}

function selectMode(mode: ThemeMode) {
  setThemeMode(mode)
  closeDropdown()
}

// Click outside directive
interface ClickOutsideHTMLElement extends HTMLElement {
  _clickOutside?: (event: MouseEvent) => void
}

const vClickOutside = {
  mounted(el: ClickOutsideHTMLElement, binding: { value: () => void }) {
    el._clickOutside = (event: MouseEvent) => {
      if (!(el === event.target || el.contains(event.target as Node))) {
        binding.value()
      }
    }
    document.addEventListener('click', el._clickOutside)
  },
  unmounted(el: ClickOutsideHTMLElement) {
    if (el._clickOutside) {
      document.removeEventListener('click', el._clickOutside)
    }
  },
}
</script>

<style scoped>
.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 0.2s, transform 0.2s;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
</style>
