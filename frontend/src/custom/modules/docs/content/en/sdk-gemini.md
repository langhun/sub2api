<!-- beginner -->
## Verify the native Gemini API

Create an [API key](/docs/api-keys) in a group that supports the native Gemini protocol and check the model returned by [the API model list](/docs/models) at `/v1beta/models`. If the name is `models/your-id`, use `your-id` in the example.

Install Python and run `python -m pip install google-genai`. Save the code as `test_gemini.py`, update the model, run `python test_gemini.py`, and enter the DaiGua key at the prompt.


```python
from getpass import getpass
from google import genai
from google.genai import types

client = genai.Client(
    api_key=getpass("DaiGua API key: "),
    http_options=types.HttpOptions(
        base_url="https://api.daigua.icu",
        api_version="v1beta",
    ),
)
response = client.models.generate_content(
    model="REPLACE_WITH_MODEL_ID",
    contents="Reply only OK",
)
print(response.text)
```

The terminal should print a reply. For 404, confirm the site root in `base_url` and `v1beta` in `api_version`. For 401, check the key. For a model error, list models using the native API again.

## If you want to use Gemini CLI

Gemini CLI 0.74.1 was verified against a local DaiGua instance. Run `gemini --version` and select **Gemini API Key** authentication. In the terminal that launches Gemini CLI, set `GEMINI_API_KEY` to your DaiGua key and `GOOGLE_GEMINI_BASE_URL` to `https://api.daigua.icu`. The client appends `/v1beta` to the site root.

From a test folder you created, run `gemini -m REPLACE_WITH_MODEL_ID -p "Reply only OK"`. If prompted for workspace trust, confirm only a directory you created and whose contents you know. Use a model ID from your key’s native model list. [Official Gemini CLI configuration](https://geminicli.com/docs/reference/configuration/)

![Gemini CLI uses a custom base URL and receives a reply](asset:verified-clients/gemini-cli.png "Gemini CLI 0.74.1 in the local test environment")

<!-- reference -->
## REST equivalent

Native text uses `POST /v1beta/models/{model}:generateContent` and `x-goog-api-key`. A minimal body is `{"contents":[{"role":"user","parts":[{"text":"Reply only OK"}]}]}`. Read output in `candidates[].content.parts[]`. For the streaming path, see [Streaming responses](/docs/streaming).
