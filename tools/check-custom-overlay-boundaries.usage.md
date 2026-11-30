# Overlay boundary gate

`check-custom-overlay-boundaries.ps1` has three explicit audit modes. No mode
accepts a floating `origin/main` reference: upstream synchronization can
legitimately change shared files, so every review records an immutable SHA.

`IncrementalOverlay` is the default. It compares the target to the reviewed
post-sync product checkpoint `54dcc7eacebe5075077ce6ab5bfed18321e05c67`.
Use it for the current migration: identity, admin, and other shared-path debt
that existed before this checkpoint is inventory, not a new regression.

`HistoricalAudit` uses the named product freeze
`baseline/v0.1.164-before-overlay` to produce that full inventory. It is not an
acceptance gate for one incremental module move. `OverlayBoundary` compares a
product target with a reviewed upstream SHA which must be its ancestor. Use it
only for an actual upstream merge and pair it with `check-upstream-sync.ps1`.

```powershell
# Audit the current incremental migration from c27d12376 and include worktree
# changes. This is the normal pre-commit command.
powershell -NoProfile -ExecutionPolicy Bypass -File tools/check-custom-overlay-boundaries.ps1 `
  -IncludeWorktree

# Audit the historical downstream inventory without changing the incremental
# acceptance baseline.
powershell -NoProfile -ExecutionPolicy Bypass -File tools/check-custom-overlay-boundaries.ps1 `
  -Mode HistoricalAudit `
  -IncludeWorktree
```

For an upstream merge, use the sync gate's `-GenerateReports` mode. It creates
both immutable pre/post reports internally, suppresses the expected historical
shared-path inventory, and rejects only paths newly introduced by this sync.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tools/check-upstream-sync.ps1 `
  -ProductBefore <pre-sync-product-sha> `
  -ProductAfter HEAD `
  -OldUpstream <old-upstream-sha> `
  -NewUpstream 43d4bae24 `
  -GenerateReports `
  -PreReport artifacts/overlay-pre.json `
  -PostReport artifacts/overlay-post.json
```

Do not run raw `OverlayBoundary` commands as standalone acceptance checks.
They intentionally return exit code 1 when historical shared paths exist;
`check-upstream-sync.ps1 -GenerateReports` is the only acceptance entry point
for an upstream merge.

The gate reports the following ownership categories separately:

| Category | Allowed content |
| --- | --- |
| `custom-backend` / `custom-frontend` | Downstream business modules and their private implementation. |
| `fixed-mount` | One registration, aggregation, route, settings, navigation, or locale mount at an approved host seam. |
| `composition-root` | Application construction only: Wire invokes `custom` providers but owns no module rules. |
| `restricted-platform-port` | A named, generic host interface used by an Overlay, with no import of a custom business module. |
| `verification-test` | Tests only; production behavior is still checked by the other categories. |
| `published-immutable-migration` | A known migration that predates the chosen baseline. |
| `historical-upstream-revert` | A shared path whose final content exactly matches the immutable upstream SHA for the current incremental baseline. |
| `reviewed-upstream-hotfix` | A reviewed shared fix pinned to an immutable base commit and an exact final Git blob, or to exact upstream and final blobs. Changing a pinned value sends the path back to shared review. |

The channel-monitor V2 Overlay uses three restricted backend ports for
scheduling, result observation, and query-result extension, plus four fixed
frontend mounts for generic extension payloads and registered components.
Provider-specific switches, persistence, source labels, and merge rules must
remain under `backend/internal/custom/modules/channel-monitor-v2-active-probes/`
and `frontend/src/custom/modules/channel-monitor-v2-active-probes/`.

The smart-routing Overlay has four exact-hash request lifecycle adapters: the
forward wrapper enforces a mounted request budget, API-key middleware emits one
terminal callback, and the two service files carry generic request state and
observer contracts. Provider error interpretation, retry policy, telemetry
queues/SQL/retention, strategy presets, and UI normalization remain under the
custom smart-routing modules. These are reviewed blobs, not reusable path
allowlists; any later edit is reported as `shared` again.

Known migrations `173` through `181`, `185`, and `187` are immutable. Adding
them from an older baseline is reported as historical data; modifying, deleting,
or renaming one is an `immutable-migration-change` violation. A shared path is
only cleanup when its diff has zero added lines. There is no path-based cleanup
allowlist, so a future addition cannot be hidden behind a historical deletion.
The sole mechanical exception is the reviewed removal of the unused
`RegisterCommonRoutes` handler argument: the gate accepts only its one exact
replacement signature and rejects every other added line in that path.
For the current incremental baseline only, a shared path may also be classified
as `historical-upstream-revert` when it matches upstream commit `43d4bae24`
byte-for-byte. This proves that the migration returned the file to upstream;
it is not a path allowlist and does not apply to actual upstream sync audits.

Any new production business path outside these categories fails the gate. A
new mount, composition root, or platform port needs a separate reviewed
allowlist change that documents why the generic host seam is necessary.

When no commits exist after the selected baseline, the script prints that the
committed audit is not applicable rather than claiming a full pass. The
worktree is excluded unless `-IncludeWorktree` is supplied.

The upstream-finance adapter has one exact import exception in
`frontend/src/views/admin/AccountsView.vue`: `UpstreamBillingRateCell` may be
imported from the custom wrapper instead of the upstream account component.
The wrapper delegates Sub2API behavior unchanged and adds NewAPI observations.
Only that single added line and single removed line qualify as `fixed-mount`;
any other page change remains a shared violation. Run
`tools/check-custom-overlay-boundaries.import-test.ps1` for acceptance and
rejection cases. This is not a whole-page allowlist.
