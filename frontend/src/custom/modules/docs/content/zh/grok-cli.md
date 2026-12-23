<!-- beginner -->
## 1. 先确定客户端用哪个协议

在客户端设置里填本站 Key、接口地址和模型 ID。先 [创建独立 Key](/docs/api-keys)，再用它 [查模型](/docs/models)。如果使用 Grok，先按 [Grok API](/docs/grok) 验证一条文本请求。

| 客户端 | 选择的协议 | Base URL 示例 |
| --- | --- | --- |
| Grok Build、Codex | Responses | `https://api.daigua.icu/v1` |
| Claude Code | Messages | `https://api.daigua.icu` |
| OpenCode、OpenClaw、Hermes Agent、WorkBuddy | 支持时选择 OpenAI Chat Completions | `https://api.daigua.icu/v1` |
| ZCode | 在自定义供应商中选与分组匹配的 API 格式 | Chat/Responses 用 `https://api.daigua.icu/v1`，Messages 用站点根地址 |

下方实拍中的回环地址和模型是本地测试用值。实际接入时请使用上表中的站点地址，以及你的 Key 能查到的模型 ID。

## 2. 按你正在用的客户端配置

### Grok Build CLI

在 [API 密钥](/keys) 的 **使用密钥** 中选 Grok CLI 和对应系统。备份并合并 `~/.grok/config.toml`，尽量用环境变量 `XAI_API_KEY`。检查生成配置的 `[endpoints]`、`[auth]` 和 `[model."…"]`，特别是 `api_backend = "responses"` 和实际模型 ID。运行 `grok --version` 和 `grok inspect` 检查配置，再用 [xAI 官方设置](https://docs.x.ai/build/settings) 对照本机版本的字段。

![Grok Build CLI 的 Responses 配置和本地测试结果](asset:verified-clients/grok-build.png "Grok Build CLI 1.0.116 · 实际运行界面（本地测试）")

### Codex CLI

先运行 `codex --version`，备份 `~/.codex/config.toml`（Windows 为 `%USERPROFILE%\.codex\config.toml`）。保留文件中的其他配置。在启动 Codex 的终端把 `DAIGUA_API_KEY` 设置成本站 Key，再合并下方配置。


```toml
model = "REPLACE_WITH_MODEL_ID"
model_provider = "daigua"

[model_providers.daigua]
name = "DaiGua"
base_url = "https://api.daigua.icu/v1"
env_key = "DAIGUA_API_KEY"
wire_api = "responses"
```

运行 `codex exec "Reply only OK"`。更多配置见 [Codex 官方参考](https://developers.openai.com/codex/config-reference)。

![Codex CLI 载入呆瓜 Responses 供应商后的终端输出](asset:verified-clients/codex.png "Codex CLI 0.179.0 · 实际运行界面（本地测试）")

### Claude Code

使用 [Claude Code 网关配置](/docs/sdk-anthropic)，先验证 Messages，再用客户端发一条短消息。

### OpenCode

按 [OpenCode 官方供应商文档](https://opencode.ai/docs/providers/) 安装并检查版本。在项目目录创建或合并 `opencode.json`。在终端设置 `DAIGUA_API_KEY`，替换模型 ID 后启动 `opencode`，在模型列表选择刚添加的 DaiGua 模型。


```json
{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "daigua": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "DaiGua",
      "options": {
        "baseURL": "https://api.daigua.icu/v1",
        "apiKey": "{env:DAIGUA_API_KEY}"
      },
      "models": { "REPLACE_WITH_MODEL_ID": { "name": "DaiGua model" } }
    }
  }
}
```

![OpenCode 从本地呆瓜读取模型并收到回复](asset:verified-clients/opencode.png "OpenCode 1.19.6 · 实际运行界面（本地测试）")

### OpenClaw 和 Hermes Agent

- **OpenClaw**。在配置的 `models.providers` 添加自定义供应商。填 `baseUrl`、`apiKey`、`api: "openai-completions"`，并把模型真实 ID 登记到该供应商的 `models`。选定模型后，可用 `openclaw models status --probe --probe-provider daigua` 检查这个供应商能否访问，再发短消息。版本有差异时看 [官方 Model Providers](https://docs.openclaw.ai/concepts/model-providers)。
![OpenClaw 检查自定义供应商，探测返回 ok](asset:verified-clients/openclaw.png "OpenClaw 2026.12.17 · 实际运行界面（本地测试）")

- **Hermes Agent**。运行 `hermes model`，进入自定义供应商流程，按提示填 Base URL、API Key 和模型 ID。选择 OpenAI 兼容的 Chat 请求模式，再启动客户端测试。参考 [官方供应商配置](https://hermesagent.com/docs/zh-Hans/integrations/providers)。

![Hermes Agent 配置自定义供应商和模型的实际终端](asset:verified-clients/hermes.png "Hermes Agent v1.0.8 source · 实际运行界面（本地测试）")

### WorkBuddy 和 ZCode

- **WorkBuddy**。从 **设置 → 模型 → 自定义** 添加模型。填 API 地址、Key 和模型 ID。能自动拼接 OpenAI 路径时，只填 Base URL。若使用自定义协议，按该版本的页面提示填完整端点。字段位置看 [WorkBuddy 官方实拍](https://www.workbuddy.cn/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Model#自定义模型)。
- **ZCode**。在模型选择器进入 **添加供应商 → 创建自定义供应商**，填写名称、Base URL、API 格式、Key 和实际模型 ID，保存后选择模型。界面见 [ZCode 官方实拍](https://zcode.z.ai/cn/docs/configuration#custom-provider)。

## 3. 发送测试并确认

先在空会话发送「只回复 OK」，然后打开本站 [使用记录](/usage) 核对时间和模型。如果失败，核对 Key、协议对应的最终请求路径，以及模型 ID 是否来自这把 Key。仍有问题时发客户端完整版本、脱敏路径、错误和 `X-Request-ID`。

<!-- reference -->
## 配置核对

环境变量应在启动客户端的同一个终端里设置。`env_key` 填变量名，实际密钥保存在变量值。CLI 具有工具和工作目录设置，首次只验证短文本响应。按客户端的实际版本查看官方文档。
