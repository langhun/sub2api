export type DocsAudience = 'user' | 'admin'
export type DocsCategory = 'start' | 'api' | 'sdk' | 'clients' | 'account' | 'support'
export type DocsLocale = 'zh' | 'en'
export type DocsSourceKind = 'official' | 'github' | 'implementation'

export interface DocsSource {
  kind: DocsSourceKind
  label: string
  url?: string
  verifiedAt?: string
}

export interface DocsScreenshot {
  asset: string
  client: string
  capture: 'real-client'
  version: string
  capturedAt: string
  slug: string
  alt: { zh: string; en: string }
  caption: { zh: string; en: string }
}

export interface DocsEntry {
  slug: string
  category: DocsCategory
  audience: DocsAudience
  title: { zh: string; en: string }
  summary: { zh: string; en: string }
  order: number
  updatedAt: string
  clientVersion: string
  sources: DocsSource[]
  screenshots: DocsScreenshot[]
  related: string[]
  body: { zh: string; en: string }
}

const markdownModules = import.meta.glob('./content/**/*.md', {
  eager: true,
  query: '?raw',
  import: 'default',
}) as Record<string, string>

const assetModules = import.meta.glob('./assets/**/*.{png,webp}', {
  eager: true,
  query: '?url',
  import: 'default',
}) as Record<string, string>

function readMarkdown(locale: DocsLocale, slug: string): string {
  return markdownModules[`./content/${locale}/${slug}.md`] || ''
}

export function resolveDocsAsset(path: string): string {
  const normalized = path.replace(/^asset:/, '').replace(/^\.\//, '')
  return assetModules[`./assets/${normalized}`] || ''
}

const verifiedAt = '2026-12-22'
const repositorySource: DocsSource = {
  kind: 'implementation',
  label: 'DaiGua gateway and frontend implementation',
  verifiedAt,
}

const official = (label: string, url: string, checkedAt?: string): DocsSource => ({ kind: 'official', label, url, verifiedAt: checkedAt })
const github = (label: string, url: string, checkedAt?: string): DocsSource => ({ kind: 'github', label, url, verifiedAt: checkedAt })

function screenshot(
  slug: string,
  asset: string,
  client: string,
  version: string,
  zh: string,
  en: string,
): DocsScreenshot {
  return {
    asset,
    client,
    capture: 'real-client',
    version,
    capturedAt: verifiedAt,
    slug,
    alt: { zh, en },
    caption: { zh, en },
  }
}

const entries: Omit<DocsEntry, 'body'>[] = [
  {
    slug: 'quick-start', category: 'start', audience: 'user', order: 10,
    title: { zh: '第一次调用', en: 'Your first API request' },
    summary: { zh: '创建密钥，选好模型，发送第一条测试消息。', en: 'Create a key, choose a model, and send your first request.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua', sources: [repositorySource],
    screenshots: [screenshot('quick-start', 'site/create-key.png', 'DaiGua', '0.2.30', '呆瓜本地测试实例的真实界面，创建密钥弹窗', 'Actual Create API Key dialog in a local DaiGua test instance (Chinese UI)')],
    related: ['api-keys', 'authentication', 'chat-completions'],
  },
  {
    slug: 'install-guide', category: 'start', audience: 'user', order: 20,
    title: { zh: '客户端安装指南', en: 'Client installation' },
    summary: { zh: '安装常用命令行客户端并确认环境可用。', en: 'Install common command-line clients and verify the environment.' },
    updatedAt: verifiedAt, clientVersion: 'Codex CLI · Claude Code · Gemini CLI',
    sources: [official('OpenAI Codex', 'https://developers.openai.com/codex/cli'), official('Claude Code setup', 'https://code.claude.com/docs/en/setup', verifiedAt), github('Gemini CLI repository', 'https://github.com/google-gemini/gemini-cli')],
    screenshots: [], related: ['sdk-openai', 'sdk-anthropic', 'sdk-gemini'],
  },
  {
    slug: 'api-keys', category: 'start', audience: 'user', order: 30,
    title: { zh: '创建密钥与选择分组', en: 'Create a key and choose a group' },
    summary: { zh: '选厂商和分组，设置密钥的使用范围。', en: 'Choose a provider and group and configure key restrictions.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua', sources: [repositorySource],
    screenshots: [screenshot('api-keys', 'site/create-key.png', 'DaiGua', '0.2.30', '呆瓜本地测试实例的真实界面，创建密钥弹窗', 'Actual Create API Key dialog in a local DaiGua test instance (Chinese UI)')],
    related: ['quick-start', 'authentication', 'models'],
  },
  {
    slug: 'authentication', category: 'start', audience: 'user', order: 40,
    title: { zh: '鉴权与 Base URL', en: 'Authentication and Base URL' },
    summary: { zh: '按 OpenAI、Anthropic 和 Gemini 协议正确传递密钥。', en: 'Send credentials correctly for OpenAI, Anthropic, and Gemini protocols.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua Gateway', sources: [repositorySource], screenshots: [],
    related: ['api-keys', 'errors', 'security'],
  },
  {
    slug: 'chat-completions', category: 'api', audience: 'user', order: 50,
    title: { zh: 'Chat Completions', en: 'Chat Completions' },
    summary: { zh: '调用 OpenAI 兼容的对话接口。', en: 'Call the OpenAI-compatible chat endpoint.' },
    updatedAt: verifiedAt, clientVersion: 'OpenAI-compatible API', sources: [repositorySource], screenshots: [],
    related: ['streaming', 'sdk-openai', 'grok'],
  },
  {
    slug: 'messages', category: 'api', audience: 'user', order: 60,
    title: { zh: 'Anthropic Messages', en: 'Anthropic Messages' },
    summary: { zh: '使用 /v1/messages 与 Anthropic SDK。', en: 'Use /v1/messages and the Anthropic SDK.' },
    updatedAt: verifiedAt, clientVersion: 'Anthropic API 2023-06-01', sources: [official('Anthropic Messages API', 'https://platform.claude.com/docs/en/api/messages'), repositorySource], screenshots: [],
    related: ['sdk-anthropic', 'streaming', 'authentication'],
  },
  {
    slug: 'embeddings', category: 'api', audience: 'user', order: 70,
    title: { zh: 'Embeddings', en: 'Embeddings' },
    summary: { zh: '生成向量并了解上游相关限制。', en: 'Generate embeddings and understand upstream-specific limits.' },
    updatedAt: verifiedAt, clientVersion: 'OpenAI-compatible API', sources: [repositorySource], screenshots: [],
    related: ['authentication', 'models', 'errors'],
  },
  {
    slug: 'streaming', category: 'api', audience: 'user', order: 80,
    title: { zh: '流式响应', en: 'Streaming responses' },
    summary: { zh: '区分 Chat、Messages 与 Responses 的 SSE 事件。', en: 'Distinguish Chat, Messages, and Responses SSE events.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua Gateway', sources: [repositorySource], screenshots: [],
    related: ['chat-completions', 'messages', 'grok'],
  },
  {
    slug: 'sdk-openai', category: 'sdk', audience: 'user', order: 90,
    title: { zh: 'OpenAI SDK 与 curl', en: 'OpenAI SDK and curl' },
    summary: { zh: '使用 curl、OpenAI Python 和 Node.js SDK 调用 Responses 或 Chat Completions。', en: 'Use curl and OpenAI Python or Node.js SDKs with Responses or Chat Completions.' },
    updatedAt: verifiedAt, clientVersion: 'OpenAI Python / JavaScript SDK', sources: [official('OpenAI Responses guide', 'https://developers.openai.com/api/docs/guides/responses-vs-chat-completions'), official('OpenAI API libraries', 'https://developers.openai.com/api/docs/libraries')],
    screenshots: [],
    related: ['install-guide', 'chat-completions', 'grok-cli'],
  },
  {
    slug: 'sdk-anthropic', category: 'sdk', audience: 'user', order: 100,
    title: { zh: 'Anthropic SDK 与 Claude Code', en: 'Anthropic SDK and Claude Code' },
    summary: { zh: '配置 Anthropic SDK 和 Claude Code 网关。', en: 'Configure the Anthropic SDK and Claude Code gateway.' },
    updatedAt: verifiedAt, clientVersion: 'Anthropic Python SDK · Claude Code',
    sources: [official('Anthropic SDKs', 'https://platform.claude.com/docs/en/api/client-sdks'), official('Anthropic Claude Code LLM gateway', 'https://code.claude.com/docs/en/llm-gateway', verifiedAt), official('Anthropic Claude Code authentication', 'https://code.claude.com/docs/en/authentication', verifiedAt), repositorySource],
    screenshots: [
      screenshot('sdk-anthropic', 'verified-clients/claude-code.png', 'Claude Code', '2.1.354', 'Claude Code 通过本地呆瓜 Messages 接口收到回复', 'Claude Code receives a reply through the local DaiGua Messages endpoint'),
    ],
    related: ['install-guide', 'messages', 'grok-cli'],
  },
  {
    slug: 'sdk-gemini', category: 'sdk', audience: 'user', order: 110,
    title: { zh: 'Gemini SDK 与 CLI', en: 'Gemini SDK and CLI' },
    summary: { zh: '配置 Google GenAI SDK 和兼容端点。', en: 'Configure the Google GenAI SDK and compatible endpoints.' },
    updatedAt: verifiedAt, clientVersion: 'Google Gen AI SDK · Gemini CLI', sources: [official('Gemini API', 'https://ai.google.dev/api/generate-content'), github('Google Gen AI Python SDK', 'https://github.com/googleapis/python-genai')], screenshots: [
      screenshot('sdk-gemini', 'verified-clients/gemini-cli.png', 'Gemini CLI', '0.74.1', 'Gemini CLI 使用自定义根地址并收到回复', 'Gemini CLI uses a custom base URL and receives a reply'),
    ],
    related: ['install-guide', 'authentication', 'models'],
  },
  {
    slug: 'new-api', category: 'sdk', audience: 'admin', order: 120,
    title: { zh: '把呆瓜接入 New API', en: 'Use DaiGua upstream in New API' },
    summary: { zh: '把本站作为 New API 的 OpenAI 兼容上游。', en: 'Use this site as an OpenAI-compatible upstream in New API.' },
    updatedAt: verifiedAt, clientVersion: 'New API v1.0.0-rc.53 · OpenAI channel',
    sources: [official('New API documentation', 'https://docs.newapi.pro/en', verifiedAt), github('New API v1.0.0-rc.53 model settings', 'https://github.com/QuantumNous/new-api/blob/v1.0.0-rc.53/setting/model_setting/global.go', verifiedAt), repositorySource],
    screenshots: [
      screenshot('new-api', 'verified-clients/newapi-channel.png', 'New API', 'v1.0.0-rc.53', 'New API 的 OpenAI 渠道配置和从上游读取的模型', 'New API OpenAI channel configuration and fetched upstream models (Chinese UI)'),
      screenshot('new-api', 'verified-clients/newapi-policy.png', 'New API', 'v1.0.0-rc.53', 'New API 全局模型配置中的单渠道 Responses 转换策略', 'Channel-specific Responses conversion policy in New API (Chinese UI)'),
    ],
    related: ['authentication', 'chat-completions', 'grok'],
  },
  {
    slug: 'billing', category: 'account', audience: 'user', order: 130,
    title: { zh: '充值、订单与用量', en: 'Recharge, orders, and usage' },
    summary: { zh: '从充值和查订单，到核对一笔 API 扣费。', en: 'Add balance, check orders, and verify an API charge.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua', sources: [repositorySource],
    screenshots: [screenshot('billing', 'site/usage-filters.png', 'DaiGua', '0.2.30', '呆瓜本地测试实例的真实界面，使用记录筛选项', 'Actual Usage filters in a local DaiGua test instance (Chinese UI)')],
    related: ['api-keys', 'errors', 'troubleshooting'],
  },
  {
    slug: 'errors', category: 'support', audience: 'user', order: 140,
    title: { zh: '错误码', en: 'Error codes' },
    summary: { zh: '按状态码和错误文字定位鉴权、额度、限流和上游问题。', en: 'Use the status and message to diagnose authentication, quota, rate limits, and upstream failures.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua Gateway', sources: [repositorySource], screenshots: [],
    related: ['authentication', 'billing', 'troubleshooting'],
  },
  {
    slug: 'grok', category: 'api', audience: 'user', order: 150,
    title: { zh: 'Grok API 接入', en: 'Grok API integration' },
    summary: { zh: '用 Grok 分组验证文本请求并查看媒体接口。', en: 'Verify text with a Grok group and find the media endpoints.' },
    updatedAt: verifiedAt, clientVersion: 'Grok · Responses API', sources: [
      official('xAI developer quickstart', 'https://docs.x.ai/developers/quickstart'),
      repositorySource,
    ],
    screenshots: [],
    related: ['grok-cli', 'streaming', 'models'],
  },
  {
    slug: 'grok-cli', category: 'clients', audience: 'user', order: 160,
    title: { zh: '编程客户端接入', en: 'Connect coding clients' },
    summary: { zh: '配置 Grok CLI、Codex、Claude Code、OpenCode、OpenClaw、Hermes、WorkBuddy 与 ZCode。', en: 'Configure Grok CLI, Codex, Claude Code, OpenCode, OpenClaw, Hermes, WorkBuddy, and ZCode.' },
    updatedAt: verifiedAt, clientVersion: 'Grok Build · Codex · Claude Code · OpenCode · OpenClaw · Hermes Agent · WorkBuddy · ZCode',
    sources: [
      official('xAI Grok Build settings', 'https://docs.x.ai/build/settings'),
      official('OpenAI Codex configuration', 'https://developers.openai.com/codex/config-reference'),
      official('Anthropic Claude Code LLM gateway', 'https://code.claude.com/docs/en/llm-gateway', verifiedAt),
      official('Anthropic Claude Code authentication', 'https://code.claude.com/docs/en/authentication', verifiedAt),
      official('OpenCode providers', 'https://opencode.ai/docs/providers/', verifiedAt),
      official('OpenClaw model providers', 'https://docs.openclaw.ai/concepts/model-providers', verifiedAt),
      github('OpenClaw repository', 'https://github.com/openclaw/openclaw'),
      official('Hermes Agent providers', 'https://hermesagent.com/docs/zh-Hans/integrations/providers', verifiedAt),
      github('Hermes Agent repository', 'https://github.com/NousResearch/hermes-agent'),
      official('WorkBuddy model configuration', 'https://www.workbuddy.cn/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Model', verifiedAt),
      official('ZCode model configuration', 'https://zcode.z.ai/cn/docs/configuration', verifiedAt),
      repositorySource,
    ],
    screenshots: [
      screenshot('grok-cli', 'verified-clients/grok-build.png', 'Grok Build CLI', '1.0.116', 'Grok Build CLI 的 Responses 配置和本地测试结果', 'Grok Build CLI Responses configuration and local test result'),
      screenshot('grok-cli', 'verified-clients/codex.png', 'Codex CLI', '0.179.0', 'Codex CLI 载入呆瓜 Responses 供应商后的终端输出', 'Codex CLI terminal showing the DaiGua Responses provider'),
      screenshot('grok-cli', 'verified-clients/opencode.png', 'OpenCode', '1.19.6', 'OpenCode 从本地呆瓜读取模型并收到回复', 'OpenCode lists a model and receives a reply from local DaiGua'),
      screenshot('grok-cli', 'verified-clients/openclaw.png', 'OpenClaw', '2026.12.17', 'OpenClaw 检查自定义供应商，探测返回 ok', 'OpenClaw probes the custom provider and reports ok'),
      screenshot('grok-cli', 'verified-clients/hermes.png', 'Hermes Agent', 'v1.0.8 release source', 'Hermes Agent 使用自定义供应商收到本地 Chat 回复', 'Hermes Agent receives a local Chat reply using a custom provider'),
    ],
    related: ['grok', 'sdk-openai', 'troubleshooting'],
  },
  {
    slug: 'sillytavern', category: 'clients', audience: 'user', order: 170,
    title: { zh: 'SillyTavern 接入', en: 'SillyTavern integration' },
    summary: { zh: '通过 Custom OpenAI-compatible 连接酒馆。', en: 'Connect through Custom OpenAI-compatible.' },
    updatedAt: verifiedAt, clientVersion: 'SillyTavern 1.20.1 · Chat Completion',
    sources: [official('SillyTavern OpenAI-compatible guide', 'https://docs.sillytavern.app/usage/api-connections/openai/', verifiedAt), github('SillyTavern repository', 'https://github.com/SillyTavern/SillyTavern'), repositorySource],
    screenshots: [
      screenshot('sillytavern', 'verified-clients/sillytavern.png', 'SillyTavern', '1.20.1', 'SillyTavern 的自定义聊天补全来源、地址、模型及连接状态', 'SillyTavern custom Chat Completion source, URL, model, and connection state (Chinese UI)'),
    ],
    related: ['tavernai', 'chat-completions', 'troubleshooting'],
  },
  {
    slug: 'batch-images', category: 'clients', audience: 'user', order: 175,
    title: { zh: '批量生图', en: 'Batch image generation' },
    summary: { zh: '创建第一个任务，查看进度并下载结果。', en: 'Create your first job, check progress, and download images.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua', sources: [repositorySource],
    screenshots: [screenshot('batch-images', 'site/batch-create.png', 'DaiGua', '0.2.30', '呆瓜本地测试实例的真实界面，创建批量任务', 'Actual Create Batch Job form in a local DaiGua test instance (Chinese UI)')],
    related: ['api-keys', 'billing', 'troubleshooting'],
  },
  {
    slug: 'tavernai', category: 'clients', audience: 'user', order: 180,
    title: { zh: '酒馆 AI / TavernAI 兼容接入', en: 'TavernAI-compatible clients' },
    summary: { zh: '用字段对照表适配不同酒馆客户端。', en: 'Use a field map for different TavernAI-compatible clients.' },
    updatedAt: verifiedAt, clientVersion: 'TavernAI 2 v2.5.3 · OpenAI-compatible', sources: [github('TavernAI 2 v2.5.3', 'https://github.com/TavernAI/TavernAI/releases/tag/v2.5.3', verifiedAt), official('SillyTavern API connections', 'https://docs.sillytavern.app/usage/api-connections/', verifiedAt), repositorySource],
    screenshots: [
      screenshot('tavernai', 'verified-clients/tavernai.png', 'TavernAI 2', '2.5.3', 'TavernAI 2 自定义供应商和连接检查成功状态', 'TavernAI 2 custom provider with Connection established'),
    ],
    related: ['sillytavern', 'authentication', 'troubleshooting'],
  },
  {
    slug: 'models', category: 'api', audience: 'user', order: 190,
    title: { zh: '模型与协议兼容性', en: 'Models and protocol compatibility' },
    summary: { zh: '从 /v1/models 和 Key 分组确认实际可用模型。', en: 'Confirm available models through /v1/models and key groups.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua Gateway', sources: [repositorySource], screenshots: [],
    related: ['api-keys', 'grok', 'troubleshooting'],
  },
  {
    slug: 'troubleshooting', category: 'support', audience: 'user', order: 200,
    title: { zh: '常见问题排查', en: 'Troubleshooting' },
    summary: { zh: '按 Key、分组、模型、端点和上游顺序定位问题。', en: 'Troubleshoot keys, groups, models, endpoints, and upstreams in order.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua Gateway', sources: [repositorySource], screenshots: [],
    related: ['errors', 'models', 'security'],
  },
  {
    slug: 'security', category: 'support', audience: 'user', order: 210,
    title: { zh: '密钥安全', en: 'Key security' },
    summary: { zh: '安全保存、轮换和吊销 API Key。', en: 'Store, rotate, and revoke API keys safely.' },
    updatedAt: verifiedAt, clientVersion: 'DaiGua', sources: [repositorySource], screenshots: [],
    related: ['api-keys', 'authentication', 'troubleshooting'],
  },
]

export const baselineTopicSlugs = [
  'quick-start', 'api-keys', 'authentication', 'chat-completions', 'messages', 'embeddings', 'streaming',
  'sdk-openai', 'sdk-anthropic', 'sdk-gemini', 'new-api', 'billing', 'errors', 'install-guide',
] as const

export const docsCatalog: readonly DocsEntry[] = entries.map((entry) => ({
  ...entry,
  body: {
    zh: readMarkdown('zh', entry.slug),
    en: readMarkdown('en', entry.slug),
  },
}))

export function getDocsEntry(slug: string): DocsEntry | null {
  return docsCatalog.find((entry) => entry.slug === slug) || null
}

export function getDocsTitle(entry: DocsEntry, locale: DocsLocale): string {
  return entry.title[locale] || entry.title.en
}
