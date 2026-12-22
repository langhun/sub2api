<!-- beginner -->
## Store API keys securely

An API key can make requests and consume quota on your behalf. Create a dedicated [API key](/docs/api-keys) per device or client. Store it only in a trusted client or server secret store. For code, use an environment variable or secrets manager and keep the value outside the project and Git.

## If a key might have leaked

1. Open [API Keys](/keys) and immediately disable the affected key. Confirm its row shows it is disabled.
2. Create a replacement, update the clients or services using it, and send a [test request](/docs/quick-start).
3. Check [Usage](/usage) for unusual activity. Give support timestamps and request IDs if you need help.

For scheduled rotation, test the replacement before disabling the old key to avoid interruptions.

<!-- reference -->
## Before sharing a screenshot

Cover the full API key, account and email details, cookies, authorization headers, private prompts, and credentials in URLs. A support screenshot usually needs only the client version, field labels, redacted URL, model ID, and error. Public pages and downloadable frontend code expose embedded keys to visitors. Make API calls from a backend you control.
