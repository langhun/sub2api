# Adaptive Upstream Recovery Implementation Plan

1. Add deterministic recovery tests in `account-ranking`: a cooled account gets a scheduled opportunity even if it would lose ordinary priority; successful probes reopen gradually, failures back off, and old sessions retain affinity.
2. Add a recovery pass to the existing gateway and OpenAI selectors. Run it only for new sessions and only when an eligible recovery candidate is due. Preserve the original platform, model, billing, runtime, and concurrency checks. If the candidate is busy or ineligible, use the ordinary selection path. Keep the normal load comparison among healthy candidates.
3. Add request-local first-output deadlines to adapters with safe before-output replay. Use the configured normal or high-effort budget, reserve time for a backup, and keep the budget out of the streaming context after output.
4. Verify the recovery store, provider selection and failover, unchanged sticky and stateful requests, and configuration. Update the routing guide with defaults, deployment boundaries, and verification.
