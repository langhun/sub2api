<!-- beginner -->
## Send a message with Chat Completions

Get an [API key](/docs/api-keys), a group that supports Chat Completions, and an [available model ID](/docs/models). Pick the example for your terminal and replace the key and model ID. Start with plain text.

Windows PowerShell

```powershell
$headers = @{ Authorization = 'Bearer sk-demo-replace-me' }
$body = @{
  model = 'REPLACE_WITH_MODEL_ID'
  messages = @(@{ role = 'user'; content = 'Reply only OK' })
} | ConvertTo-Json -Depth 5
$result = Invoke-RestMethod -Method Post -Uri 'https://api.daigua.icu/v1/chat/completions' -Headers $headers -ContentType 'application/json' -Body $body
$result.choices[0].message.content
```

macOS, Linux, or Git Bash

```bash
curl -sS 'https://api.daigua.icu/v1/chat/completions' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","messages":[{"role":"user","content":"Reply only OK"}]}'
```

Look for the reply in `choices[0].message.content`. If the model is unavailable, list models with the same key and confirm Chat support. If the client uses Responses, follow the [Responses example](/docs/sdk-openai).

<!-- reference -->
## Request and response

`POST /v1/chat/completions` accepts `model` and `messages`. Arrange `messages` in conversation order and include the history the model needs for each request. Optional parameters vary by model, so add them after the minimal request works. For `stream: true`, follow [Streaming responses](/docs/streaming).
