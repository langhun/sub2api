<!-- beginner -->
## Identify your client's protocol

Open [API Keys](/keys) and click **Use API Key** on the relevant row. A **Base URL** is the address a client appends an API path to. Check the request it sends when troubleshooting.

| Client or protocol | Typical DaiGua base URL | Authentication for manual HTTP requests |
| --- | --- | --- |
| OpenAI Chat or Responses | `https://api.daigua.icu/v1` | `Authorization: Bearer API_KEY` |
| Anthropic Messages or Claude Code | `https://api.daigua.icu` | `x-api-key: API_KEY` and `anthropic-version: 2023-06-01`. For Claude Code, use the [gateway configuration](/docs/sdk-anthropic). |
| Native Gemini | `https://api.daigua.icu` for the Google Gen AI SDK and `/v1beta` in REST request paths | `x-goog-api-key: API_KEY` |

Use any group-specific address displayed for that client in the dialog. Replace `API_KEY` with the key created on DaiGua.

## Check the URL

Use the same protocol to [list models](/docs/models), then send a [first request](/docs/quick-start). A JSON model list verifies basic connectivity and authentication. For 401, check the key, spacing, and auth header. For HTML or 404, check the final path for a missing or duplicated `/v1`.

<!-- reference -->
## Record the final request path

The OpenAI SDK appends `/models` to a base such as `https://api.daigua.icu/v1`. The Anthropic SDK appends `/v1/messages` to the site root. Save the final path and `X-Request-ID` response header if present. Keep the key out of URLs and support requests.
