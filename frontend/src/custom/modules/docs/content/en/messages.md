<!-- beginner -->
## Send your first Anthropic Messages request

Create an [API key](/docs/api-keys) in a group that supports Messages, then find an [available model ID](/docs/models). Run the command from macOS, Linux, or Git Bash, or use Python in the [Anthropic SDK guide](/docs/sdk-anthropic). Replace the example key and model.

```bash
curl -sS 'https://api.daigua.icu/v1/messages' \
  -H 'x-api-key: sk-demo-replace-me' \
  -H 'anthropic-version: 2023-06-01' \
  -H 'content-type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","max_tokens":64,"messages":[{"role":"user","content":"Reply only OK"}]}'
```

Read the `text` blocks in the `content` array. For 404, check the final `/v1/messages` path. For a model or parameter error, check `model`, `messages`, and `max_tokens` in the minimal request and verify the group's model access.

<!-- reference -->
## Authentication and message format

Set your SDK base URL to the site root. The SDK appends `/v1/messages`. For raw HTTP, send `x-api-key` and `anthropic-version`. Use the top-level `system` field for system instructions and put user and assistant messages in `messages`. See [Streaming responses](/docs/streaming) when enabling streaming.
