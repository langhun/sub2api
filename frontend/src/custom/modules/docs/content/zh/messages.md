<!-- beginner -->
## 用 Anthropic Messages 发第一条消息

用支持 Messages 协议的分组创建 [API Key](/docs/api-keys)，确认 [模型 ID](/docs/models)。在 macOS、Linux 或 Git Bash 运行下方命令，或按 [Anthropic SDK](/docs/sdk-anthropic) 用 Python 测试。把示例中的 Key 和模型改成你自己的。

```bash
curl -sS 'https://api.daigua.icu/v1/messages' \
  -H 'x-api-key: sk-demo-replace-me' \
  -H 'anthropic-version: 2023-06-01' \
  -H 'content-type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","max_tokens":64,"messages":[{"role":"user","content":"Reply only OK"}]}'
```

收到 `content` 数组后，读取其中 `type` 为 `text` 的块。若报 404，确认实际路径是 `/v1/messages`。报模型或参数错误时先保留 `model`、`messages`、`max_tokens`，逐项核对，并确认分组开放该模型。

<!-- reference -->
## 鉴权和消息格式

保存 SDK 的 Base URL 时使用站点根地址，由 SDK 拼接 `/v1/messages`。手写请求用 `x-api-key` 和 `anthropic-version`。系统提示是请求顶层的 `system` 字段，用户和助手消息放在 `messages`。如需流式，请参考 [流式响应](/docs/streaming)。
