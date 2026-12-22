# 呆瓜帮助中心维护说明

站内入口是登录后的「帮助文档」`/docs`。目录在 `catalog.ts`，正文在 `content/zh` 与 `content/en`。批量生图页内的「使用说明」也链接到 `/docs/batch-images`。

## 本次逐篇检查

| 文章 | 改写与核对范围 |
| --- | --- |
| 第一次调用 | 从创建密钥到收到文本，核对入口、地址、选模型及三种协议 |
| 客户端安装指南 | 官方安装入口、系统环境、版本检查与安装后验证 |
| 创建密钥与选择分组 | 真实创建弹窗、厂商、分组、状态、高级选项及轮换 |
| 鉴权与 Base URL | 三种地址前缀、鉴权头、版本头和实际请求路径 |
| Chat Completions | Windows PowerShell 和 Bash 请求、响应字段和流式入口 |
| Anthropic Messages | 版本头、最小请求、模型和文本块 |
| Embeddings | 向量用途、请求字段、响应维度和重建索引 |
| 流式响应 | Chat、Responses、Messages、Gemini 事件和结束状态 |
| OpenAI SDK 与 curl | Python、Node.js、Responses 和 Chat 切换 |
| Anthropic SDK 与 Claude Code | Python SDK、Claude Code 网关变量、鉴权冲突 |
| Gemini SDK 与 CLI | 原生模型列表、SDK 根地址、v1beta，CLI 按版本核实 |
| 把呆瓜接入 New API | 两端令牌、上游根地址、单渠道转换及验证条件 |
| 充值、订单与用量 | 余额、订阅、Key 限额、支付入口、真实用量筛选和退款状态 |
| 错误码 | HTTP 状态、协议错误结构与排查动作 |
| Grok API 接入 | Responses、图片、视频、语音和管理员上游核对 |
| 编程客户端接入 | Grok Build、Codex、Claude Code、OpenCode、OpenClaw、Hermes Agent、WorkBuddy、ZCode |
| SillyTavern 接入 | 自定义 Chat Completion、连接测试和 Post-Processing |
| 批量生图 | 页内指南、真实创建弹窗、提交、结果、失败重试和 API |
| 酒馆 AI / TavernAI 兼容接入 | 项目和版本识别、字段对照、完整与前缀地址 |
| 模型与协议兼容性 | OpenAI 与 Gemini 模型列表、ID 和分组能力 |
| 常见问题排查 | 最小复现、订单与请求入口、诊断信息 |
| 密钥安全 | 按客户端分配、泄露处理和截图脱敏 |

旧版的 13 张参考布局已移除。保留呆瓜 0.2.30 的三张真实站内图。WorkBuddy 和 ZCode 继续链接官方实拍。其余 10 款第三方软件新增 11 张实际运行截图，New API 有渠道和转换策略两张。英文教程沿用同一批实拍，并注明是本地测试。

## 第三方客户端实测

所有调用经隔离的呆瓜 0.2.30 测试实例发往本地 SmolLM2。截图里的模型 ID 是本地路由别名。Gemini 和 Grok Build 使用本地协议适配，`127.0.0.1` 是测试地址，读者接入时应填教程中的站点地址。本轮没有使用生产密钥或购买上游额度。

| 客户端 | 实拍版本 | 核对内容 |
| --- | --- | --- |
| Grok Build CLI | 1.0.116 | 加载自定义 Responses 配置，并向本地呆瓜发送测试请求 |
| Codex CLI | 0.179.0 | 自定义 Responses Provider 并收到短文本回复 |
| Claude Code | 2.1.354 | Anthropic 网关变量生效，通过 Messages 收到短文本回复 |
| OpenCode | 1.19.6 | 自定义供应商、模型列表和 Chat 回复 |
| OpenClaw | 2026.12.17 | 加载自定义模型，供应商探测返回 ok |
| Hermes Agent | v1.0.8 发布源码，Python 包版本 1.0.6 | Python 3.14 环境中加载自定义模型，收到 Chat 回复 |
| Gemini CLI | 0.74.1 | Gemini API Key 登录方式、自定义地址和原生 Gemini 请求回复 |
| SillyTavern | 1.20.1 | 自定义 Chat Completion 来源，实际测试消息成功 |
| TavernAI 2 | 2.5.3 | 自定义 OpenAI 来源，关闭跳过检查后连接成功 |
| New API | v1.0.0-rc.53 | 下游令牌发起普通和流式 Chat 请求，两次均转给呆瓜 Responses 接口 |

同一隔离实例的 New API 转换对照（2026-12-22，呆瓜 0.2.30，本地 SmolLM2）。

| 转换策略 | 下游请求 | 呆瓜入站 | 下游收到 |
| --- | --- | --- | --- |
| 开启 | `POST /v1/chat/completions`，普通请求 | `POST /v1/responses` | HTTP 200，`chat.completion` JSON 和助手文本 |
| 开启 | `POST /v1/chat/completions`，流式请求 | `POST /v1/responses` | HTTP 200，`chat.completion.chunk` 文本增量、`finish_reason: stop` 和 `[DONE]` |
| 关闭 | `POST /v1/chat/completions`，普通请求 | `POST /v1/chat/completions` | HTTP 200，`chat.completion` JSON |
| 恢复 | `POST /v1/chat/completions`，普通请求 | `POST /v1/responses` | HTTP 200，`chat.completion` JSON |

2026-12-22 从本机核对了 27 个去重后的站外地址。11 个打开了预期的官方页面。OpenAI 的 3 个地址返回 403，Anthropic API 的 2 个地址跳到了地区限制页，xAI、Google、GitHub 和 Codex 配置页有 11 个地址未能从本机连通。文章保留官方来源，未能打开的页面不显示当日核验日期。通过 GitHub 官方内容接口另外核实了 New API v1.0.0-rc.53 的协议转换策略字段。

## 文章、来源与图片

1. 保留既有 slug，新增主题时同时添加中英 Markdown，并在目录登记。先写入口、前提、步骤、成功标志和常见问题。
2. 初次操作放在 `<!-- beginner -->` 后，协议与进阶配置放在 `<!-- reference -->` 后。
3. 按控制台实际标签和网关路由核对字段。第三方以对应版本的官方来源为准，版本未确认时引导读者执行版本命令。
4. 只使用已核实的真实截图。站内截图用隔离测试账号，只截操作区域，避开密钥、邮箱、余额和私人内容。第三方截图须核对发布方、版本和复用许可，未确认时链接到官方截图页面。
5. 本地截图登记在 `catalog.ts`，注明来源、版本、日期、替代文本和图注。Markdown 使用 `asset:` 引用。
6. 用 `pnpm docs:check`、文档 Vitest、lint 和类型检查验收，再用桌面和手机宽度检查导航、搜索、链接、代码复制及图片放大。

## 修订历史与发布

正式版本中的 Markdown 是文章基础版本。用户提交的编辑先进入待审核，管理员通过后才对读者生效。审核和回滚保留历史。

本次重写包含一次数据库迁移。迁移将已有修订标成上一版归档，保留原文字、审核状态和记录。归档修订仍可在历史查看。要采用其中的部分内容，将需要的段落合并进新版后重新提交。以后新提交的修订照常可审核。上线时核对六篇曾被已审中文修订覆盖的主题 `grok`、`grok-cli`、`sdk-openai`、`sdk-anthropic`、`sdk-gemini`、`new-api`，确认正文来自新版本，并能在历史看到旧记录。
