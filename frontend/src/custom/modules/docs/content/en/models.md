<!-- beginner -->
## List models with the key you will use

In [API Keys](/keys), check the key's status and group. Replace the example key below. If **Use API Key** shows a different endpoint for your group, use that endpoint.

Windows PowerShell

```powershell
$headers = @{ Authorization = 'Bearer sk-demo-replace-me' }
$result = Invoke-RestMethod 'https://api.daigua.icu/v1/models' -Headers $headers
$result.data | Select-Object -ExpandProperty id
```

macOS, Linux, or Git Bash

```bash
curl -sS 'https://api.daigua.icu/v1/models' -H 'Authorization: Bearer sk-demo-replace-me'
```

Copy a suitable `id` from `data` into the client's model field. Native Gemini clients can use `GET /v1beta/models` with `x-goog-api-key`. This returns `models[].name`, which may include the `models/` prefix. Use the model name portion after `/models/` in a request path.

## If the model is missing

Check the key's group and protocol, and verify subscription or group access. Send a minimal request through the intended protocol. A listed model may support text while lacking a specific tool or image capability.

<!-- reference -->
## Model IDs and routing

The client sends a model ID. A group may map that public ID to an upstream model. Check group configuration, site guidance, and actual requests for capability. If behavior changes for the same ID, record the protocol, time, model, group, and request ID for support.
