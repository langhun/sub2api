<!-- beginner -->
## 1. Identify your application and version

TavernAI and [SillyTavern](/docs/sillytavern) are separate projects. Check the About screen, install directory, or release page. Use the [official TavernAI repository](https://github.com/TavernAI/TavernAI) to confirm whether your version accepts a custom OpenAI-compatible address, key, and model. If it has no custom URL field, use [SillyTavern's custom connection](/docs/sillytavern) or another client with explicit support.

## 2. Map the connection fields

[Create a Chat-compatible key](/docs/api-keys) and [get its model ID](/docs/models). Open the application's API or connection settings.

| Field | Value |
| --- | --- |
| Base URL / API Base / Reverse Proxy if it expects a base | `https://api.daigua.icu/v1` |
| Full Chat Completions URL if explicitly required | `https://api.daigua.icu/v1/chat/completions` |
| API Key | The dedicated DaiGua key you created |
| Model | Exact ID copied from the model list |

## 3. Send a short message

Save and start a new chat. Send “Reply only OK.” Check the reply and [Usage](/usage). For 404, check whether the client duplicates part of the URL. For 401, check the key and group. If you get no response, verify with the [minimal Chat request](/docs/chat-completions) and note the client version, final path, and `X-Request-ID`.

<!-- reference -->
## URL fields differ by version

Some versions use Reverse Proxy for a base URL. Others expect a complete request URL. Check your version's instructions and final request. A Chat request should reach `/v1/chat/completions`.
