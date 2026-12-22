<!-- beginner -->
## Note the HTTP status and message

For “401 invalid key,” start with the 401 row and check the exact message. A sign-in page or HTML proxy error requires a different check than an API JSON error. Save `X-Request-ID` from the response if available.

| Status | First check |
| --- | --- |
| 400 invalid request | Check JSON, model ID, and required fields against the minimal example. |
| 401 authentication failed | Check that the full key is enabled and that the auth header matches the [protocol](/docs/authentication). |
| 402/403 balance or access | Read the message and check balance, subscription, group, and IP restrictions. |
| 404/405 path or method | Check the full path and HTTP method. If the message identifies a missing model, [list models](/docs/models) again. |
| 413 request too large | Shorten the prompt, reduce attachments, or split the request. |
| 429 limit reached | Distinguish a frequency or concurrency limit from a key quota. Follow `Retry-After` when offered for rate limits and resolve quota errors first. |
| 5xx service or upstream error | Save the request ID and try a minimal request after a pause. Check the original task's status before retrying a potentially billable action. |

## If the error persists

Follow [Troubleshooting](/docs/troubleshooting) and gather the client, version, time, model, group, final path, and redacted response. Remove keys and private inputs from anything you share.

<!-- reference -->
## Parse the error for your protocol

OpenAI-compatible and Anthropic errors usually contain `error`. Gemini-style errors may also provide a named status. Fields vary by endpoint. Record the HTTP status, response headers, and redacted body, and handle error events within streams separately.
