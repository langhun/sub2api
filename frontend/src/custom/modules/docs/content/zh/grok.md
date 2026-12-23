<!-- beginner -->
## 1. 创建 Grok 分组的 Key

登录 [API 密钥](/keys) 并创建独立测试 Key。先选 **厂商**，再选站点提供的 Grok 分组。用这把 Key [查模型](/docs/models)，复制一个文本模型 ID。其他能力稍后单独验证。

## 2. 发一条文本测试

在 macOS、Linux 或 Git Bash 中执行下面的命令，替换 Key 和模型。如果 **使用密钥** 弹窗为该分组提供了专项配置，按对应客户端配置使用。

```bash
curl -sS 'https://api.daigua.icu/v1/responses' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_GROK_MODEL_ID","input":"Reply only OK","store":false}'
```

终端返回带 `id`、`output` 和助手文本的 JSON 后，可打开 [使用记录](/usage) 查这笔请求。用 Grok Build 或 Codex 可继续看 [编程客户端配置](/docs/grok-cli)。

## 3. 测试失败时查这三项

1. Key 的 Grok 分组和额度是否有效。
2. 最终路径是否为 `/v1/responses`，有没有重复 `/v1`。
3. 模型 ID 是否来自这把 Key 的列表。若收到 429，查看错误文字和 `Retry-After`。

仍有问题时提供协议、模型 ID、客户端版本、时间和 `X-Request-ID`。发送前移除 Key 和私人内容。

<!-- reference -->
## 协议和媒体端点

| 能力 | 路径和前提 |
| --- | --- |
| 文本 | `POST /v1/responses`。Chat 或 Messages 兼容情况以分组和实测为准。 |
| 图片 | `POST /v1/images/generations` 或 `/v1/images/edits`，用已经开放的图片模型。 |
| 视频 | `POST /v1/videos/generations`，保存请求 ID 后查询 `GET /v1/videos/generations/{request_id}`。 |
| 语音 | `POST /v1/tts`、`POST /v1/stt`。实时语音使用 `/v1/realtime` WebSocket，取决于分组和上游能力。 |

Embedding 使用独立支持向量的分组。`store: false` 属于请求参数，站点的用量、计费和安全记录由本站规则管理。

## 管理员验证上游

在 **账号管理** 配置站点支持的 Grok 账号类型。Grok API Key 账号官方地址为 `https://api.x.ai/v1`。通过分组配置可用模型和能力，再用单独的测试 Key 分别验证文本与已开放的媒体端点，发布给用户前核对限流和实际计费。
