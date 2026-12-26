<template>
  <div class="pixel-home">
    <a class="av-skip-link" href="#av-main">{{ bi('跳至主要内容', 'Skip to main content') }}</a>

    <!-- Floating Apple-Pixel Header -->
    <header class="av-header">
      <nav class="av-shell av-nav" :aria-label="bi('主导航', 'Primary navigation')">
        <a class="av-brand" href="/" :aria-label="bi(`${siteName} 首页`, `${siteName} Home`)">
          <SiteLogo :src="appStore.siteLogo" class="av-brand-mark" alt="" />
          <span>{{ siteName }}</span>
        </a>

        <div class="av-nav-links">
          <a class="av-nav-link" href="#av-features">{{ bi('核心能力', 'Features') }}</a>
          <a class="av-nav-link" href="#av-models">{{ bi('支持模型', 'Models') }}</a>
          <a class="av-nav-link" href="#av-quickstart">{{ bi('快速接入', 'Quick Start') }}</a>
        </div>

        <div class="av-nav-actions">
          <LocaleSwitcher />
          <ThemeSwitcher />
          <a class="av-button av-button-primary" :href="consolePath">
            {{ bi('进入控制台', 'Open Console') }}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M5 12h14M13 6l6 6-6 6" />
            </svg>
          </a>
        </div>
      </nav>
    </header>

    <main id="av-main">
      <!-- Hero with tactile pixel spark clusters & floating telemetry cards -->
      <section class="av-shell av-hero" aria-labelledby="av-hero-title">
        <div class="av-hero-copy">
          <div class="av-eyebrow">
            <span class="av-status-dot" aria-hidden="true"></span>
            {{ bi('AI API 网关已就绪', 'AI API Gateway Ready') }}
          </div>

          <h1 id="av-hero-title" class="av-title">
            <template v-if="isZh">
              一个 API，<span class="av-title-accent">统一调用</span>多种 AI 模型
            </template>
            <template v-else>
              One API to <span class="av-title-accent">Unify</span> Every AI Model
            </template>
          </h1>

          <p class="av-lede">
            {{
              bi(
                `一个 API 密钥，统一调用 Claude、GPT、Gemini 等模型。${siteName} 自动完成上游调度、会话保持与用量统计，让接入更简单，运行更稳定。`,
                `One API key to reach Claude, GPT, Gemini, and more. ${siteName} handles upstream routing, sticky sessions, and transparent billing automatically.`,
              )
            }}
          </p>

          <div class="av-hero-actions">
            <a class="av-button av-button-primary" :href="consolePath">
              {{ bi('开始使用', 'Get Started') }}
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M5 12h14M13 6l6 6-6 6" />
              </svg>
            </a>
            <a class="av-button av-button-secondary" href="#av-quickstart">
              {{ bi('查看接入方式', 'View Integration') }}
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="M8 9l3 3-3 3M13 15h3" />
                <rect x="3" y="4" width="18" height="16" rx="2" />
              </svg>
            </a>
          </div>

          <div class="av-proof-row" :aria-label="bi('平台优势', 'Platform highlights')">
            <div class="av-proof">
              <strong>1 API</strong>
              <span>{{ bi('统一接入入口', 'Unified Endpoint') }}</span>
            </div>
            <div class="av-proof">
              <strong>Multi</strong>
              <span>{{ bi('多上游智能调度', 'Smart Upstream Routing') }}</span>
            </div>
            <div class="av-proof">
              <strong>Usage</strong>
              <span>{{ bi('按实际用量计费', 'Pay-as-you-go Metering') }}</span>
            </div>
          </div>
        </div>

        <!-- Pixel Terminal Stage with Floating Glass Badges -->
        <div class="av-hero-visual" :aria-label="bi(`${siteName} API 请求示意`, `${siteName} API request preview`)">
          <div class="av-visual-backdrop" aria-hidden="true"></div>

          <div class="av-float-card av-float-card-route" aria-hidden="true">
            <span class="av-float-icon av-float-icon-teal">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square" stroke-linejoin="miter">
                <path d="M5 7h8M13 7l-3-3M13 7l-3 3M19 17h-8M11 17l3-3M11 17l3 3" />
              </svg>
            </span>
            <span class="av-float-copy">
              <strong>{{ bi('智能路由', 'Smart Routing') }}</strong>
              <span>UPSTREAM / OK</span>
            </span>
          </div>

          <div class="av-terminal-frame">
            <div class="av-terminal">
              <div class="av-terminal-topbar">
                <span class="av-window-dots" aria-hidden="true"><i></i><i></i><i></i></span>
                <span class="av-terminal-title">{{ siteName }} Terminal</span>
              </div>
              <div class="av-terminal-body" aria-hidden="true">
                <p class="av-terminal-line"><span class="av-prompt">$</span><span>curl -X POST /v1/chat/completions</span></p>
                <p class="av-terminal-line muted"><span class="av-prompt">&gt;</span><span>model: gpt-5</span></p>
                <p class="av-terminal-line muted"><span class="av-prompt">&gt;</span><span>stream: true</span></p>
                <p class="av-terminal-line success"><span class="av-prompt">#</span><span>routing to healthy upstream...</span></p>
                <p class="av-terminal-line response"><span>200 OK&nbsp;&nbsp;{ "content": "Hello!" }</span></p>
                <p class="av-terminal-line"><span class="av-prompt">$</span><span>ready<span class="av-cursor"></span></span></p>
              </div>
            </div>
          </div>

          <div class="av-float-card av-float-card-response" aria-hidden="true">
            <span class="av-float-icon av-float-icon-coral">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square" stroke-linejoin="miter">
                <path d="M5 12l4 4L19 6" />
              </svg>
            </span>
            <span class="av-float-copy">
              <strong>{{ bi('请求成功', 'Request Succeeded') }}</strong>
              <span>STATUS / 200</span>
            </span>
          </div>
        </div>
      </section>

      <!-- Value Strip -->
      <div class="av-shell av-value-strip" :aria-label="bi('平台能力摘要', 'Platform capabilities summary')">
        <div class="av-value">
          <span class="av-value-icon av-tone-teal" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square"><path d="M4 7h16v10H4zM8 4v3M16 4v3M8 17v3M16 17v3" /></svg>
          </span>
          <span><strong>{{ bi('一键接入', 'Instant Setup') }}</strong><span>{{ bi('兼容主流接口', 'Standard Protocols') }}</span></span>
        </div>
        <div class="av-value">
          <span class="av-value-icon av-tone-coral" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square"><path d="M4 12a8 8 0 1 0 8-8M4 4v6h6" /></svg>
          </span>
          <span><strong>{{ bi('会话保持', 'Sticky Sessions') }}</strong><span>{{ bi('上下文自然延续', 'Consistent Context') }}</span></span>
        </div>
        <div class="av-value">
          <span class="av-value-icon av-tone-amber" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square"><path d="M5 19V9M12 19V5M19 19v-7" /></svg>
          </span>
          <span><strong>{{ bi('透明用量', 'Clear Metering') }}</strong><span>{{ bi('额度清晰可控', 'Full Cost Control') }}</span></span>
        </div>
        <div class="av-value">
          <span class="av-value-icon av-tone-blue" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square"><path d="M12 3l7 4v5c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V7l7-4zM9 12l2 2 4-5" /></svg>
          </span>
          <span><strong>{{ bi('稳定调度', 'Auto Failover') }}</strong><span>{{ bi('上游自动切换', 'Resilient Pools') }}</span></span>
        </div>
      </div>

      <!-- Features -->
      <section id="av-features" class="av-section av-section-soft" aria-labelledby="av-feature-title">
        <div class="av-shell">
          <div class="av-section-heading">
            <div class="av-kicker">Core Features</div>
            <h2 id="av-feature-title" class="av-section-title">
              {{ bi('统一接口，稳定连接多种 AI 模型', 'One Interface, Reliably Connected to Every Model') }}
            </h2>
            <p class="av-section-desc">
              {{
                bi(
                  `从第一次请求到团队用量管理，${siteName} 把分散的模型能力收进一个清晰、可靠的入口。`,
                  `From your first request to team-wide quota governance, ${siteName} consolidates fragmented providers into one dependable gateway.`,
                )
              }}
            </p>
          </div>

          <div class="av-feature-grid">
            <article class="av-feature-card">
              <span class="av-feature-index">01</span>
              <span class="av-feature-icon av-tone-teal" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square"><path d="M5 5h5v5H5zM14 14h5v5h-5zM14 5h5v5h-5zM5 14h5v5H5zM10 7h4M7 10v4M17 10v4M10 17h4" /></svg>
              </span>
              <h3>{{ bi('统一 API，少写重复代码', 'Unified API, Less Boilerplate') }}</h3>
              <p>{{ bi('获取一个 API 密钥，即可调用所有已接入模型。减少多套 SDK、鉴权和账单带来的维护成本。', 'Issue one API key to call every integrated model without juggling multiple SDKs, credentials, or billing accounts.') }}</p>
            </article>

            <article class="av-feature-card">
              <span class="av-feature-index">02</span>
              <span class="av-feature-icon av-tone-amber" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square"><path d="M4 12h4l2-5 4 10 2-5h4M4 5v14h16" /></svg>
              </span>
              <h3>{{ bi('智能调度，稳定响应', 'Smart Routing, Steady Latency') }}</h3>
              <p>{{ bi('多个上游账号自动切换和负载均衡。健康状态实时参与调度，让单点波动不再打断工作流。', 'Health-aware load balancing across upstream account pools keeps long sessions resilient against single-account rate limits.') }}</p>
            </article>

            <article class="av-feature-card">
              <span class="av-feature-index">03</span>
              <span class="av-feature-icon av-tone-coral" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="square"><path d="M4 6h16v12H4zM7 10h5M7 14h3M16 10v4" /></svg>
              </span>
              <h3>{{ bi('按量计费，用量透明', 'Transparent Usage & Quotas') }}</h3>
              <p>{{ bi('按实际使用量计费，支持额度控制与团队用量查看。每一次调用都清晰可追踪，更容易管理成本。', 'Real-time token and cache accounting with per-key quota controls makes every request auditable and predictable.') }}</p>
            </article>
          </div>
        </div>
      </section>

      <!-- Models -->
      <section id="av-models" class="av-section" aria-labelledby="av-model-title">
        <div class="av-shell av-models-layout">
          <div class="av-models-copy">
            <div class="av-kicker">Model Hub</div>
            <h2 id="av-model-title" class="av-section-title">{{ bi('已支持的 AI 模型', 'Supported AI Models') }}</h2>
            <p>{{ bi('在同一套调用方式中选择合适的模型，让产品更灵活，也让不同任务各得其所。', 'Pick the right model for every task behind a single consistent integration.') }}</p>
            <a class="av-button av-button-secondary" :href="consolePath">
              {{ bi('查看可用模型', 'Explore Available Models') }}
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6" /></svg>
            </a>
          </div>

          <div class="av-model-grid" :aria-label="bi('已支持的模型平台', 'Supported model platforms')">
            <div class="av-model-card">
              <span class="av-model-pixel av-tone-coral" aria-hidden="true">C</span>
              <span class="av-model-copy"><strong>Claude</strong><span>SUPPORTED</span></span>
            </div>
            <div class="av-model-card">
              <span class="av-model-pixel av-tone-teal" aria-hidden="true">G</span>
              <span class="av-model-copy"><strong>GPT</strong><span>SUPPORTED</span></span>
            </div>
            <div class="av-model-card">
              <span class="av-model-pixel av-tone-blue" aria-hidden="true">G</span>
              <span class="av-model-copy"><strong>Gemini</strong><span>SUPPORTED</span></span>
            </div>
            <div class="av-model-card">
              <span class="av-model-pixel av-tone-pink" aria-hidden="true">A</span>
              <span class="av-model-copy"><strong>Antigravity</strong><span>SUPPORTED</span></span>
            </div>
            <div class="av-model-card">
              <span class="av-model-pixel av-tone-amber" aria-hidden="true">+</span>
              <span class="av-model-copy"><strong>{{ bi('更多模型', 'More Models') }}</strong><span>{{ bi('持续接入', 'EXPANDING') }}</span></span>
            </div>
          </div>
        </div>
      </section>

      <!-- Quick Start -->
      <section id="av-quickstart" class="av-section av-section-soft" aria-labelledby="av-quickstart-title">
        <div class="av-shell">
          <div class="av-section-heading">
            <div class="av-kicker">Quick Start</div>
            <h2 id="av-quickstart-title" class="av-section-title">{{ bi('三步完成接入', 'Go Live in Three Steps') }}</h2>
            <p class="av-section-desc">{{ bi('把时间花在产品上，而不是重复配置不同模型供应商。', 'Spend time building your product instead of re-configuring providers.') }}</p>
          </div>

          <div class="av-steps">
            <article class="av-step">
              <span class="av-step-badge">1</span>
              <h3>{{ bi('创建账号', 'Create Account') }}</h3>
              <p>{{ bi(`登录 ${siteName} 控制台，完成基础账户设置。`, `Sign in to the ${siteName} console and check your available groups.`) }}</p>
            </article>
            <article class="av-step">
              <span class="av-step-badge">2</span>
              <h3>{{ bi('获取密钥', 'Generate API Key') }}</h3>
              <p>{{ bi('创建 API 密钥，并为不同项目设置独立额度。', 'Create dedicated API keys with per-project quotas and limits.') }}</p>
            </article>
            <article class="av-step">
              <span class="av-step-badge">3</span>
              <h3>{{ bi('发送请求', 'Send Requests') }}</h3>
              <p>{{ bi('替换请求地址与密钥，即可开始调用模型。', 'Point your Base URL and key to the gateway to start calling models.') }}</p>
            </article>
          </div>

          <div class="av-code-panel">
            <div class="av-code-copy">
              <strong>{{ bi('熟悉的请求方式，更少的接入负担', 'Familiar Requests, Minimal Friction') }}</strong>
              <p>{{ bi('保留已有开发习惯，用统一入口连接所需模型。', 'Keep your existing tools and SDKs while routing through one endpoint.') }}</p>
            </div>
            <div class="av-code" role="img" :aria-label="bi(`${siteName} API curl 请求示例`, `${siteName} API curl example`)"><span class="muted">curl</span> {{ apiOrigin }}/v1/chat/completions \
  -H <span class="value">"Authorization: Bearer $DAIGUA_API_KEY"</span> \
  -H <span class="value">"Content-Type: application/json"</span> \
  -d <span class="value">'{</span>
    <span class="key">"model"</span>: <span class="value">"gpt-5"</span>,
    <span class="key">"messages"</span>: [<span class="value">...</span>]
  <span class="value">}'</span></div>
          </div>
        </div>
      </section>

      <!-- Bottom CTA Band -->
      <section class="av-shell av-cta-wrap" aria-labelledby="av-cta-title">
        <div class="av-cta">
          <h2 id="av-cta-title">{{ bi('从一个 API 开始调用多种模型', 'Start Calling Every Model Through One API') }}</h2>
          <p>{{ bi('从一个 API 密钥开始，把多个模型带进你的下一次构建。', 'Create a key and bring multi-model intelligence into your next build.') }}</p>
          <a class="av-button av-button-cta" :href="consolePath">
            {{ bi(`进入 ${siteName} 控制台`, `Open ${siteName} Console`) }}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6" /></svg>
          </a>
        </div>
      </section>
    </main>

    <footer class="av-footer">
      <div class="av-shell av-footer-inner">
        <div>
          <strong>{{ siteName }}</strong><br />
          <span>{{ bi('多模型 AI API 服务', 'Multi-Model AI API Gateway') }}</span>
        </div>
        <div class="av-footer-links">
          <a href="#av-features">{{ bi('核心能力', 'Features') }}</a>
          <a href="#av-models">{{ bi('支持模型', 'Models') }}</a>
          <a href="#av-quickstart">{{ bi('快速接入', 'Quick Start') }}</a>
          <a href="/docs" target="_blank" rel="noopener noreferrer">{{ bi('开发文档', 'Docs') }}</a>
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
import { useBrandHomeLocale } from './useBrandHomeLocale'

const { isZh, bi } = useBrandHomeLocale()
const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => resolveSiteName(appStore.siteName))
const currentYear = getCopyrightYear()
const consolePath = computed(() => {
  if (!authStore.isAuthenticated) return '/login'
  return authStore.isAdmin ? '/admin/dashboard' : '/dashboard'
})
const apiOrigin = computed(() => (typeof window === 'undefined' ? 'https://api.daigua.icu' : window.location.origin))
</script>

<style scoped>
/* Pixel Playful × Apple Liquid Glass:
   Retains the joyful tactile pixel identity (coral / teal / amber accents,
   floating badges, pixel spark clusters, dark terminal stage) while upgrading
   every surface, shadow, border, and typography to Apple HIG Liquid Glass craft. */
.pixel-home {
  --av-ink: #1d1d1f;
  --av-ink-soft: #566074;
  --av-glass: rgb(255 255 255 / 72%);
  --av-glass-strong: rgb(255 255 255 / 88%);
  --av-glass-border: rgb(29 29 31 / 10%);
  --av-teal: #18a999;
  --av-teal-dark: #0a7a6f;
  --av-teal-soft: rgb(24 169 153 / 14%);
  --av-coral: #ff6b4a;
  --av-coral-dark: #c94122;
  --av-coral-soft: rgb(255 107 74 / 13%);
  --av-pink: #ec4899;
  --av-yellow: #f59e0b;
  --av-blue: #0071e3;
  --av-shadow-soft: inset 0 1px 0 rgb(255 255 255 / 65%), 0 12px 32px rgb(15 23 42 / 8%);
  position: relative;
  z-index: 1;
  min-height: 100vh;
  overflow-x: hidden;
  /* 保留 Pixel 暖珊瑚 + 薄荷青双角微光，同时透明承接全站 FluidCanvas 液态玻璃画布 */
  background:
    radial-gradient(circle at 10% 8%, rgb(255 107 74 / 15%), transparent 28rem),
    radial-gradient(circle at 90% 6%, rgb(24 169 153 / 15%), transparent 30rem),
    radial-gradient(circle at 50% 96%, rgb(245 158 11 / 10%), transparent 34rem);
  color: var(--av-ink);
  font-family: -apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "PingFang SC", "Microsoft YaHei", sans-serif;
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
}

:global(.dark) .pixel-home {
  --av-ink: #f5f5f7;
  --av-ink-soft: #a1a8b8;
  --av-glass: rgb(28 34 46 / 74%);
  --av-glass-strong: rgb(34 42 56 / 88%);
  --av-glass-border: rgb(255 255 255 / 12%);
  --av-teal-dark: #5eead4;
  --av-coral-dark: #ff9a80;
  --av-shadow-soft: inset 0 1px 0 rgb(255 255 255 / 10%), 0 16px 40px rgb(0 0 0 / 42%);
  background:
    radial-gradient(circle at 10% 8%, rgb(255 107 74 / 14%), transparent 28rem),
    radial-gradient(circle at 90% 6%, rgb(24 169 153 / 16%), transparent 30rem);
}

.av-skip-link {
  position: fixed;
  top: 12px;
  left: 12px;
  z-index: 100;
  padding: 8px 14px;
  border-radius: 10px;
  background: var(--av-glass-strong);
  color: var(--av-ink);
  transform: translateY(-180%);
}
.av-skip-link:focus { transform: translateY(0); }

.av-shell {
  width: min(1180px, calc(100% - 36px));
  margin: 0 auto;
}

.av-header {
  position: sticky;
  top: 12px;
  z-index: 30;
  padding: 0 12px;
}

.av-nav {
  display: flex;
  min-height: 64px;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 8px 18px;
  border-radius: 20px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft);
  backdrop-filter: blur(24px) saturate(160%);
  -webkit-backdrop-filter: blur(24px) saturate(160%);
}

.av-brand {
  display: inline-flex;
  align-items: center;
  gap: 11px;
  font-size: 18px;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.av-brand-mark {
  width: 38px;
  height: 38px;
  border-radius: 12px;
  object-fit: contain;
  border: 1px solid var(--av-glass-border);
  box-shadow: 3px 3px 0 rgb(255 107 74 / 36%);
}

.av-nav-links {
  display: flex;
  align-items: center;
  gap: 26px;
  margin-left: auto;
}

.av-nav-link {
  position: relative;
  padding: 8px 2px;
  color: var(--av-ink-soft);
  font-size: 14px;
  font-weight: 600;
  transition: color 180ms ease;
}

.av-nav-link:hover { color: var(--av-ink); }

.av-nav-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.av-button {
  display: inline-flex;
  min-height: 44px;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 10px 18px;
  border-radius: 14px;
  border: 1px solid transparent;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: transform 180ms cubic-bezier(0.22, 1, 0.36, 1), box-shadow 180ms ease, background-color 180ms ease;
}
.av-button svg { width: 17px; height: 17px; stroke-width: 2.2; }

.av-button-primary {
  background: var(--av-coral);
  color: #ffffff;
  box-shadow: 0 8px 20px rgb(255 107 74 / 28%), 0 2px 0 rgb(180 54 26 / 35%);
}
.av-button-primary:hover {
  transform: translateY(-1px);
  background: #ff5b37;
  box-shadow: 0 12px 26px rgb(255 107 74 / 34%);
}

.av-button-secondary {
  background: var(--av-glass-strong);
  border-color: var(--av-glass-border);
  color: var(--av-teal-dark);
  box-shadow: var(--av-shadow-soft);
}
.av-button-secondary:hover {
  transform: translateY(-1px);
  background: var(--av-teal-soft);
}

/* Hero */
.av-hero {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 0.96fr) minmax(380px, 1.04fr);
  align-items: center;
  gap: clamp(36px, 5vw, 72px);
  padding: 58px 0 68px;
}

/* Signature tactile pixel spark motif */
.av-hero::before,
.av-hero::after {
  position: absolute;
  z-index: 0;
  width: 9px;
  height: 9px;
  border-radius: 2px;
  background: var(--av-yellow);
  box-shadow:
    13px 0 var(--av-yellow),
    26px 0 var(--av-coral),
    0 13px var(--av-teal),
    26px 13px var(--av-teal),
    13px 26px var(--av-pink);
  content: "";
  opacity: 0.72;
  pointer-events: none;
}
.av-hero::before { top: 34px; left: -34px; }
.av-hero::after { right: -22px; bottom: 56px; transform: rotate(90deg); }

.av-hero-copy,
.av-hero-visual { position: relative; z-index: 1; }

.av-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  padding: 7px 14px;
  border-radius: 999px;
  border: 1px solid rgb(255 107 74 / 24%);
  background: var(--av-glass);
  backdrop-filter: blur(14px);
  color: var(--av-coral-dark);
  font-size: 13px;
  font-weight: 700;
}

.av-status-dot {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  background: var(--av-teal);
  box-shadow: 0 0 0 4px rgb(24 169 153 / 18%);
}

.av-title {
  margin: 22px 0 18px;
  font-size: clamp(2.4rem, 4.4vw, 3.6rem);
  font-weight: 800;
  line-height: 1.1;
  letter-spacing: -0.03em;
}

.av-title-accent {
  color: var(--av-coral-dark);
  text-decoration: underline;
  text-decoration-color: rgb(24 169 153 / 42%);
  text-decoration-thickness: 5px;
  text-underline-offset: 6px;
}

.av-lede {
  margin: 0 0 28px;
  max-width: 520px;
  color: var(--av-ink-soft);
  font-size: 16px;
  line-height: 1.72;
}

.av-hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 30px;
}

.av-proof-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.av-proof {
  padding: 12px 14px;
  border-radius: 16px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft);
}
.av-proof strong {
  display: block;
  font-size: 18px;
  font-weight: 800;
  color: var(--av-teal-dark);
}
.av-proof:nth-child(2) strong { color: var(--av-coral-dark); }
.av-proof:nth-child(3) strong { color: var(--av-blue); }
.av-proof span { font-size: 12px; color: var(--av-ink-soft); }

/* Visual Stage */
.av-hero-visual {
  position: relative;
  padding: 26px 14px;
}

.av-visual-backdrop {
  position: absolute;
  inset: 14px 28px;
  border-radius: 28px;
  background:
    radial-gradient(circle at 20% 20%, rgb(24 169 153 / 24%), transparent 60%),
    radial-gradient(circle at 80% 80%, rgb(255 107 74 / 22%), transparent 60%);
  filter: blur(22px);
}

.av-terminal-frame {
  position: relative;
  padding: 8px;
  border-radius: 24px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft), 0 24px 56px rgb(15 23 42 / 14%);
  backdrop-filter: blur(20px);
}

.av-terminal {
  overflow: hidden;
  border-radius: 18px;
  background: #141c2b;
  color: #e2e8f0;
}

.av-terminal-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: rgb(255 255 255 / 5%);
  border-bottom: 1px solid rgb(255 255 255 / 8%);
}

.av-window-dots { display: inline-flex; gap: 7px; }
.av-window-dots i { width: 10px; height: 10px; border-radius: 3px; background: #ff5f56; }
.av-window-dots i:nth-child(2) { background: #ffbd2e; }
.av-window-dots i:nth-child(3) { background: #27c93f; }

.av-terminal-title { font-family: ui-monospace, monospace; font-size: 12px; color: #94a3b8; }

.av-terminal-body {
  padding: 20px 22px;
  font-family: ui-monospace, "SF Mono", Menlo, monospace;
  font-size: 13px;
  line-height: 1.95;
}
.av-terminal-line { margin: 0; display: flex; gap: 8px; }
.av-terminal-line.muted { color: #94a3b8; }
.av-terminal-line.success { color: #5eead4; }
.av-terminal-line.response {
  margin-top: 6px;
  padding: 4px 10px;
  border-radius: 8px;
  background: rgb(24 169 153 / 16%);
  color: #fde68a;
}
.av-prompt { color: #ff8a65; font-weight: 700; }
.av-cursor {
  display: inline-block;
  width: 8px;
  height: 14px;
  margin-left: 4px;
  vertical-align: middle;
  background: #5eead4;
  animation: av-blink 1s step-end infinite;
}
@keyframes av-blink { 50% { opacity: 0; } }

.av-float-card {
  position: absolute;
  z-index: 3;
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border-radius: 16px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass-strong);
  box-shadow: var(--av-shadow-soft), 0 12px 28px rgb(15 23 42 / 12%);
  backdrop-filter: blur(20px);
}
.av-float-card-route { top: 2px; left: -6px; }
.av-float-card-response { right: -6px; bottom: 2px; }

.av-float-icon {
  display: grid;
  width: 34px;
  height: 34px;
  place-items: center;
  border-radius: 10px;
}
.av-float-icon svg { width: 18px; height: 18px; stroke-width: 2.2; }
.av-float-icon-teal { background: var(--av-teal-soft); color: var(--av-teal-dark); }
.av-float-icon-coral { background: var(--av-coral-soft); color: var(--av-coral-dark); }

.av-float-copy strong { display: block; font-size: 13px; font-weight: 700; line-height: 1.2; }
.av-float-copy span { font-family: ui-monospace, monospace; font-size: 10px; color: var(--av-ink-soft); }

/* Value Strip */
.av-value-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  padding: 16px 20px;
  border-radius: 22px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft);
  backdrop-filter: blur(20px);
}

.av-value { display: flex; align-items: center; gap: 12px; }
.av-value-icon {
  display: grid;
  width: 40px;
  height: 40px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 12px;
}
.av-value-icon svg { width: 20px; height: 20px; stroke-width: 2; }
.av-value strong { display: block; font-size: 14px; font-weight: 700; }
.av-value span > span { font-size: 12px; color: var(--av-ink-soft); }

.av-tone-teal { background: rgb(24 169 153 / 15%); color: var(--av-teal-dark); }
.av-tone-coral { background: rgb(255 107 74 / 15%); color: var(--av-coral-dark); }
.av-tone-amber { background: rgb(245 158 11 / 16%); color: #b45309; }
.av-tone-blue { background: rgb(0 113 227 / 14%); color: #0050ab; }
.av-tone-pink { background: rgb(236 72 153 / 14%); color: #be185d; }
:global(.dark) .av-tone-amber { color: #fbbf24; }
:global(.dark) .av-tone-blue { color: #76bdff; }
:global(.dark) .av-tone-pink { color: #f472b6; }

/* Sections */
.av-section { padding: 68px 0; }
.av-section-soft {
  background: rgb(255 255 255 / 35%);
  border-top: 1px solid var(--av-glass-border);
  border-bottom: 1px solid var(--av-glass-border);
}
:global(.dark) .av-section-soft { background: rgb(255 255 255 / 3%); }

.av-section-heading { max-width: 640px; margin-bottom: 34px; }
.av-kicker {
  font-family: ui-monospace, monospace;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--av-teal-dark);
}
.av-section-title {
  margin: 8px 0 10px;
  font-size: clamp(1.75rem, 3vw, 2.35rem);
  font-weight: 800;
  letter-spacing: -0.025em;
}
.av-section-desc { margin: 0; color: var(--av-ink-soft); font-size: 15px; }

.av-feature-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 20px;
}

.av-feature-card {
  position: relative;
  padding: 26px;
  border-radius: 22px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft);
  transition: transform 200ms ease;
}
.av-feature-card:hover { transform: translateY(-3px); }
.av-feature-index {
  position: absolute;
  top: 22px;
  right: 22px;
  font-family: ui-monospace, monospace;
  font-size: 12px;
  font-weight: 800;
  color: var(--av-ink-soft);
  opacity: 0.6;
}
.av-feature-icon {
  display: grid;
  width: 44px;
  height: 44px;
  margin-bottom: 18px;
  place-items: center;
  border-radius: 13px;
}
.av-feature-icon svg { width: 22px; height: 22px; stroke-width: 2; }
.av-feature-card h3 { margin: 0 0 8px; font-size: 18px; font-weight: 700; }
.av-feature-card p { margin: 0; font-size: 14px; color: var(--av-ink-soft); }

/* Models */
.av-models-layout {
  display: grid;
  grid-template-columns: minmax(0, 0.85fr) minmax(0, 1.15fr);
  align-items: center;
  gap: 40px;
}
.av-models-copy p { margin: 0 0 22px; color: var(--av-ink-soft); font-size: 15px; }

.av-model-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}
.av-model-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 16px 18px;
  border-radius: 18px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft);
}
.av-model-pixel {
  display: grid;
  width: 42px;
  height: 42px;
  place-items: center;
  border-radius: 12px;
  font-family: ui-monospace, monospace;
  font-size: 17px;
  font-weight: 800;
}
.av-model-copy strong { display: block; font-size: 15px; font-weight: 700; }
.av-model-copy span { font-family: ui-monospace, monospace; font-size: 11px; color: var(--av-ink-soft); }

/* Quickstart */
.av-steps {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
  margin-bottom: 24px;
}
.av-step {
  padding: 22px;
  border-radius: 20px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft);
}
.av-step-badge {
  display: inline-grid;
  width: 28px;
  height: 28px;
  margin-bottom: 12px;
  place-items: center;
  border-radius: 8px;
  background: var(--av-coral-soft);
  color: var(--av-coral-dark);
  font-family: ui-monospace, monospace;
  font-size: 13px;
  font-weight: 800;
}
.av-step h3 { margin: 0 0 6px; font-size: 16px; font-weight: 700; }
.av-step p { margin: 0; font-size: 13px; color: var(--av-ink-soft); }

.av-code-panel {
  display: grid;
  grid-template-columns: minmax(0, 0.78fr) minmax(0, 1.22fr);
  align-items: center;
  gap: 24px;
  padding: 24px;
  border-radius: 22px;
  border: 1px solid var(--av-glass-border);
  background: var(--av-glass);
  box-shadow: var(--av-shadow-soft);
}
.av-code-copy strong { display: block; font-size: 17px; margin-bottom: 6px; }
.av-code-copy p { margin: 0; font-size: 14px; color: var(--av-ink-soft); }
.av-code {
  overflow-x: auto;
  padding: 18px 20px;
  border-radius: 16px;
  background: #141c2b;
  color: #e2e8f0;
  font-family: ui-monospace, monospace;
  font-size: 12.5px;
  line-height: 1.75;
  white-space: pre;
}
.av-code .muted { color: #5eead4; font-weight: 700; }
.av-code .key { color: #93c5fd; }
.av-code .value { color: #fde68a; }

/* CTA */
.av-cta-wrap { padding: 56px 0 64px; }
.av-cta {
  padding: 48px 32px;
  border-radius: 28px;
  text-align: center;
  color: #ffffff;
  background: linear-gradient(135deg, #1b2840 0%, #0f4c5c 55%, #16697a 100%);
  box-shadow: 0 24px 60px rgb(15 23 42 / 22%);
}
.av-cta h2 { margin: 0 0 10px; font-size: clamp(1.6rem, 3vw, 2.2rem); font-weight: 800; }
.av-cta p { margin: 0 auto 24px; max-width: 520px; color: rgb(255 255 255 / 80%); font-size: 15px; }
.av-button-cta {
  background: #ffffff;
  color: #172033;
  box-shadow: 0 10px 24px rgb(0 0 0 / 22%);
}
.av-button-cta:hover { transform: translateY(-2px); background: #fff4ef; }

/* Footer */
.av-footer {
  border-top: 1px solid var(--av-glass-border);
  padding: 32px 0;
  font-size: 13px;
  color: var(--av-ink-soft);
}
.av-footer-inner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.av-footer-links { display: flex; flex-wrap: wrap; gap: 18px; }
.av-footer-links a:hover { color: var(--av-ink); }

@media (max-width: 960px) {
  .av-nav-links { display: none; }
  .av-hero,
  .av-models-layout,
  .av-code-panel { grid-template-columns: 1fr; }
  .av-value-strip { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .av-feature-grid,
  .av-steps { grid-template-columns: 1fr; }
  .av-float-card-route { left: 8px; }
  .av-float-card-response { right: 8px; }
}
@media (max-width: 520px) {
  .av-value-strip,
  .av-model-grid,
  .av-proof-row { grid-template-columns: 1fr; }
}
</style>
