# Task 3 report: account Extra CAS seam

## Outcome

- Replaced the account billing-settings repository probe-specific arguments with a generic `map[string]any` of explicit Extra updates.
- Renamed the locked-row helper and made it read the current `extra` JSON object under the existing account row lock. Core persistence retains locking, identity comparison, and persistence responsibilities; application-owned managed Extra policy is delegated through the account configuration extension.
- Kept rate-multiplier conflict protection and transactional scheduler-outbox behavior.
- Moved due-probe candidate selection out of repository-specific SQL. A generic ID-cursor-paged Extra-field query now provides candidates; the Overlay adapter handles due filtering and ordering.
- Preserved Grok and OpenCode lifecycle test coverage in dedicated service test files and moved probe configuration coverage to Overlay tests.

## Verification

- `go test ./internal/repository` — passed.
- `go test ./internal/custom/modules/upstream-billing-probe` — passed.
- Focused service tests for account configuration/sort extensions, Grok/OpenCode lifecycle, and atomic rate-intent routing — passed.
- `go test ./internal/service` — failed after 169.6 seconds. The output was too large to identify the failing test names in the captured terminal result; rerun with filtered or JSON output before treating the package as verified.
- `git diff --check` — passed.

The first test-link attempt failed because the C: drive had about 146 MB free. Setting `GOTMPDIR=E:\CodexGoTmp_task3` allowed focused and repository package tests to build and run.

## Follow-up

- Identify the failing test(s) from the full service test run; do not assume it is related to this change.
- Run tagged integration tests when a suitable database is available.
- Review/record any remaining non-critical Overlay/core boundary debt for Task 5.
