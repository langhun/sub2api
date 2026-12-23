<!-- beginner -->
## Send a Responses request in Python

Have Python installed, create an [API key](/docs/api-keys), and check that an [available model ID](/docs/models) supports Responses. The example works in Windows, macOS, or Linux. Your Python command may be `py` or `python3`.

1. Run `python -m pip install openai`.
2. Save the example as `test_daigua.py` and replace `REPLACE_WITH_MODEL_ID`.
3. Run `python test_daigua.py` from the same folder and paste your DaiGua key at the hidden prompt.


```python
from getpass import getpass
from openai import OpenAI

client = OpenAI(
    api_key=getpass("DaiGua API key: "),
    base_url="https://api.daigua.icu/v1",
)
response = client.responses.create(
    model="REPLACE_WITH_MODEL_ID",
    input="Reply only OK",
)
print(response.output_text)
```

The terminal should print assistant text. For a Chat-only client, see [Chat Completions](/docs/chat-completions). For Codex, use the [coding client guide](/docs/grok-cli).

## If it fails

For 401, verify that you entered the DaiGua key. For 404, verify that `base_url` ends in a single `/v1` and that the request goes to `/v1/responses`. For model and parameter errors, use the [minimal request checklist](/docs/troubleshooting).

<!-- reference -->
## Node.js SDK

Run `npm install openai` in your project. Set the `DAIGUA_API_KEY` environment variable, save this as `test-daigua.mjs`, replace the model ID, and run `node test-daigua.mjs`.


```javascript
import OpenAI from 'openai'

const client = new OpenAI({
  apiKey: process.env.DAIGUA_API_KEY,
  baseURL: 'https://api.daigua.icu/v1',
})
const response = await client.responses.create({
  model: 'REPLACE_WITH_MODEL_ID',
  input: 'Reply only OK',
})
console.log(response.output_text)
```

Responses uses `input`. Chat uses `messages`. Choose a protocol supported by both the client and group.
