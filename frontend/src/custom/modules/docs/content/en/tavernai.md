<!-- beginner -->
## 1. Check that you are running TavernAI 2

These steps were tested on TavernAI 2 v2.5.3 for Windows. Use the [official release](https://github.com/TavernAI/TavernAI/releases/tag/v2.5.3) to get that version. If you are using [SillyTavern](/docs/sillytavern), follow its separate guide.

[Create a DaiGua API key](/docs/api-keys) in a group that supports Chat Completions and [find an available model ID](/docs/models).

## 2. Set up the connection

Click **AI Provider** at the bottom of the sidebar to open **AI Provider Connection**.

| Field | Value |
| --- | --- |
| Provider | `Custom` |
| Base Provider | `OpenAI` |
| API Address | `https://api.daigua.icu`. Use the site root and leave **Use direct API address** off so the client appends the selected endpoint. |
| Model Endpoint | `Chat Completions API (/v1/chat/completions)` |
| Model ID | The exact ID from your model list. **Load** can also fetch available models for the current key. |
| API key | The DaiGua key you created. |

![TavernAI 2 custom provider with Connection established](asset:verified-clients/tavernai.png "TavernAI 2 2.5.3 in the local test environment")

## 3. Verify the connection

Clear **Skip connection check** and click **Connect**. Look for **Connection established**. Open or create a chat and send a short message. In DaiGua, [Usage](/usage) shows which key and model handled the request.

<!-- reference -->
## Check the actual request path

With these settings a Chat request goes to `/v1/chat/completions`. For another release, check whether its address field expects a base URL or a full endpoint. For 401, verify the key. For 404, check the final path and model. Verify the same key with the [minimal Chat request](/docs/chat-completions).
