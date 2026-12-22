<!-- beginner -->
## Verify Messages with the SDK

Create an [API key](/docs/api-keys) in a Messages-compatible group, find an [available model ID](/docs/models), and install Python. Run `python -m pip install anthropic`. Save the code as `test_messages.py`, update the model, and run `python test_messages.py`. Paste the DaiGua key at the hidden prompt.


```python
from getpass import getpass
from anthropic import Anthropic

client = Anthropic(
    api_key=getpass("DaiGua API key: "),
    base_url="https://api.daigua.icu",
)
response = client.messages.create(
    model="REPLACE_WITH_MODEL_ID",
    max_tokens=64,
    messages=[{"role": "user", "content": "Reply only OK"}],
)
for block in response.content:
    if block.type == "text":
        print(block.text)
```

Check for assistant text. If it fails, use the [raw Messages example](/docs/messages) to verify the address, key, and model.

## Configure Claude Code

1. Follow the [official installation instructions](https://code.claude.com/docs/en/setup), then run `claude --version`.
2. In [API Keys](/keys), open **Use API Key** and choose Claude Code and your operating system. Use the shown `ANTHROPIC_BASE_URL`, `ANTHROPIC_AUTH_TOKEN`, and model. The usual site root is `https://api.daigua.icu`.
3. In the same terminal test with `claude --model REPLACE_WITH_MODEL_ID -p "Reply only OK"`. Replace the model ID and check for authentication conflicts reported by the client.

![Claude Code receives a reply through the local DaiGua Messages endpoint](asset:verified-clients/claude-code.png "Claude Code 2.1.354 in the local test environment")

<!-- reference -->
## Two authentication methods

The Python example sends `x-api-key`. Claude Code uses a Bearer token for the gateway configuration. If a different provider's `ANTHROPIC_API_KEY` or `ANTHROPIC_AUTH_TOKEN` is already set, keep only the credential needed for this session. See the [official gateway guide](https://code.claude.com/docs/en/llm-gateway).
