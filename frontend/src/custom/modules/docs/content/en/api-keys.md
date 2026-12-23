<!-- beginner -->
## Create an API key

1. Sign in, open [API Keys](/keys), and click **Create API Key**.
2. Enter a **Name**, such as “Desktop chat.” Pick a **Provider** and an available **Group**. The group determines which services the key can use and how requests are billed.
3. Create a dedicated test key. To control its use, expand **Advanced options** and configure a quota, rate limit, expiration, or IP restriction as needed.
4. Save and check that the key is listed as enabled. Copy and store it securely, then click **Use API Key** to find the client configuration.

![Name, provider, and group fields in the key creation dialog](asset:site/create-key.png "Actual Create API Key dialog in a local DaiGua test instance (Chinese UI)")

## Change the group or disable a key

Open the edit action on the key row. After changing groups, [list models](/docs/models) again with that key and check the model in your client. If you think a key leaked, disable it immediately and follow [Key security](/docs/security).

## If a group is missing

Check the provider filter first. Some groups require an active subscription or administrator access. If the key has an IP allowlist, check the public IP of the device or server making the request.

<!-- reference -->
## Advanced options

| Option | Meaning |
| --- | --- |
| Quota | Caps cumulative spending by this key, independently of balance and subscription. |
| Rate limits | Cap the key's use over the applicable time windows. |
| Expiration | Requests are rejected after the key expires. Update the expiration if the key still needs to be used. |
| IP allowlist and blocklist | Restrict which public addresses or CIDR ranges may make requests. For hosted clients, use the host's outbound IP. |

Use a dedicated key per client. For denied requests, see [Error codes](/docs/errors).
