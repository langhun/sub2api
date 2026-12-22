<!-- beginner -->
## 1. Prepare a dedicated key and channel

This guide assumes you administer New API. [Create a dedicated DaiGua key](/docs/api-keys), [list models](/docs/models), and check protocol support for the group. In New API v1.0.0-rc.53, open **Channels → Create Channel → OpenAI**.

| Channel field | Value |
| --- | --- |
| Base URL | `https://api.daigua.icu`. The OpenAI channel appends the `/v1/…` path. |
| API Key | The dedicated DaiGua key. |
| Models | Model IDs visible to that key. |

Choose **Fetch from upstream**, select the model to publish, and save the channel. Record its numeric ID from the channel list. Downstream clients use a token issued by New API. Keep the DaiGua key in the channel configuration.

![New API OpenAI channel configuration and fetched upstream models (Chinese UI)](asset:verified-clients/newapi-channel.png "New API v1.0.0-rc.53 in the local test environment")

## 2. Test both connections

Send a short [Chat](/docs/chat-completions) or [Responses](/docs/sdk-openai) request directly to DaiGua, then repeat through New API with its downstream token. Both requests should return a reply. Check the request path in DaiGua [Usage](/usage).

## 3. Convert protocols only when needed

If the downstream can only send `/v1/chat/completions` and the target requires `/v1/responses`, check whether your New API version provides Chat Completions to Responses under **System Settings → Models → Global Model Configuration**. If supported, turn off request body passthrough for the channel and globally. Enable conversion for the tested channel and exact model only. Check the [official documentation](https://docs.newapi.pro/en) and your version's configuration fields.

![Channel-specific conversion policy in Global Model Configuration](asset:verified-clients/newapi-policy.png "New API v1.0.0-rc.53 conversion settings in the local test instance")

## 4. Verify conversion with a New API token

In New API, open **API Keys** and create a token in a group with access to the configured channel. Replace `127.0.0.1:13714` with your **New API** address and use a model ID published by that channel. Set `NEW_API_TOKEN` in your current terminal to the downstream token.

```bash
curl -sS http://127.0.0.1:13714/v1/chat/completions \
  -H "Authorization: Bearer $NEW_API_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"model":"REPLACE_WITH_MODEL_ID","messages":[{"role":"user","content":"Reply only OK"}],"stream":false}'
```

- A regular request should return HTTP 200 and Chat JSON. Read the reply in `choices[0].message.content`.
- For streaming, change `"stream":false` to `"stream":true` and add `-N` to `curl`. Expect `chat.completion.chunk` events followed by `[DONE]`.
- In DaiGua [Usage](/usage), filter by time, key, and model. When conversion is active, the inbound endpoint is `/v1/responses` for both requests. With conversion disabled in the test environment, the regular request reaches DaiGua as `/v1/chat/completions`.

<!-- reference -->
## Conversion policy and common errors

These fields were checked against the global model settings in New API v1.0.0-rc.53. Use a channel-specific policy when the installed version exposes this configuration. Replace `123` with the actual channel ID and replace the model with the inbound ID. Escape regex metacharacters as required.


```json
{
  "enabled": true,
  "all_channels": false,
  "channel_ids": [123],
  "model_patterns": ["^REPLACE_WITH_MODEL_ID$"]
}
```

- Inbound path is still Chat. Check both passthrough switches, the channel ID, and the model pattern.
- 404/405. Look for a duplicated `/v1/v1`.
- 401. Confirm that the New API downstream token and DaiGua channel key are in their proper locations.
- Conversion setting is missing. Use a protocol that the channel and installed version already support.
