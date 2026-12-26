<template>
  <div class="relative flex min-h-screen flex-col bg-transparent">
    <BrandHomeHeader
      badge="Portal"
      :anchors="[
        { label: '控制面能力', href: '#portal-capabilities' },
        { label: '接入流程', href: '#portal-steps' },
        { label: '服务边界', href: '#portal-boundaries' },
      ]"
    />

    <main class="relative z-10 flex-1 px-4 py-10 sm:px-6 sm:py-14" data-glass-content>
      <div class="mx-auto max-w-6xl space-y-10">
        <!-- Hero -->
        <section class="card p-6 sm:p-10 lg:p-12">
          <div class="grid items-center gap-10 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,0.9fr)]">
            <div class="space-y-5">
              <span class="badge badge-primary">统一控制面 · 透明规则与可追踪记录</span>
              <h1 class="text-4xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-5xl">
                一个入口，管理全部智能模型接入。
              </h1>
              <p class="max-w-xl text-base leading-relaxed text-gray-600 dark:text-dark-300">
                为个人开发者与研发团队打造的统一工作空间：账号权限、分组额度、请求日志与账单核对同屏可见，服务边界与费用规则透明公开。
              </p>
              <div class="flex flex-wrap items-center gap-3 pt-1">
                <router-link :to="consolePath" class="btn btn-primary px-6 py-3">
                  {{ isAuthenticated ? '进入控制台' : '免费创建账号' }}
                  <Icon name="arrowRight" size="sm" :stroke-width="2" />
                </router-link>
                <a :href="docUrl" target="_blank" rel="noopener noreferrer" class="btn btn-secondary px-6 py-3">
                  阅读接入文档
                </a>
              </div>
            </div>

            <!-- Clarity Summary Panel -->
            <div class="portal-sub rounded-2xl p-6 space-y-4">
              <div class="flex items-center justify-between">
                <span class="text-sm font-semibold text-gray-900 dark:text-white">运行与治理概览</span>
                <span class="badge badge-success">7 × 24 × 365</span>
              </div>
              <p class="text-xs leading-relaxed text-gray-600 dark:text-dark-400">
                统一控制面持续记录每一次访问、消耗与限额提醒，所有接入行为皆可审计、可追溯。
              </p>
              <div class="flex flex-wrap gap-2">
                <span class="badge badge-gray">透明账单</span>
                <span class="badge badge-gray">高并发访问</span>
                <span class="badge badge-gray">多客户端兼容</span>
                <span class="badge badge-gray">按量计费</span>
              </div>
              <div class="grid grid-cols-2 gap-3 pt-2">
                <div v-for="m in metrics" :key="m.label" class="card p-3.5">
                  <div class="text-xl font-bold tabular-nums text-gray-900 dark:text-white">{{ m.value }}</div>
                  <div class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">{{ m.label }}</div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 6-Card Control Plane Grid -->
        <section id="portal-capabilities" class="space-y-5">
          <div>
            <p class="text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">Control Plane</p>
            <h2 class="mt-1 text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">
              一个控制面 — 从模型调用到账单核对
            </h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-dark-400">账号权限、配额上限、请求明细与支持通道全部收拢在同一控制台内。</p>
          </div>

          <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            <article v-for="cap in capabilities" :key="cap.title" class="card p-6">
              <div class="mb-3 flex h-10 w-10 items-center justify-center rounded-xl bg-primary-100 text-primary-600 dark:bg-primary-900/30 dark:text-primary-400">
                <Icon :name="cap.icon" size="md" />
              </div>
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ cap.title }}</h3>
              <p class="mt-1.5 text-sm leading-relaxed text-gray-600 dark:text-dark-400">{{ cap.desc }}</p>
            </article>
          </div>
        </section>

        <!-- 3-Step Onboarding -->
        <section id="portal-steps" class="card p-6 sm:p-8">
          <div class="mb-6">
            <h2 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">注册、确认权限、按指引配置 — 几分钟上线</h2>
          </div>
          <div class="grid gap-4 md:grid-cols-3">
            <div v-for="(step, idx) in steps" :key="step.title" class="portal-sub rounded-2xl p-5">
              <span class="badge badge-primary mb-3 font-mono">0{{ idx + 1 }}</span>
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ step.title }}</h3>
              <p class="mt-1.5 text-sm text-gray-600 dark:text-dark-400">{{ step.desc }}</p>
            </div>
          </div>
        </section>

        <!-- Service Boundaries -->
        <section id="portal-boundaries" class="space-y-5">
          <div>
            <h2 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">费用、用量与安全边界公开透明</h2>
            <p class="mt-1 text-sm text-gray-600 dark:text-dark-400">上线前清晰了解规则，减少团队协作与对账成本。</p>
          </div>
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <article v-for="b in boundaries" :key="b.title" class="card p-5">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ b.title }}</h3>
              <p class="mt-2 text-xs leading-relaxed text-gray-600 dark:text-dark-400">{{ b.desc }}</p>
            </article>
          </div>
        </section>
      </div>
    </main>

    <BrandHomeFooter />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore, useAuthStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import BrandHomeHeader from './components/BrandHomeHeader.vue'
import BrandHomeFooter from './components/BrandHomeFooter.vue'
import Icon from '@/components/icons/Icon.vue'

const appStore = useAppStore()
const authStore = useAuthStore()

const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const isAuthenticated = computed(() => authStore.isAuthenticated)
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))

const metrics = [
  { value: '40+', label: '可用模型与通道配置' },
  { value: '3 种', label: '对话 / 消息 / 生成协议' },
  { value: '6+', label: '主流客户端接入指引' },
  { value: 'ms 级', label: '网关额外转发开销' },
]

const capabilities = [
  { icon: 'grid' as const, title: '统一服务门户', desc: '常见智能开发工具与 SDK 的配置指引集中在同一控制台，无需四处翻找。' },
  { icon: 'swap' as const, title: '可用性智能路由', desc: '综合健康状态、剩余配额与响应延迟动态调度，异常时自动回退至健康上游。' },
  { icon: 'chart' as const, title: '用量明细与配额', desc: '按项目或成员拆分 API Key，实时记录 Token、缓存命中与费用消耗。' },
  { icon: 'shield' as const, title: '权限治理与审计', desc: '支持分组白名单、IP 限制与操作审计，满足个人与团队的规范化管理。' },
  { icon: 'server' as const, title: '单次请求可观测', desc: '耗时、状态码、模型与扣费逐笔可查，排查异常与成本波动一目了然。' },
  { icon: 'book' as const, title: '开箱客户端指南', desc: '覆盖 Claude Code、Codex、Cursor 等常用工具，一键复制即可跑通。' },
]

const steps = [
  { title: '注册并登录控制台', desc: '创建账户后即可进入统一仪表盘，查看可用模型分组与服务状态。' },
  { title: '确认分组与密钥权限', desc: '为不同环境生成独立 API Key，设置配额上限与有效期。' },
  { title: '按文档完成客户端接入', desc: '复制网关 Base URL 与密钥填入客户端，即可实时监测用量与成本。' },
]

const boundaries = [
  { title: '服务边界', desc: '公开首页展示平台能力概览，实际可用模型与分组权限以登录控制台配置为准。' },
  { title: '费用边界', desc: '按实际请求 Token 与分组倍率透明计费，所有扣费记录可在用量页实时核对。' },
  { title: '订单与退款', desc: '订单状态、到账金额与赠送明细全程留痕，清晰可查。' },
  { title: '安全与风控', desc: '严格保护 API Key 与账户安全，支持 2FA、Passkey 与异常流量防护。' },
]
</script>

<style scoped>
.portal-sub {
  background: var(--ui-subglass, rgb(255 255 255 / 56%));
  border: 1px solid var(--ui-border-soft, rgb(29 29 31 / 7%));
}
</style>
