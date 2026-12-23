<!-- beginner -->
## Add balance and find an order

Sign in and open [Recharge](/purchase) in the sidebar. Sites that offer both purchase types may show **Recharge/Subscribe**. Confirm the amount and payment method before completing checkout. For a payment in progress or already made, find that order in [Orders](/orders). Check your account balance on the [Dashboard](/dashboard).

## Understand what gets charged

| Item | How it works |
| --- | --- |
| Balance | A balance group charges for usage. |
| Subscription | A plan provides quota for selected groups and time windows. A recharge-only site offers balance recharge on the purchase page. |
| API key quota | This is a limit set on one key. It can be reached while the account still has a balance. |

The group selected in [API Keys](/keys) determines which billing rules apply. If a subscription expires or runs out, read the error and check group access before renewing or switching to an available balance group.

## Verify one charge

Run a small request and open [Usage](/usage). Filter by time and key, then check the model, usage type, and **actual cost**. Group, user, time-based, or media rates may apply. For a disputed charge, provide the usage timestamp, request ID, and redacted record.

![API key, model, group, and billing filters on Usage](asset:site/usage-filters.png "Actual Usage filters in a local DaiGua test instance (Chinese UI)")

## Order questions

- **I paid and the balance has not updated.** Check payment status and confirm the order number and amount before contacting support.
- **Why is there no refund button?** The available action depends on order state, payment provider, and site configuration. Contact site support with the order number if the button is unavailable.
- **When does a refund arrive?** Check its state in the order. The final amount and timing depend on the outcome and payment provider confirmation.
- **I need business billing or custom quota.** Use the help center contact option and include estimated monthly usage, concurrency, models, and billing requirements.

<!-- reference -->
## Original cost and actual cost

Original cost shows the amount before applicable multipliers. Actual cost is the value used for user billing. Balance, subscriptions, and per-key usage limits track actual cost. See [Error codes](/docs/errors) for quota errors.
