<template>
  <div class="portal-home">
    <!-- High-Blur Sticky Apple Glass Top Bar -->
    <header class="pt-header">
      <nav class="pt-shell pt-nav" aria-label="主导航">
        <router-link to="/" class="pt-brand">
          <SiteLogo :src="siteLogo" class="pt-logo" />
          <span>{{ siteName }}</span>
        </router-link>

        <div class="pt-nav-links">
          <a href="#pt-pillars">控制面</a>
          <a href="#pt-workflow">接入流程</a>
          <a href="#pt-boundaries">服务边界</a>
          <router-link to="/model-plaza">模型广场</router-link>
          <a :href="docUrl" target="_blank" rel="noopener noreferrer">文档</a>
        </div>

        <div class="pt-nav-actions">
          <LocaleSwitcher />
          <ThemeSwitcher />
          <router-link v-if="!isAuthenticated" to="/login" class="pt-link-btn">登录</router-link>
          <router-link :to="consolePath" class="pt-primary-btn">
            {{ isAuthenticated ? '进入控制台' : '免费注册' }}
          </router-link>
        </div>
      </nav>
    </header>

    <main>
      <!-- Hero Stage -->
      <section class="pt-hero-stage">
        <div class="pt-shell pt-hero-grid">
          <div class="pt-hero-copy">
            <span class="pt-kicker-pill">独立智能工具访问与治理门户</span>
            <h1 class="pt-h1">One portal for smart-tool access management.</h1>
            <p class="pt-hero-desc">
              为个人开发者与研发团队打造的统一工作空间：集中管理账号权限、调用记录、配额提醒与支持沟通。公开首页仅展示清晰的服务边界，实际能力以登录后控制台为准。
            </p>
            <p class="pt-disclosure">服务边界与计费规则透明披露 · 每一笔请求均可追溯</p>
            <div class="pt-hero-cta">
              <router-link :to="consolePath" class="pt-primary-btn pt-btn-lg">
                {{ isAuthenticated ? '打开控制台' : '创建免费账号' }}
              </router-link>
              <a :href="docUrl" target="_blank" rel="noopener noreferrer" class="pt-secondary-btn pt-btn-lg">
                阅读文档
              </a>
            </div>
          </div>

          <!-- Live Operational Clarity Preview Card -->
          <div class="pt-hero-panel">
            <div class="pt-panel-head">
              <span class="pt-pulse-dot"></span>
              <span class="pt-panel-status">多模态请求分析与治理就绪…</span>
              <span class="pt-panel-tag">LIVE</span>
            </div>
            <h2 class="pt-panel-title">运行状态一目了然</h2>
            <p class="pt-panel-sub">统一控制面让权限、调用明细与支持边界始终清晰可查。</p>
            <div class="pt-chip-row">
              <span>透明记录</span>
              <span>并发访问</span>
              <span>稳定运行</span>
              <span>广泛兼容</span>
              <span>按量计费</span>
            </div>
            <div class="pt-mini-log">
              <div class="pt-log-row">
                <span class="pt-log-ok">200</span>
                <span>POST /v1/messages</span>
                <span class="pt-log-meta">claude-sonnet-4 · 312ms</span>
              </div>
              <div class="pt-log-row">
                <span class="pt-log-ok">200</span>
                <span>POST /v1/responses</span>
                <span class="pt-log-meta">gpt-5 · 284ms</span>
              </div>
              <div class="pt-log-row">
                <span class="pt-log-ok">200</span>
                <span>POST /v1beta/models</span>
                <span class="pt-log-meta">gemini-2.5-pro · 246ms</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Trust Metrics Stage -->
      <section class="pt-trust-stage">
        <div class="pt-shell pt-trust-grid">
          <div v-for="m in trustMetrics" :key="m.label" class="pt-trust-card">
            <strong class="pt-trust-num">{{ m.value }}</strong>
            <span class="pt-trust-label">{{ m.label }}</span>
            <p class="pt-trust-note">{{ m.note }}</p>
          </div>
        </div>
      </section>

      <!-- 6-Pillar Control Plane Grid -->
      <section id="pt-pillars" class="pt-section">
        <div class="pt-shell">
          <div class="pt-section-head">
            <h2 class="pt-h2">一个控制面 — 从模型调用到账单核对</h2>
            <p class="pt-section-sub">账号权限、配额上限、调用日志与技术支持全部汇聚在同一控制台内。</p>
          </div>
          <div class="pt-pillars-grid">
            <article v-for="cap in capabilities" :key="cap.title" class="pt-pillar-card">
              <span class="pt-pillar-icon"><Icon :name="cap.icon" size="md" /></span>
              <h3>{{ cap.title }}</h3>
              <p>{{ cap.desc }}</p>
            </article>
          </div>
        </div>
      </section>

      <!-- Workflow Timeline -->
      <section id="pt-workflow" class="pt-section pt-section-tinted">
        <div class="pt-shell">
          <div class="pt-section-head">
            <h2 class="pt-h2">注册、确认权限、按指引接入 — 几分钟即可完成</h2>
          </div>
          <div class="pt-workflow-grid">
            <article v-for="(s, idx) in workflowSteps" :key="s.title" class="pt-step-card">
              <span class="pt-step-num">0{{ idx + 1 }}</span>
              <h3>{{ s.title }}</h3>
              <p>{{ s.desc }}</p>
            </article>
          </div>
        </div>
      </section>

      <!-- Transparency & Service Boundaries -->
      <section id="pt-boundaries" class="pt-section">
        <div class="pt-shell">
          <div class="pt-section-head">
            <h2 class="pt-h2">费用、用量与支持规则事前公开</h2>
            <p class="pt-section-sub">清晰界定服务范围与计费口径，让上线更安心。</p>
          </div>
          <div class="pt-boundary-grid">
            <article v-for="b in boundaries" :key="b.title" class="pt-boundary-card">
              <h3>{{ b.title }}</h3>
              <p>{{ b.desc }}</p>
            </article>
          </div>

          <!-- 7x24x365 Intake Banner -->
          <div class="pt-intake-band">
            <div>
              <span class="pt-intake-kicker">7 × 24 × 365 REQUEST INTAKE</span>
              <h3>全天候接入与可追溯处理</h3>
              <p>所有调用、额度提醒与工单沟通均可在控制台内实时核对。</p>
            </div>
            <div class="pt-intake-actions">
              <router-link :to="consolePath" class="pt-primary-btn pt-btn-lg">
                {{ isAuthenticated ? '进入控制台' : '登录查看详情' }}
              </router-link>
              <router-link to="/key-usage" class="pt-secondary-btn pt-btn-lg">查询 Key 用量</router-link>
            </div>
          </div>
        </div>
      </section>
    </main>

    <footer class="pt-footer">
      <div class="pt-shell pt-footer-row">
        <span>&copy; {{ currentYear }} {{ siteName }}</span>
        <div class="pt-footer-links">
          <a :href="docUrl" target="_blank" rel="noopener noreferrer">文档</a>
          <router-link to="/model-plaza">模型广场</router-link>
          <router-link to="/key-usage">用量查询</router-link>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore, useAuthStore } from '@/stores'
import { getCopyrightYear, resolveSiteName } from '@/custom/branding'
import { sanitizeUrl } from '@/utils/url'
import SiteLogo from '@/custom/modules/brand-identity/SiteLogo.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ThemeSwitcher from '@/custom/modules/apple-theme/ThemeSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const siteName = computed(() => resolveSiteName(appStore.cachedPublicSettings?.site_name || appStore.siteName))
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || '/docs'))
const isAuthenticated = computed(() => authStore.isAuthenticated)
const consolePath = computed(() => (!authStore.isAuthenticated ? '/login' : authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const currentYear = getCopyrightYear()

const trustMetrics = [
  { value: '40+', label: '可用配置', note: '实际可用模型与通道以登录后控制台分组为准。' },
  { value: '3', label: '接入协议模式', note: '覆盖对话、消息与图像生成等主流调用场景。' },
  { value: '6+', label: '客户端指引', note: '常用 CLI 与 IDE 工具的接入说明集中维护。' },
  { value: 'ms 级', label: '网关额外开销', note: '转发延迟通常在毫秒级，调用记录逐笔可查。' },
]

const capabilities = [
  { icon: 'grid' as const, title: '统一服务门户', desc: '常见智能开发工具的接入配置集中在同一控制台内。' },
  { icon: 'swap' as const, title: '可用性路由', desc: '综合健康度、剩余配额与延迟调度，异常时自动回退。' },
  { icon: 'chart' as const, title: '用量记录与配额', desc: '按密钥、模型与时间维度透明核算，支持限额控制。' },
  { icon: 'shield' as const, title: '权限治理与审计', desc: '支持分组隔离、IP 策略与完整操作留痕。' },
  { icon: 'server' as const, title: '单次请求可观测', desc: '耗时、Token、缓存命中与扣费明细实时可追踪。' },
  { icon: 'book' as const, title: '开箱客户端指南', desc: '从首次密钥生成到客户端跑通，提供清晰分步说明。' },
]

const workflowSteps = [
  { title: '注册并登录账号', desc: '创建账户后即可查看服务说明、可用分组与额度信息。' },
  { title: '确认权限与密钥', desc: '按项目或环境分配独立 API Key，设置预算与有效期。' },
  { title: '按指引完成接入', desc: '将 Base URL 与密钥填入客户端，几分钟内完成上线。' },
]

const boundaries = [
  { title: '服务边界', desc: '公开首页展示平台结构与规则，具体模型权限随账户分组配置生效。' },
  { title: '费用边界', desc: '按实际请求 Token 与分组倍率计费，控制台随时核对账单明细。' },
  { title: '订单与退款', desc: '充值记录、赠送明细与订单状态全程留痕，清晰可查。' },
  { title: '安全与防滥用', desc: '支持 2FA、Passkey 与风控保护，保障账户与密钥安全。' },
]
</script>

<style scoped>
/* Inspired by aiapipay.com/home × Apple HIG Control-Plane Portal:
   Clean architectural light canvas, ultra-frosted sticky bar (saturate 1.7 + blur 36px),
   spring-hover elevated cards, structured trust stage, 6-pillar grid, transparency strip. */
.portal-home {
  --pt-bg: rgb(249 250 251 / 48%);
  --pt-card: rgb(255 255 255 / 72%);
  --pt-card-soft: rgb(255 255 255 / 52%);
  --pt-ink: #111827;
  --pt-muted: #4b5563;
  --pt-border: rgb(29 29 31 / 10%);
  --pt-accent: #0071e3;
  --pt-teal: #0d9488;
  --pt-shadow: inset 0 1px 0 rgb(255 255 255 / 60%), 0 14px 36px -22px rgb(15 23 42 / 20%);
  --pt-shadow-hover: inset 0 1px 0 rgb(255 255 255 / 72%), 0 22px 48px -24px rgb(15 23 42 / 28%);
  position: relative;
  z-index: 1;
  min-height: 100vh;
  background:
    radial-gradient(960px 440px at 80% -5%, rgb(20 184 166 / 12%), transparent 65%),
    radial-gradient(820px 380px at 12% 8%, rgb(0 113 227 / 8%), transparent 60%),
    var(--pt-bg);
  color: var(--pt-ink);
  font-family: -apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "PingFang SC", sans-serif;
  -webkit-font-smoothing: antialiased;
}

:global(.dark) .portal-home {
  --pt-bg: rgb(11 17 28 / 52%);
  --pt-card: rgb(30 36 48 / 74%);
  --pt-card-soft: rgb(22 28 38 / 58%);
  --pt-ink: #f5f5f7;
  --pt-muted: #a8b0be;
  --pt-border: rgb(255 255 255 / 12%);
  --pt-accent: #2997ff;
  --pt-teal: #2dd4bf;
  --pt-shadow: inset 0 1px 0 rgb(255 255 255 / 9%), 0 18px 44px -24px rgb(0 0 0 / 50%);
  background:
    radial-gradient(960px 440px at 80% -5%, rgb(20 184 166 / 14%), transparent 65%),
    var(--pt-bg);
}

.pt-shell { max-width: 1200px; margin: 0 auto; padding: 0 24px; }

.pt-header {
  position: sticky;
  top: 0;
  z-index: 30;
  background: color-mix(in srgb, var(--pt-bg) 70%, transparent);
  backdrop-filter: saturate(1.7) blur(36px);
  -webkit-backdrop-filter: saturate(1.7) blur(36px);
  border-bottom: 1px solid var(--pt-border);
}
.pt-nav { display: flex; height: 65px; align-items: center; justify-content: space-between; gap: 20px; }
.pt-brand { display: inline-flex; align-items: center; gap: 10px; font-weight: 700; font-size: 16px; }
.pt-logo { width: 32px; height: 32px; border-radius: 9px; object-fit: contain; }
.pt-nav-links { display: flex; gap: 24px; font-size: 14px; font-weight: 500; color: var(--pt-muted); }
.pt-nav-links a:hover { color: var(--pt-ink); }
.pt-nav-actions { display: flex; align-items: center; gap: 10px; }
.pt-link-btn { padding: 8px 12px; font-size: 14px; font-weight: 500; color: var(--pt-muted); }
.pt-link-btn:hover { color: var(--pt-ink); }

.pt-primary-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 9px 18px;
  border-radius: 12px;
  background: var(--pt-accent);
  color: #ffffff;
  font-size: 14px;
  font-weight: 600;
  box-shadow: 0 8px 20px color-mix(in srgb, var(--pt-accent) 28%, transparent);
  transition: transform 180ms cubic-bezier(0.22, 1, 0.36, 1), opacity 180ms ease;
}
.pt-primary-btn:hover { transform: translateY(-1px); opacity: 0.94; }

.pt-secondary-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 9px 18px;
  border-radius: 12px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card);
  color: var(--pt-ink);
  font-size: 14px;
  font-weight: 600;
  transition: transform 180ms ease, background-color 180ms ease;
}
.pt-secondary-btn:hover { transform: translateY(-1px); }
.pt-btn-lg { padding: 12px 24px; }

/* Hero */
.pt-hero-stage { padding: 72px 0 48px; }
.pt-hero-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.08fr) minmax(0, 0.92fr);
  align-items: center;
  gap: 48px;
}
.pt-kicker-pill {
  display: inline-flex;
  padding: 5px 12px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--pt-teal) 28%, transparent);
  background: color-mix(in srgb, var(--pt-teal) 10%, transparent);
  color: var(--pt-teal);
  font-size: 12px;
  font-weight: 600;
}
.pt-h1 {
  margin: 18px 0 18px;
  font-size: clamp(2.4rem, 4.6vw, 3.75rem);
  font-weight: 800;
  line-height: 1.08;
  letter-spacing: -0.04em;
}
.pt-hero-desc { margin: 0 0 14px; font-size: 16px; line-height: 1.7; color: var(--pt-muted); }
.pt-disclosure { margin: 0 0 28px; font-size: 13px; font-weight: 500; color: var(--pt-teal); }
.pt-hero-cta { display: flex; flex-wrap: wrap; gap: 12px; }

.pt-hero-panel {
  padding: 26px;
  border-radius: 24px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card);
  box-shadow: var(--pt-shadow);
  backdrop-filter: blur(20px);
}
.pt-panel-head { display: flex; align-items: center; gap: 8px; margin-bottom: 16px; font-size: 12px; color: var(--pt-muted); }
.pt-pulse-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--pt-teal); box-shadow: 0 0 0 4px color-mix(in srgb, var(--pt-teal) 22%, transparent); }
.pt-panel-tag { margin-left: auto; padding: 2px 8px; border-radius: 6px; background: color-mix(in srgb, var(--pt-teal) 14%, transparent); color: var(--pt-teal); font-family: ui-monospace, monospace; font-weight: 700; font-size: 11px; }
.pt-panel-title { margin: 0 0 6px; font-size: 20px; font-weight: 700; }
.pt-panel-sub { margin: 0 0 16px; font-size: 13px; color: var(--pt-muted); }
.pt-chip-row { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 18px; }
.pt-chip-row span {
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card-soft);
  font-size: 12px;
  color: var(--pt-muted);
}
.pt-mini-log { display: flex; flex-direction: column; gap: 8px; }
.pt-log-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 12px;
  border-radius: 12px;
  background: var(--pt-card-soft);
  border: 1px solid var(--pt-border);
  font-family: ui-monospace, monospace;
  font-size: 12px;
}
.pt-log-ok { padding: 1px 6px; border-radius: 5px; background: color-mix(in srgb, var(--pt-teal) 16%, transparent); color: var(--pt-teal); font-weight: 700; }
.pt-log-meta { margin-left: auto; color: var(--pt-muted); font-size: 11px; }

/* Trust Stage */
.pt-trust-stage { padding: 20px 0 48px; }
.pt-trust-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; }
.pt-trust-card {
  padding: 22px;
  border-radius: 20px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card);
  box-shadow: var(--pt-shadow);
}
.pt-trust-num { display: block; font-size: 32px; font-weight: 800; letter-spacing: -0.03em; color: var(--pt-ink); }
.pt-trust-label { display: block; margin-top: 2px; font-size: 14px; font-weight: 600; color: var(--pt-teal); }
.pt-trust-note { margin: 8px 0 0; font-size: 12px; line-height: 1.55; color: var(--pt-muted); }

/* Sections */
.pt-section { padding: 64px 0; }
.pt-section-tinted { background: var(--pt-card-soft); border-top: 1px solid var(--pt-border); border-bottom: 1px solid var(--pt-border); }
.pt-section-head { max-width: 680px; margin-bottom: 34px; }
.pt-h2 { margin: 0; font-size: clamp(1.75rem, 3.2vw, 2.35rem); font-weight: 800; letter-spacing: -0.03em; }
.pt-section-sub { margin: 10px 0 0; font-size: 15px; color: var(--pt-muted); }

.pt-pillars-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px; }
.pt-pillar-card {
  padding: 24px;
  border-radius: 20px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card);
  box-shadow: var(--pt-shadow);
  transition: transform 200ms cubic-bezier(0.22, 1, 0.36, 1), box-shadow 200ms ease;
}
.pt-pillar-card:hover { transform: translateY(-2px); box-shadow: var(--pt-shadow-hover); }
.pt-pillar-icon {
  display: inline-grid;
  width: 40px;
  height: 40px;
  margin-bottom: 14px;
  place-items: center;
  border-radius: 12px;
  background: color-mix(in srgb, var(--pt-accent) 11%, transparent);
  color: var(--pt-accent);
}
.pt-pillar-card h3 { margin: 0 0 8px; font-size: 16px; font-weight: 700; }
.pt-pillar-card p { margin: 0; font-size: 14px; line-height: 1.65; color: var(--pt-muted); }

.pt-workflow-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px; }
.pt-step-card {
  padding: 26px;
  border-radius: 20px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card);
  box-shadow: var(--pt-shadow);
}
.pt-step-num { display: inline-block; margin-bottom: 14px; font-family: ui-monospace, monospace; font-size: 13px; font-weight: 800; color: var(--pt-teal); }
.pt-step-card h3 { margin: 0 0 8px; font-size: 17px; font-weight: 700; }
.pt-step-card p { margin: 0; font-size: 14px; color: var(--pt-muted); }

.pt-boundary-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; margin-bottom: 32px; }
.pt-boundary-card {
  padding: 20px;
  border-radius: 18px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card);
}
.pt-boundary-card h3 { margin: 0 0 8px; font-size: 15px; font-weight: 700; }
.pt-boundary-card p { margin: 0; font-size: 13px; line-height: 1.6; color: var(--pt-muted); }

.pt-intake-band {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 32px;
  border-radius: 24px;
  border: 1px solid var(--pt-border);
  background: var(--pt-card);
  box-shadow: var(--pt-shadow);
}
.pt-intake-kicker { font-family: ui-monospace, monospace; font-size: 11px; font-weight: 700; letter-spacing: 0.14em; color: var(--pt-teal); }
.pt-intake-band h3 { margin: 6px 0; font-size: 22px; font-weight: 800; }
.pt-intake-band p { margin: 0; font-size: 14px; color: var(--pt-muted); }
.pt-intake-actions { display: flex; flex-wrap: wrap; gap: 10px; }

.pt-footer { border-top: 1px solid var(--pt-border); padding: 28px 0; font-size: 13px; color: var(--pt-muted); }
.pt-footer-row { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 12px; }
.pt-footer-links { display: flex; gap: 20px; }
.pt-footer-links a:hover { color: var(--pt-ink); }

@media (max-width: 960px) {
  .pt-nav-links { display: none; }
  .pt-hero-grid,
  .pt-trust-grid,
  .pt-pillars-grid,
  .pt-workflow-grid,
  .pt-boundary-grid { grid-template-columns: 1fr; }
}
</style>
