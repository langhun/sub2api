# Registration Risk Review Redesign

## Goal

Replace the per-account registration-risk queue with a grouped review workspace. Related accounts should appear together, evidence should explain the underlying observations and their limits, and an administrator should be able to act on one account or a deliberately selected group without opening a separate search flow.

This is an admin review and control surface. It must not silently change risk scoring, automatic registration decisions, Cloudflare/CAPTCHA behavior, login access, rewards, or check-in policy.

## Principles

- Association is not identity. Shared network, user-agent, check-in timing, or device traits must never be labeled as proof that accounts belong to one person.
- Evidence and inference are visibly separate. Each item states what the system observed, its time window and scope, and what it cannot establish.
- Complete-data grouping precedes pagination. The UI must not derive groups from the currently loaded account page.
- Group membership is for review convenience, not an authorization boundary. Every action identifies its exact target accounts and is audited per account.
- No bulk action runs by default. The operator explicitly selects members and confirms the action and reason.
- Existing account-level APIs and authorization remain compatible until the grouped API and its consumers are verified.
- Only masked or hashed summaries may be returned. No raw IP, complete device identifier, UA string, or fingerprint hash is exposed.

## Review Model

The backend will build an undirected graph from supported account-to-account evidence over the existing bounded review windows. Connected components become review groups. Accounts with no edges remain singleton observations.

Each group has:

- A deterministic, opaque group identifier that does not reveal source telemetry.
- Its member accounts, each appearing once in the response.
- The evidence edges that connect members, deduplicated by member pair and evidence type.
- Group summary counts, strongest observed evidence category, latest evidence time, and the number of members needing review or currently restricted.

Evidence categories are descriptive rather than claims of guilt:

- `exact`: exact repeated registration fingerprint hash. This is a strong technical association, not proof of a natural person's identity or abuse.
- `corroborated`: multiple independent signals, such as repeated network/client clustering plus repeated check-in correlation.
- `association`: network/UA cluster, recurring shared check-in IP/UA cohort, or other single shared trait.
- `temporal`: time proximity without a shared stable identifier.

The group strength is the strongest evidence category present, while every edge retains its own category and explanation. A shared check-in cohort remains group-level evidence unless the backend can establish a valid pairwise relation under the existing rule. Existing sampling limits and audit-row time-proximity limitations must be disclosed.

## API

Add a grouped list endpoint under the custom registration-risk admin route, with group-level pagination and filters. The response includes `groups`, `has_more`, and a snapshot timestamp. Each group includes members and evidence edges. Pagination must not split a group.

The endpoint should reuse current risk-profile, fingerprint, cluster, and successful-check-in evidence sources. Query work must be bounded and indexed where necessary. Do not build an unbounded all-pairs join. If a cohort exceeds the existing safe member bound, return a truncated/partial indicator and counts; do not imply the displayed list is complete.

Add an explicit bulk-action endpoint that accepts:

- Group ID and the exact selected user IDs.
- One or more supported actions: lock registration-risk policy, manually block check-in, or both.
- A required human reason and an idempotency/request identifier.

The server resolves the current group membership, verifies every selected account is still a member, enforces existing admin authorization and event-only confirmation requirements, then applies the requested per-account operations transactionally per member. The response reports success/failure separately for every user. A failed member must not hide other outcomes. Every completed or failed attempt is written to the existing risk audit stream with group ID, exact target user ID, action, reason, and result. Do not add irreversible account disabling or automatic group locking.

Existing single-account lock, unlock, manual check-in block/unblock, and manual search APIs remain supported. Single-account actions stay available from each member row.

## UI

Replace the account-flat queue with a group-first review workspace:

- A compact summary strip for loaded review groups, exact-fingerprint groups, groups with repeated check-in correlation, and singleton observations. Counts must state whether they cover the loaded page or the full result set.
- Search and filters for action, evidence category, check-in correlation, member count, and active restriction.
- Group rows with one summary per component, not one row per account.
- Expandable group content or a detail drawer showing member accounts exactly once, each account's current action, score where applicable, restrictions, and recent event time.
- An evidence panel listing each edge with plain-language observation, time/window, affected members/count, strength category, and an explicit caveat.
- In-place controls on every member for lock/allow and check-in block/unblock. These remain account-scoped.
- An optional group action panel with explicit member checkboxes, a selected-member count, supported action checkboxes, reason, and a second confirmation naming the exact number of accounts and actions. Event-only members are unselected by default and require deliberate selection.
- A separate account lookup remains available for exceptional cases, but routine review and control do not require it.

Use Chinese and English locale keys for all new UI text. Keep the layout responsive, dense, and scannable; no marketing-style hero, nested cards, or raw technical dumps.

## Data Safety and Compatibility

- Do not change risk scoring thresholds or automatic enforcement.
- Preserve existing single-user controls and audit semantics.
- Do not claim group membership means a single operator/person.
- Preserve pagination consistency using an opaque snapshot cursor or equivalent stable strategy if concurrent updates can otherwise move groups between pages.
- Treat missing evidence as unknown, not as proof that an account is unrelated.
- Apply additive custom migration only if audit storage must be extended; do not alter upstream tables.
- Ensure the group ID is stable within a snapshot and cannot be used to submit unrelated user IDs.

## Failure Handling

- Group query errors return a clear retryable API error and never appear as an empty queue.
- Bulk validation failure rejects the request before any action is applied.
- Per-member action failures are returned individually and auditable; successful members are not rolled back merely because another member failed.
- Repeated request IDs do not duplicate successful actions or audit entries.
- Stale group membership requires refresh/review; the server must not silently broaden the selected target set.

## Testing

Backend:

- Group components combine exact fingerprint, cluster, and check-in edges without duplicate members.
- Singletons remain visible; a user connected through multiple evidence types appears once with deduplicated edges.
- Group pagination never splits components and stable cursors behave correctly when data changes.
- Large cohorts are bounded and explicitly marked partial.
- Evidence categories and caveats match the underlying edge data.
- Bulk actions accept only selected current group members, require a reason, enforce existing event-only constraints, are idempotent, and audit per member.
- A failed member does not suppress other member outcomes.
- Raw IP, UA, and fingerprint values are absent from responses and audit summaries.

Frontend:

- Repeatedly associated users render once under one group.
- Singleton groups, partial/truncated groups, and empty/error/loading states are clear.
- Evidence facts, strength, time window, and association caveats are understandable in Chinese and English.
- Account-level actions call existing single-account endpoints and refresh the affected group.
- Group actions require explicit member selection, reason, and a confirmation that names the exact scope.
- Partial bulk success is rendered per account without implying full success.
- Desktop and mobile layouts preserve readable account identity, evidence, and actions without overflow.

## Rollout

1. Implement and test the grouped read API and bulk-action API while preserving existing endpoints.
2. Rebuild the admin page against the grouped API and add frontend/backend regression tests.
3. Run focused tests, full relevant backend tests, frontend typecheck/lint/test/build, and review the diff for privacy, authorization, transaction, and pagination issues.
4. Use an independent local port for desktop/mobile browser acceptance. Do not deploy production as part of this implementation unless separately requested.
