<!-- beginner -->
## 1. Get your key, URL, and model ID

Sign in and open [API Keys](/keys) in the sidebar. Click **Create API Key**, enter a name such as “First test,” and select a provider and group that support the model and protocol you need. After saving, copy the key and open **Use API Key** on the same row to find the client configuration.

- Copy the **API key** from the key row. Enter it only in a client you trust.
- Get the **base URL** for your client from **Use API Key**. Most OpenAI-compatible clients use `https://api.daigua.icu/v1`.
- Use your new key to [list models](/docs/models) and copy a **model ID**.

![Create API Key dialog with name, provider, group, and advanced options](asset:site/create-key.png "Actual Create API Key dialog in a local DaiGua test instance (Chinese UI)")

## 2. Send a test message

- **In a chat application**. Add a custom provider, choose its supported [protocol](/docs/authentication), and enter the URL, key, and model ID. Turn off tools and attachments for this test and send “Reply only OK.”
- **In a terminal**. Use the minimal example in [Chat Completions](/docs/chat-completions), [Responses and the OpenAI SDK](/docs/sdk-openai), [Anthropic Messages](/docs/messages), or the [Gemini SDK](/docs/sdk-gemini).

## 3. Confirm it worked

Look for a model reply in the client, or HTTP 200 and assistant text in the terminal. To check which group served the request, open [Usage](/usage) and filter by time and key.

## If the request fails

- Missing group or model. Recheck the selected provider, [list visible models](/docs/models), or ask site support which groups your account can use.
- Sign-in page or HTML response. Check the API address and look for a missing or duplicated `/v1`.
- Authentication, quota, or rate-limit error. Match the HTTP status and error message in [Error codes](/docs/errors).

<!-- reference -->
## Base URLs at a glance

| Client | Base URL | Example request path |
| --- | --- | --- |
| OpenAI SDK or compatible client | `https://api.daigua.icu/v1` | `/v1/chat/completions` or `/v1/responses` |
| Anthropic SDK or Claude Code | `https://api.daigua.icu` | `/v1/messages` |
| Google Gen AI Python SDK | `https://api.daigua.icu` | `/v1beta/models/{model}:generateContent` |

If **Use API Key** shows a group-specific address for a client, use the corresponding configuration from the dialog.
