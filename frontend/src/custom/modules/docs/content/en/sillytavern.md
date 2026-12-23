<!-- beginner -->
## 1. Prepare the connection details

Use the [official SillyTavern guide](https://docs.sillytavern.app/usage/api-connections/openai/) to check that your version supports a custom Chat Completion source in **API Connections**. Create a [DaiGua key](/docs/api-keys) for a group with Chat access and copy a [model ID](/docs/models).

## 2. Choose the custom source

In SillyTavern 1.20.1, click the plug icon to open **API Connections**. Choose **Chat Completion** as the API and **Custom (OpenAI-compatible)** for **Chat Completion Source**.

| Field | Value |
| --- | --- |
| Custom Endpoint (Base URL) | `https://api.daigua.icu/v1`, or the group-specific URL in **Use API Key**. |
| Custom API Key | The dedicated DaiGua key you created. |
| Enter a Model ID or Available Models | Enter the exact model ID or choose it from the loaded list. |

![SillyTavern custom Chat Completion source, URL, model, and connection state (Chinese UI)](asset:verified-clients/sillytavern.png "SillyTavern 1.20.1 in the local test environment")

## 3. Verify the connection

Click **Connect**, then **Test Message** if available, or send “Reply only OK” in a new chat. Look for a reply and check [Usage](/usage) by time and model. Verify plain text first, then add character cards, tools, or streaming one at a time.

## Common issues

- Empty model list. Check that `/v1/models` returns models with that key.
- 404. Use the URL through `/v1`. SillyTavern appends `/chat/completions`.
- Connected but no reply. Try the [raw Chat request](/docs/chat-completions) with the same model, and turn off optional features. Share the version and `X-Request-ID` if the issue persists.

<!-- reference -->
## Compatibility options

Keep the default `Prompt Post-Processing` for your first connection. When an error identifies message order, tools, or system prompt compatibility, consult the [official connection guide](https://docs.sillytavern.app/usage/api-connections/openai/). For older versions or forks with other fields, see [TavernAI](/docs/tavernai).
