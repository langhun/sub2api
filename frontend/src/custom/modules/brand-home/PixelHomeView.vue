<template>
  <div class="pixel-home relative flex min-h-screen flex-col">
    <a class="av-skip-link" href="#av-main">跳至主要内容</a>

    <header class="av-header sticky top-3 z-30 mx-3 sm:mx-5">
      <nav class="av-nav mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-3 sm:px-6" aria-label="主导航">
        <a class="av-brand flex min-w-0 items-center gap-3" href="/" :aria-label="`${siteName} 首页`">
          <SiteLogo :src="appStore.siteLogo" class="av-brand-mark h-9 w-9 shrink-0 rounded-xl object-contain" alt="" />
          <span class="truncate text-base font-semibold tracking-tight">{{ siteName }}</span>
          <span class="hidden rounded-md border border-current/15 px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase tracking-widest opacity-70 sm:inline">Pixel</span>
        </a>

        <div class="hidden items-center gap-1 md:flex">
          <a class="btn btn-ghost btn-sm" href="#av-features">核心能力</a>
          <a class="btn btn-ghost btn-sm" href="#av-models">支持模型</a>
          <a class="btn btn-ghost btn-sm" href="#av-quickstart">快速接入</a>
        </div>

        <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
          <LocaleSwitcher />
          <ThemeSwitcher />
          <a class="btn btn-primary btn-sm rounded-full px-4" :href="consolePath">
            进入控制台
            <Icon name="arrowRight" size="xs" :stroke-width="2" />
          </a>
        </div>
      </nav>
    </header>

    <main id="av-main" class="relative z-10 flex-1 px-4 py-10 sm:px-6 sm:py-14" data-glass-content>
      <div class="mx-auto max-w-6xl space-y-10">
        <!-- Hero -->
        <section class="card av-hero-card overflow-hidden p-6 sm:p-10 lg:p-12" aria-labelledby="av-hero-title">
          <div class="grid items-center gap-10 lg:grid-cols-[minmax(0,1.02fr)_minmax(0,0.98fr)]">
            <div class="space-y-6">
              <div class="inline-flex items-center gap-2 rounded-full border border-current/10 bg-white/55 px-3.5 py-1.5 text-xs font-medium dark:bg-white/10">
                <span class="av-pixel-dot" aria-hidden="true"></span>
                <span>AI API 网关已就绪 · Pixel Grid Edition</span>
              </div>

              <h1 id="av-hero-title" class="text-4xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-5xl">
                一个 API，<span class="av-accent">统一调用</span>多种 AI 模型
              </h1>

              <p class="max-w-xl text-base leading-relaxed text-gray-600 dark:text-dark-300">
                一个 API 密钥，统一调用 Claude、GPT、Gemini 等模型。{{ siteName }} 自动完成上游调度、会话保持与用量统计，让接入更简单，运行更稳定。
              </p>

              <div class="flex flex-wrap items-center gap-3">
                <a class="btn btn-primary px-6 py-3" :href="consolePath">
                  开始使用
                  <Icon name="arrowRight" size="sm" :stroke-width="2" />
                </a>
                <a class="btn btn-secondary px-6 py-3" href="#av-quickstart">
                  查看接入方式
                </a>
              </div>

              <div class="grid grid-cols-3 gap-3 pt-2" aria-label="平台优势">
                <div class="av-subtile rounded-xl p-3">
                  <strong class="block font-mono text-base font-bold text-gray-900 dark:text-white">1 API</strong>
                  <span class="text-xs text-gray-500 dark:text-dark-400">统一接入入口</span>
                </div>
                <div class="av-subtile rounded-xl p-3">
                  <strong class="block font-mono text-base font-bold text-gray-900 dark:text-white">Multi</strong>
                  <span class="text-xs text-gray-500 dark:text-dark-400">多上游智能调度</span>
                </div>
                <div class="av-subtile rounded-xl p-3">
                  <strong class="block font-mono text-base font-bold text-gray-900 dark:text-white">Usage</strong>
                  <span class="text-xs text-gray-500 dark:text-dark-400">按实际用量计费</span>
                </div>
              </div>
            </div>

            <!-- Pixel-Accented Glass Terminal -->
            <div class="space-y-3" aria-label="DaiGua API 请求示意">
              <div class="flex flex-wrap justify-between gap-2">
                <span class="badge badge-primary font-mono text-[11px]">ROUTE · UPSTREAM / OK</span>
                <span class="badge badge-success font-mono text-[11px]">STATUS · 200 OK</span>
              </div>

              <div class="av-terminal overflow-hidden rounded-2xl">
                <div class="av-terminal-topbar flex items-center justify-between px-4 py-3">
                  <span class="flex items-center gap-2" aria-hidden="true">
                    <i class="h-2.5 w-2.5 rounded-full bg-rose-400"></i>
                    <i class="h-2.5 w-2.5 rounded-full bg-amber-400"></i>
                    <i class="h-2.5 w-2.5 rounded-full bg-emerald-400"></i>
                  </span>
                  <span class="font-mono text-xs text-slate-300">{{ siteName }} Terminal</span>
                  <span class="w-10"></span>
                </div>
                <div class="space-y-1.5 px-5 py-5 font-mono text-xs leading-relaxed text-slate-200 sm:text-sm" aria-hidden="true">
                  <p><span class="text-emerald-400">$</span> curl -X POST /v1/chat/completions</p>
                  <p class="text-slate-400">&gt; model: gpt-5</p>
                  <p class="text-slate-400">&gt; stream: true</p>
                  <p class="text-sky-300"># routing to healthy upstream...</p>
                  <p><span class="rounded bg-emerald-500/20 px-1.5 py-0.5 text-emerald-300">200 OK</span> <span class="text-amber-300">{ "content": "Hello!" }</span></p>
                  <p><span class="text-emerald-400">$</span> ready<span class="av-cursor"></span></p>
                </div>
              </div>
            </div>
          </div>

          <!-- Value Strip -->
          <div class="mt-8 grid gap-3 border-t border-gray-200/60 pt-6 dark:border-dark-700/60 sm:grid-cols-2 lg:grid-cols-4" aria-label="平台能力摘要">
            <div class="av-subtile flex items-center gap-3 rounded-xl px-4 py-3">
              <span class="av-pixel-badge">01</span>
              <div>
                <strong class="block text-sm font-semibold text-gray-900 dark:text-white">一键接入</strong>
                <span class="text-xs text-gray-500 dark:text-dark-400">兼容主流接口</span>
              </div>
            </div>
            <div class="av-subtile flex items-center gap-3 rounded-xl px-4 py-3">
              <span class="av-pixel-badge">02</span>
              <div>
                <strong class="block text-sm font-semibold text-gray-900 dark:text-white">会话保持</strong>
                <span class="text-xs text-gray-500 dark:text-dark-400">上下文自然延续</span>
              </div>
            </div>
            <div class="av-subtile flex items-center gap-3 rounded-xl px-4 py-3">
              <span class="av-pixel-badge">03</span>
              <div>
                <strong class="block text-sm font-semibold text-gray-900 dark:text-white">透明用量</strong>
                <span class="text-xs text-gray-500 dark:text-dark-400">额度清晰可控</span>
              </div>
            </div>
            <div class="av-subtile flex items-center gap-3 rounded-xl px-4 py-3">
              <span class="av-pixel-badge">04</span>
              <div>
                <strong class="block text-sm font-semibold text-gray-900 dark:text-white">稳定调度</strong>
                <span class="text-xs text-gray-500 dark:text-dark-400">上游自动切换</span>
              </div>
            </div>
          </div>
        </section>

        <!-- Features -->
        <section id="av-features" class="space-y-5" aria-labelledby="av-feature-title">
          <div class="space-y-1">
            <p class="font-mono text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">Core Features</p>
            <h2 id="av-feature-title" class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">统一接口，稳定连接多种 AI 模型</h2>
            <p class="text-sm text-gray-600 dark:text-dark-400">从第一次请求到团队用量管理，{{ siteName }} 把分散的模型能力收进一个清晰、可靠的入口。</p>
          </div>

          <div class="grid gap-5 md:grid-cols-3">
            <article class="card p-6">
              <span class="mb-4 inline-flex rounded-lg bg-primary-100 px-2.5 py-1 font-mono text-xs font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">01</span>
              <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">统一 API，少写重复代码</h3>
              <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-400">获取一个 API 密钥，即可调用所有已接入模型。减少多套 SDK、鉴权和账单带来的维护成本。</p>
            </article>
            <article class="card p-6">
              <span class="mb-4 inline-flex rounded-lg bg-emerald-100 px-2.5 py-1 font-mono text-xs font-bold text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">02</span>
              <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">智能调度，稳定响应</h3>
              <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-400">多个上游账号自动切换和负载均衡。健康状态实时参与调度，让单点波动不再打断工作流。</p>
            </article>
            <article class="card p-6">
              <span class="mb-4 inline-flex rounded-lg bg-amber-100 px-2.5 py-1 font-mono text-xs font-bold text-amber-700 dark:bg-amber-900/30 dark:text-amber-300">03</span>
              <h3 class="mb-2 text-lg font-semibold text-gray-900 dark:text-white">按量计费，用量透明</h3>
              <p class="text-sm leading-relaxed text-gray-600 dark:text-dark-400">按实际使用量计费，支持额度控制与团队用量查看。每一次调用都清晰可追踪，更容易管理成本。</p>
            </article>
          </div>
        </section>

        <!-- Models -->
        <section id="av-models" class="card p-6 sm:p-8" aria-labelledby="av-model-title">
          <div class="grid items-center gap-6 lg:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)]">
            <div class="space-y-3">
              <p class="font-mono text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">Model Hub</p>
              <h2 id="av-model-title" class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">已支持的 AI 模型</h2>
              <p class="text-sm text-gray-600 dark:text-dark-400">在同一套调用方式中选择合适的模型，让产品更灵活，也让不同任务各得其所。</p>
              <div class="pt-1">
                <a class="btn btn-secondary btn-sm" :href="consolePath">
                  查看可用模型
                  <Icon name="arrowRight" size="xs" />
                </a>
              </div>
            </div>

            <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3" aria-label="已支持的模型平台">
              <div v-for="model in supportedModels" :key="model.name" class="av-subtile flex items-center gap-3 rounded-xl px-4 py-3">
                <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-100 font-mono text-sm font-bold text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">{{ model.mark }}</span>
                <div class="min-w-0">
                  <strong class="block truncate text-sm font-semibold text-gray-900 dark:text-white">{{ model.name }}</strong>
                  <span class="font-mono text-[10px] tracking-wider text-gray-500 dark:text-dark-400">{{ model.tag }}</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- Quickstart -->
        <section id="av-quickstart" class="card p-6 sm:p-8" aria-labelledby="av-quickstart-title">
          <div class="mb-6 space-y-1">
            <p class="font-mono text-xs font-semibold uppercase tracking-widest text-primary-600 dark:text-primary-400">Quick Start</p>
            <h2 id="av-quickstart-title" class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">三步完成接入</h2>
            <p class="text-sm text-gray-600 dark:text-dark-400">把时间花在产品上，而不是重复配置不同模型供应商。</p>
          </div>

          <div class="mb-6 grid gap-4 md:grid-cols-3">
            <article class="av-subtile rounded-xl p-4">
              <span class="font-mono text-xs font-bold text-primary-600 dark:text-primary-400">STEP 01</span>
              <h3 class="mt-1 font-semibold text-gray-900 dark:text-white">创建账号</h3>
              <p class="mt-1 text-xs leading-relaxed text-gray-600 dark:text-dark-400">登录 {{ siteName }} 控制台，完成基础账户设置。</p>
            </article>
            <article class="av-subtile rounded-xl p-4">
              <span class="font-mono text-xs font-bold text-primary-600 dark:text-primary-400">STEP 02</span>
              <h3 class="mt-1 font-semibold text-gray-900 dark:text-white">获取密钥</h3>
              <p class="mt-1 text-xs leading-relaxed text-gray-600 dark:text-dark-400">创建 API 密钥，并为不同项目设置独立额度。</p>
            </article>
            <article class="av-subtile rounded-xl p-4">
              <span class="font-mono text-xs font-bold text-primary-600 dark:text-primary-400">STEP 03</span>
              <h3 class="mt-1 font-semibold text-gray-900 dark:text-white">发送请求</h3>
              <p class="mt-1 text-xs leading-relaxed text-gray-600 dark:text-dark-400">替换请求地址与密钥，即可开始调用模型。</p>
            </article>
          </div>

          <div class="grid items-center gap-5 lg:grid-cols-[minmax(0,0.85fr)_minmax(0,1.15fr)]">
            <div class="space-y-2">
              <strong class="block text-base font-semibold text-gray-900 dark:text-white">熟悉的请求方式，更少的接入负担</strong>
              <p class="text-sm text-gray-600 dark:text-dark-400">保留已有开发习惯，用统一入口连接所需模型。</p>
            </div>
            <div class="av-code overflow-x-auto rounded-2xl p-4 font-mono text-xs leading-6 text-slate-200" role="img" aria-label="DaiGua API curl 请求示例"><pre class="m-0 bg-transparent p-0 shadow-none">curl {{ apiOrigin }}/v1/chat/completions \
  -H "Authorization: Bearer $DAIGUA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-5",
    "messages": [...]
  }'</pre></div>
          </div>
        </section>

        <!-- Bottom CTA -->
        <section class="card p-8 text-center sm:p-10" aria-labelledby="av-cta-title">
          <h2 id="av-cta-title" class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white sm:text-3xl">从一个 API 开始调用多种模型</h2>
          <p class="mx-auto mt-2 max-w-xl text-sm text-gray-600 dark:text-dark-400">从一个 API 密钥开始，把多个模型带进你的下一次构建。</p>
          <div class="mt-6 flex flex-wrap justify-center gap-3">
            <a class="btn btn-primary px-7 py-3" :href="consolePath">
              进入 {{ siteName }} 控制台
              <Icon name="arrowRight" size="sm" :stroke-width="2" />
            </a>
            <a class="btn btn-secondary px-6 py-3" href="/docs" target="_blank" rel="noopener noreferrer">
              开发文档
            </a>
          </div>
        </section>
      </div>
    </main>

    <footer class="av-footer relative z-10 border-t border-gray-200/50 px-6 py-8 dark:border-dark-800/50">
      <div class="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 text-sm text-gray-500 dark:text-dark-400 sm:flex-row">
        <div>
          <strong class="text-gray-900 dark:text-white">{{ siteName }}</strong>
          <span class="ml-2">多模型 AI API 服务</span>
        </div>
        <div class="flex flex-wrap items-center gap-4">
          <a href="#av-features" class="hover:text-gray-900 dark:hover:text-white">核心能力</a>
          <a href="#av-models" class="hover:text-gray-900 dark:hover:text-white">支持模型</a>
          <a href="#av-quickstart" class="hover:text-gray-900 dark:hover:text-white">快速接入</a>
          <a href="/docs" target="_blank" rel="noopener noreferrer" class="hover:text-gray-900 dark:hover:text-white">开发文档</a>
        </div>
        <div>&copy; {{ currentYear }} {{ siteName }}</div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore, useAuthStore } from '@/stores'
import { getCopyrightYear, resolveSiteName } from '@/custom/branding'
import SiteLogo from '@/custom/modules/brand-identity/SiteLogo.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeSwitcher from '@/custom/modules/apple-theme/ThemeSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => resolveSiteName(appStore.siteName))
const currentYear = getCopyrightYear()
const consolePath = computed(() => {
  if (!authStore.isAuthenticated) return '/login'
  return authStore.isAdmin ? '/admin/dashboard' : '/dashboard'
})
const apiOrigin = computed(() => typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin)

const supportedModels = [
  { mark: 'C', name: 'Claude', tag: 'SUPPORTED' },
  { mark: 'G', name: 'GPT', tag: 'SUPPORTED' },
  { mark: 'G', name: 'Gemini', tag: 'SUPPORTED' },
  { mark: 'A', name: 'Antigravity', tag: 'SUPPORTED' },
  { mark: 'D', name: 'DeepSeek', tag: 'SUPPORTED' },
  { mark: '+', name: '更多模型', tag: '持续接入' },
]
</script>

<style scoped>
.pixel-home {
  background: transparent;
}

.av-skip-link {
  position: fixed;
  top: 12px;
  left: 12px;
  z-index: 100;
  padding: 8px 14px;
  border-radius: 10px;
  background: var(--ui-surface-strong, #fff);
  color: var(--ui-text, #1d1d1f);
  transform: translateY(-180%);
}

.av-skip-link:focus {
  transform: translateY(0);
}

.av-header {
  border-radius: 20px;
  border: 1px solid var(--ui-border-soft, rgb(229 231 235 / 60%));
  background: var(--ui-nav-surface, rgb(255 255 255 / 72%));
  box-shadow: var(--ui-shadow, 0 8px 28px rgb(15 23 42 / 7%));
  backdrop-filter: var(--ui-nav-filter, blur(24px));
  -webkit-backdrop-filter: var(--ui-nav-filter, blur(24px));
}

/* 保留克制的像素点阵质感，融于 Apple Liquid Glass 材质之内 */
.av-hero-card {
  background-image: radial-gradient(color-mix(in srgb, var(--ui-primary, #0071e3) 14%, transparent) 1px, transparent 1px);
  background-size: 18px 18px;
}

.av-accent {
  color: var(--ui-primary-text, var(--ui-primary, #0071e3));
}

.av-pixel-dot {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  background: var(--ui-primary, #0071e3);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--ui-primary, #0071e3) 20%, transparent);
}

.av-pixel-badge {
  display: inline-flex;
  height: 32px;
  width: 32px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: color-mix(in srgb, var(--ui-primary, #0071e3) 13%, transparent);
  color: var(--ui-primary-text, var(--ui-primary, #0071e3));
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  font-weight: 700;
}

.av-subtile {
  background: var(--ui-subglass, rgb(255 255 255 / 56%));
  border: 1px solid var(--ui-border-soft, rgb(29 29 31 / 7%));
}

.av-terminal,
.av-code {
  background: rgb(16 24 38 / 92%);
  border: 1px solid rgb(255 255 255 / 12%);
  box-shadow: 0 18px 40px rgb(15 23 42 / 24%);
}

.av-terminal-topbar {
  background: rgb(255 255 255 / 5%);
  border-bottom: 1px solid rgb(255 255 255 / 8%);
}

.av-code pre {
  background: transparent !important;
  color: inherit !important;
  box-shadow: none !important;
}

.av-cursor {
  display: inline-block;
  width: 7px;
  height: 13px;
  margin-left: 4px;
  vertical-align: middle;
  background: #34d399;
  animation: av-blink 1s step-end infinite;
}

@keyframes av-blink {
  50% { opacity: 0; }
}

@media (prefers-reduced-motion: reduce) {
  .av-cursor { animation: none; }
}
</style>
