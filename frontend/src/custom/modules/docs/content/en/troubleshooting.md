<!-- beginner -->
## Narrow down the problem

1. In [API Keys](/keys), verify the key row, status, and group. Compare the client's settings with **Use API Key**.
2. [List models](/docs/models) using the same key. Check that the client uses the exact ID, including capitalization.
3. Turn off streaming, tools, web search, and attachments. Send “Reply only OK.” If the client fails, try a [minimal request](/docs/quick-start). If that works, compare the protocol, final path, and model in both requests.
4. Read [Error codes](/docs/errors). Check balance, subscription, key quota, rate limits, and IP rules. Check [Orders](/orders) for payments and [Usage](/usage) for API calls.
5. If the minimal request fails, contact site support with the information below.

## What to share

Include the client and exact version, operating system, time and time zone, final path with credentials and private parameters removed, HTTP status, `X-Request-ID` if available, model ID, group, whether streaming was on, and the redacted error. Use a short, non-sensitive request to reproduce the problem.

<!-- reference -->
## Common symptoms

| Symptom | What to check |
| --- | --- |
| Browser sign-in works, but the client returns 401 | Check the client's API key. It is separate from the browser session. |
| The client gets HTML | Check the [base URL](/docs/authentication) for a webpage or a proxy error page. |
| Short requests work but another request fails | Reintroduce streaming, attachments, tools, and context one at a time. |
| A feature or button is missing | Check account access, group access, and whether the feature is enabled on the site. |
