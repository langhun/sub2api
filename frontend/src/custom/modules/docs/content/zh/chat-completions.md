<!-- beginner -->
## 用 Chat Completions 发送一条消息

准备 [API Key](/docs/api-keys)、支持 Chat Completions 的分组和一条 [可用模型 ID](/docs/models)。下面选择与你的终端匹配的示例。替换 Key 和模型 ID。先测试纯文本。

**Windows PowerShell**

```powershell
$headers = @{ Authorization = 'Bearer sk-demo-replace-me' }
$body = @{
  model = 'REPLACE_WITH_MODEL_ID'
  messages = @(@{ role = 'user'; content = 'Reply only OK' })
} | ConvertTo-Json -Depth 5
$result = Invoke-RestMethod -Method Post -Uri 'https://api.daigua.icu/v1/chat/completions' -Headers $headers -ContentType 'application/json' -Body $body
$result.choices[0].message.content
```

**macOS、Linux 或 Git Bash**

```bash
curl -sS 'https://api.daigua.icu/v1/chat/completions' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","messages":[{"role":"user","content":"Reply only OK"}]}'
```

成功时在 `choices[0].message.content` 看到回复。报模型不可用时，先用同一把 Key 查模型，再确认它支持 Chat。若软件使用 Responses，请按 [Responses 示例](/docs/sdk-openai) 配置。

<!-- reference -->
## 请求与响应

`POST /v1/chat/completions` 接收 `model` 和 `messages`。`messages` 按对话顺序排列，多轮对话要带上你希望模型参考的消息。不同模型对可选参数的支持不同，先跑最小示例，再逐个添加。启用 `stream: true` 后按 [流式响应](/docs/streaming) 读取增量。
