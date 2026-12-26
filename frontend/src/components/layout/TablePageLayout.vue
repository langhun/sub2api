<template>
  <div class="table-page-layout" :class="{ 'mobile-mode': isMobile }">
    <!-- 固定区域：操作按钮 -->
    <div v-if="$slots.actions" class="layout-section-fixed">
      <slot name="actions" />
    </div>

    <!-- 固定区域：搜索和过滤器 -->
    <div v-if="$slots.filters" class="layout-section-fixed table-toolbar-surface">
      <slot name="filters" />
    </div>

    <!-- 滚动区域：表格 -->
    <div class="layout-section-scrollable">
      <div class="card table-scroll-container">
        <slot name="table" />
      </div>
    </div>

    <!-- 固定区域：分页器 -->
    <div v-if="$slots.pagination" class="layout-section-fixed">
      <slot name="pagination" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

const isMobile = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth < 1024
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

<style scoped>
/* 桌面端：Flexbox 布局 */
.table-page-layout {
  @apply flex min-w-0 max-w-full flex-col gap-4;
  height: calc(100vh - 64px - 4rem); /* 减去 header + lg:p-8 的上下padding */
}

.layout-section-fixed {
  @apply min-w-0 max-w-full flex-shrink-0;
}

/* 统一筛选与操作工具栏表面：与其他页面（我的订单、用量明细、赠送统计）的卡片容器层级保持一致 */
.table-toolbar-surface {
  @apply relative z-20 rounded-2xl border border-gray-200/80 bg-white/95 p-3.5 shadow-sm dark:border-dark-700/80 dark:bg-dark-800/85 sm:p-4;
}

.layout-section-scrollable {
  @apply flex min-h-0 w-full min-w-0 max-w-full flex-1 flex-col;
}

/* 表格滚动容器 - 增强版表体滚动方案 */
.table-scroll-container {
  @apply flex h-full min-w-0 max-w-full flex-col overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm dark:border-dark-700 dark:bg-dark-800;
}

.table-scroll-container :deep(.table-wrapper) {
  @apply flex min-h-0 w-full min-w-0 max-w-full flex-1 overflow-x-auto overflow-y-auto;
  /* 确保横向滚动条显示在最底部 */
  scrollbar-gutter: stable;
}

.table-scroll-container :deep(table) {
  @apply w-full;
  min-width: max-content; /* 关键：确保表格宽度根据内容撑开，从而触发横向滚动 */
  display: table; /* 使用标准 table 布局以支持 sticky 列 */
}

.table-scroll-container :deep(thead) {
  @apply bg-gray-50/80 dark:bg-dark-800/80 backdrop-blur-sm;
}

.table-scroll-container :deep(tbody) {
  /* 保持默认 table-row-group 显示，不使用 block */
}

.table-scroll-container :deep(th) {
  @apply px-5 py-4 text-left text-sm font-medium text-gray-600 dark:text-dark-300 border-b border-gray-200 dark:border-dark-700;
}

.table-scroll-container :deep(td) {
  @apply px-5 py-4 text-sm text-gray-700 dark:text-gray-300 border-b border-gray-100 dark:border-dark-800;
}

/* 移动端：恢复正常滚动 */
.table-page-layout.mobile-mode .table-scroll-container {
  @apply h-auto max-w-full overflow-hidden border-none bg-transparent shadow-none;
}

.table-page-layout.mobile-mode {
  /* The desktop viewport calculation must not constrain stacked mobile
     filters, cards, and pagination. Let the document grow naturally. */
  height: auto;
  min-height: 0;
}

.table-page-layout.mobile-mode .layout-section-scrollable {
  @apply min-h-fit w-full min-w-0 max-w-full flex-none;
}

.table-page-layout.mobile-mode .table-scroll-container :deep(table) {
  @apply flex-none;
  display: table;
  min-width: max-content;
}

/* Mobile card rows must shrink their value column instead of expanding the
   page when a cell contains badges, progress bars, or long status text. */
.table-page-layout.mobile-mode .table-scroll-container :deep([data-field]) {
  min-width: 0;
  max-width: 100%;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.table-page-layout.mobile-mode .table-scroll-container :deep([data-field] > :first-child) {
  min-width: 0;
  max-width: 100%;
  flex: 0 1 auto;
}

.table-page-layout.mobile-mode .table-scroll-container :deep([data-field] > :last-child) {
  min-width: 0;
  max-width: 100%;
  flex: 1 1 8rem;
  overflow-wrap: anywhere;
}
</style>
