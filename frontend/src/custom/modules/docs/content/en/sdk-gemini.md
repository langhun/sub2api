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

Start by running the SDK test. Then check [Gemini CLI's official configuration](https://github.com/google-gemini/gemini-cli) and your `gemini --version`. Confirm your version supports Gemini API key authentication and a custom Gemini API address. If the installed version offers only official sign-in, use the verified SDK configuration above.

<!-- reference -->
## REST equivalent

Native text uses `POST /v1beta/models/{model}:generateContent` and `x-goog-api-key`. A minimal body is `{"contents":[{"role":"user","parts":[{"text":"Reply only OK"}]}]}`. Read output in `candidates[].content.parts[]`. For the streaming path, see [Streaming responses](/docs/streaming).
