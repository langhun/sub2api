<!-- beginner -->
## 先看客户端用哪种协议

登录 [API 密钥](/keys)，打开该行的 **使用密钥**。**Base URL** 是客户端发请求前使用的地址前缀。软件可能把它叫做「接口地址」或「API 地址」。按真实发出的请求确认，而不是只看客户端字段名。

| 客户端/协议 | 呆瓜地址通常填什么 | 手动发 HTTP 请求时的鉴权 |
| --- | --- | --- |
| OpenAI Chat / Responses | `https://api.daigua.icu/v1` | `Authorization: Bearer API_KEY` |
| Anthropic Messages / Claude Code | `https://api.daigua.icu` | `x-api-key: API_KEY`，带 `anthropic-version: 2023-06-01`。Claude Code 按 [网关方式](/docs/sdk-anthropic) 配置。 |
| Gemini 原生协议 | Google Gen AI SDK 填 `https://api.daigua.icu`，REST 请求用 `/v1beta` | `x-goog-api-key: API_KEY` |

如果弹窗为该分组给出了专项地址，请使用对应配置。把 `API_KEY` 替换为刚创建的站内密钥。登录密码和第三方官方 Key 都不能代替它。

## 怎样确认地址填对了

用相同协议 [查询模型](/docs/models)，然后按 [第一次调用](/docs/quick-start) 发送最小消息。收到 JSON 和可用模型，表示地址与鉴权已通过基础验证。若报 401，检查 Key、空格和鉴权头。若收到 HTML 或 404，检查最终路径有没有缺失或重复的 `/v1`。

<!-- reference -->
## 排查时记录完整路径

例如，OpenAI SDK 会在 `https://api.daigua.icu/v1` 后追加 `/models`。Anthropic SDK 会在站点根地址后追加 `/v1/messages`。记录最终路径和响应头里的 `X-Request-ID`（如有），不要把 Key 放在 URL 中或发给支持人员。
