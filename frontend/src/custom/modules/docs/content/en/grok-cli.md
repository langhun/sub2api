<!-- beginner -->
## 1. Identify the client's protocol

You need a DaiGua key, base URL, and model ID. [Create a dedicated key](/docs/api-keys) and [list its models](/docs/models). With a Grok group, verify text first in the [Grok API guide](/docs/grok).

| Client | Protocol | Example base URL |
| --- | --- | --- |
| Grok Build, Codex | Responses | `https://api.daigua.icu/v1` |
| Claude Code | Messages | `https://api.daigua.icu` |
| OpenCode, OpenClaw, Hermes Agent, WorkBuddy | OpenAI Chat Completions when supported | `https://api.daigua.icu/v1` |
| ZCode | Match the custom provider's API format to your group | `https://api.daigua.icu/v1` for Chat/Responses or site root for Messages |

The captures below show a local address and model. When connecting to DaiGua, use the site URL above and a model ID listed for your key.

## 2. Configure your client

### Grok Build CLI

In [API Keys](/keys), open **Use API Key** and choose Grok CLI and your system. Back up `~/.grok/config.toml` before merging the configuration. Prefer the `XAI_API_KEY` environment variable. Check `[endpoints]`, `[auth]`, and `[model."…"]`, especially `api_backend = "responses"` and the model ID. Run `grok --version` and `grok inspect`. Check your installed version against the [official xAI settings](https://docs.x.ai/build/settings).

![Grok Build CLI Responses configuration and local test result](asset:verified-clients/grok-build.png "Grok Build CLI 1.0.116 in the local test environment")

### Codex CLI

Run `codex --version` and back up `~/.codex/config.toml` (on Windows, `%USERPROFILE%\.codex\config.toml`). Keep existing configuration you still need. Set `DAIGUA_API_KEY` in the terminal where you will run Codex, then merge the following configuration.


```toml
model = "REPLACE_WITH_MODEL_ID"
model_provider = "daigua"

[model_providers.daigua]
name = "DaiGua"
base_url = "https://api.daigua.icu/v1"
env_key = "DAIGUA_API_KEY"
wire_api = "responses"
```

Run `codex exec "Reply only OK"`. See the [official Codex reference](https://developers.openai.com/codex/config-reference).

![Codex CLI terminal showing the DaiGua Responses provider](asset:verified-clients/codex.png "Codex CLI 0.179.0 in the local test environment")

### Claude Code

Follow the [Claude Code gateway configuration](/docs/sdk-anthropic). Verify Messages first, then send a short prompt in the client.

### OpenCode

Follow the [official provider guide](https://opencode.ai/docs/providers/) and check your version. Create or merge `opencode.json` in your project. Set `DAIGUA_API_KEY`, replace the model ID, then run `opencode` and pick the configured DaiGua model.


```json
{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "daigua": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "DaiGua",
      "options": {
        "baseURL": "https://api.daigua.icu/v1",
        "apiKey": "{env:DAIGUA_API_KEY}"
      },
      "models": { "REPLACE_WITH_MODEL_ID": { "name": "DaiGua model" } }
    }
  }
}
```

![OpenCode lists a model and receives a reply from local DaiGua](asset:verified-clients/opencode.png "OpenCode 1.19.6 in the local test environment")

### OpenClaw and Hermes Agent

- **OpenClaw**. Add a custom provider under `models.providers`. Set `baseUrl`, `apiKey`, and `api: "openai-completions"`, then register the exact model ID in the provider's `models`. Select the model and run `openclaw models status --probe --probe-provider daigua` to verify provider access before sending a message. See [OpenClaw model providers](https://docs.openclaw.ai/concepts/model-providers).
![OpenClaw probes the custom provider and reports ok](asset:verified-clients/openclaw.png "OpenClaw 2026.12.17 in the local test environment")

- **Hermes Agent**. Run `hermes model` and open the custom provider flow. Enter the Base URL, key, and model ID. Choose OpenAI-compatible Chat mode and test in the client. See the [official provider guide](https://hermesagent.com/docs/zh-Hans/integrations/providers).

![Hermes Agent terminal showing the custom provider and model](asset:verified-clients/hermes.png "Hermes Agent v1.0.8 source in the local test environment")

### WorkBuddy and ZCode

- **WorkBuddy**. Add a custom model under **Settings → Models → Custom**. Enter the API address, key, and model ID. Use the Base URL when the client appends the OpenAI path, or follow the installed version's custom protocol prompt for a full endpoint. See [WorkBuddy's official screenshots](https://www.workbuddy.cn/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Model#自定义模型).
- **ZCode**. In the model selector, open **Add provider → Create custom provider**. Enter the name, base URL, API format, key, and model ID. Save and select the model. See [ZCode's official screenshots](https://zcode.z.ai/cn/docs/configuration#custom-provider).

## 3. Send a test and verify it

Start with “Reply only OK” in a new conversation. Check [Usage](/usage) for the time and model. If it fails, check the key, the protocol and final request path, and whether the model is listed for that key. For support, share the full client version, redacted path and error, and `X-Request-ID`.

<!-- reference -->
## Configuration checks

Set environment variables in the terminal where you start the client. `env_key` contains the variable name. Keep the key in the variable value. Test plain text first. Refer to the official configuration for your installed version before enabling tools.
