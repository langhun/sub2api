<!-- beginner -->
## 1. Create a key in a Grok group

Open [API Keys](/keys) and create a dedicated test key. Choose the provider and an available Grok group. [List models](/docs/models) with that key and copy a text model ID. Verify other capabilities separately.

## 2. Send a text test

Run the following in macOS, Linux, or Git Bash. Replace the key and model. If **Use API Key** shows special instructions for the group, use the corresponding client configuration.

```bash
curl -sS 'https://api.daigua.icu/v1/responses' \
  -H 'Authorization: Bearer sk-demo-replace-me' \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_GROK_MODEL_ID","input":"Reply only OK","store":false}'
```

Look for JSON containing `id`, `output`, and assistant text, and check [Usage](/usage). For Grok Build and Codex, see [Coding clients](/docs/grok-cli).

## 3. Check three items if the test fails

1. Confirm group access and remaining quota.
2. Check the final `/v1/responses` path for a duplicated `/v1`.
3. Use a model ID returned for the same key. For 429, check the error and `Retry-After`.

For support, provide protocol, model, client version, time, and `X-Request-ID`. Remove the key and private content.

<!-- reference -->
## Protocols and media endpoints

| Feature | Path and prerequisites |
| --- | --- |
| Text | `POST /v1/responses`. Chat and Messages compatibility depends on group configuration. |
| Images | `POST /v1/images/generations` or `/v1/images/edits` with an enabled image model. |
| Video | `POST /v1/videos/generations`, then poll `GET /v1/videos/generations/{request_id}` using the returned ID. |
| Voice | `POST /v1/tts` or `POST /v1/stt`. Realtime voice uses the `/v1/realtime` WebSocket and requires group and upstream support. |

Use a group that supports embeddings for vector requests. `store: false` is a request parameter. Site usage, billing, and security records follow site policy.

## Verify the upstream as an administrator

Configure a supported Grok account type using **Account Management**. The official base URL for Grok API key accounts is `https://api.x.ai/v1`. Configure the group's models and capabilities, then test text and each enabled media endpoint with a dedicated key. Check rate limits and billing before sharing the group.
