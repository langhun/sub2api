[CmdletBinding()]
param(
    # IncrementalOverlay audits the reviewed product checkpoint. HistoricalAudit
    # keeps the original product-freeze inventory. OverlayBoundary compares a
    # product commit to one reviewed, immutable upstream commit.
    [ValidateSet('IncrementalOverlay', 'HistoricalAudit', 'OverlayBoundary')]
    [string]$Mode = 'IncrementalOverlay',
    # Optional for non-upstream modes. When omitted, the mode-specific immutable
    # baseline is selected below; do not pass a floating origin/main ref here.
    [string]$BaselineRef,
    # Required by OverlayBoundary. Pass a resolved commit SHA, never a floating
    # remote-tracking branch such as origin/main.
    [string]$UpstreamRef,
    [string]$TargetRef = 'HEAD',
    # Include staged, unstaged, and untracked files relative to TargetRef.
    # This is required before accepting an in-progress migration.
    [switch]$IncludeWorktree,
    # Optional machine-readable result for a sync workflow or CI comparison.
    [string]$ReportPath,
    [string]$GitPath
)

$ErrorActionPreference = 'Stop'

# These are review checkpoints, not moving branch names. Keep the historical
# inventory separate from the current migration gate so identity/admin debt
# inherited before the latest reviewed production checkpoint is not reported as
# a new Overlay regression.
$script:HistoricalBaselineRef = 'baseline/v0.1.164-before-overlay'
$script:IncrementalBaselineRef = '54dcc7eacebe5075077ce6ab5bfed18321e05c67'

function Resolve-GitPath {
    param([string]$RequestedPath)

    if ($RequestedPath) {
        if (-not (Test-Path -LiteralPath $RequestedPath -PathType Leaf)) {
            throw "Git executable does not exist: $RequestedPath"
        }
        return (Resolve-Path -LiteralPath $RequestedPath).Path
    }

    $command = Get-Command git -ErrorAction SilentlyContinue
    if ($command) {
        return $command.Source
    }

    $bundledGit = 'C:\Users\L\.cache\codex-runtimes\codex-primary-runtime\dependencies\native\git\cmd\git.exe'
    if (Test-Path -LiteralPath $bundledGit -PathType Leaf) {
        return $bundledGit
    }

    throw 'Git executable was not found. Pass -GitPath with an absolute git.exe path.'
}

function Invoke-Git {
    param([string[]]$Arguments)

    $output = & $script:GitExecutable @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "git $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
    return @($output)
}

function Test-GitAncestor {
    param(
        [string]$Ancestor,
        [string]$Descendant
    )

    & $script:GitExecutable merge-base --is-ancestor $Ancestor $Descendant
    if ($LASTEXITCODE -eq 0) {
        return $true
    }
    if ($LASTEXITCODE -eq 1) {
        return $false
    }
    throw "git merge-base --is-ancestor failed with exit code $LASTEXITCODE"
}

function Test-VerificationPath {
    param([string]$Path)

    return $Path -match '(_test\.go$|\.(spec|test)\.[cm]?[jt]sx?$)'
}

function Get-OverlayBucket {
    param(
        [string]$Path,
        [string]$ChangeKind
    )

    if ($script:PublishedImmutableMigrationPaths.Contains($Path)) {
        if ($ChangeKind -eq 'A') { return 'published-immutable-migration' }
        return 'immutable-migration-change'
    }
    if (Test-VerificationPath -Path $Path) { return 'verification-test' }
    if ($Path -like 'backend/internal/custom/*') { return 'custom-backend' }
    if ($Path -like 'frontend/src/custom/*' -or $Path -like 'frontend/public/custom/*') { return 'custom-frontend' }
    # go.sum is a Go toolchain lock file. It may change when Ent/Wire generation
    # resolves its own command dependencies, without adding product behavior.
    if ($Path -in @('backend/go.sum', 'frontend/package.json', 'frontend/vite.config.ts')) { return 'build-metadata' }
    if ($Path -like 'backend/ent/*') { return 'ent-generated-or-schema' }
    if ($Path -like 'backend/migrations/*_custom_*.sql' -or $Path -like 'backend/migrations/*_custom_*_test.go') { return 'custom-migration' }
    if ($Path -like 'docs/*') { return 'documentation' }
    if ($script:FixedMountAllowlist.Contains($Path)) { return 'fixed-mount' }
    if ($script:CompositionRootAllowlist.Contains($Path)) { return 'composition-root' }
    if ($script:RestrictedPlatformPortAllowlist.Contains($Path)) { return 'restricted-platform-port' }
    if ($Path -like 'tools/check-custom-overlay-boundaries.*') { return 'boundary-gate' }
    if ($Path -eq 'tools/check-upstream-sync.ps1') { return 'boundary-gate' }
    return 'shared'
}

function Get-AddedLineCount {
    param(
        [string[]]$Arguments,
        [string]$Path
    )

    $numstat = Invoke-Git ($Arguments + @('--', $Path))
    $added = 0
    foreach ($line in $numstat) {
        if ($line -match '^(?<added>\d+)\t') {
            $added += [int]$Matches.added
            continue
        }

        # Binary changes or an unexpected numstat format must be reviewed, not grandfathered.
        return $null
    }
    return $added
}

function Test-ApprovedCleanupTransformation {
    param(
        [string[]]$Arguments,
        [string]$Path
    )

    # c27 removes the no-longer-used handler argument from the common route
    # registrar. Git necessarily represents the shortened declaration as one
    # added line. This is an exact cleanup proof, not a path allowlist: any
    # second added line or a different signature remains a shared violation.
    $patch = Invoke-Git ($Arguments + @('--no-color', '--unified=0', '--', $Path))
    $addedLines = @($patch | Where-Object { $_.StartsWith('+') -and -not $_.StartsWith('+++') })
    if ($Path -eq 'backend/internal/server/routes/common.go') {
        return $addedLines.Count -eq 1 -and $addedLines[0] -eq '+func RegisterCommonRoutes(r *gin.Engine) {'
    }

    # Removing activity-only redeem metadata leaves one syntactic replacement
    # at the end of the fluent update chain. The exact patch shape prevents a
    # broad repository allowlist from masking later feature additions.
    if ($Path -eq 'backend/internal/repository/redeem_code_repo.go') {
        return $addedLines.Count -eq 1 -and $addedLines[0] -eq '+		SetValidityDays(code.ValidityDays)'
    }

    if ($Path -eq 'backend/internal/service/redeem_code.go') {
        return $addedLines.Count -eq 1 -and $addedLines[0] -eq '+import "time"'
    }

    return $false
}

function Test-ApprovedOverlayImport {
    param([string[]]$Arguments, [string]$Path)

    if ($Path -eq 'backend/internal/web/embed_on.go') {
        $patch = Invoke-Git ($Arguments + @('--no-color', '--unified=0', '--', $Path))
        $added = @($patch | Where-Object { $_.StartsWith('+') -and -not $_.StartsWith('+++') })
        $removed = @($patch | Where-Object { $_.StartsWith('-') -and -not $_.StartsWith('---') })
        $oldSettingsLine = '-' + [char]9 + 'script := []byte(`<script nonce="` + NonceHTMLPlaceholder + `">window.__APP_CONFIG__=` + string(settingsJSON) + `;</script>`)'
        $newSettingsLine = '+' + [char]9 + 'script := []byte(`<script nonce="` + NonceHTMLPlaceholder + `" data-cfasync="false">window.__APP_CONFIG__=` + string(settingsJSON) + `;</script>`)'
        return $added.Count -eq 1 -and $removed.Count -eq 1 -and
            $removed[0] -ceq $oldSettingsLine -and $added[0] -ceq $newSettingsLine
    }

    if ($Path -eq 'frontend/src/App.vue') {
        $patch = Invoke-Git ($Arguments + @('--no-color', '--unified=0', '--', $Path))
        $added = @($patch | Where-Object { $_.StartsWith('+') -and -not $_.StartsWith('+++') })
        $removed = @($patch | Where-Object { $_.StartsWith('-') -and -not $_.StartsWith('---') })
        return $added.Count -eq 1 -and $removed.Count -eq 1 -and
            $removed[0] -ceq "-import { updateFavicon } from '@/utils/branding'" -and
            $added[0] -ceq "+import { updateFavicon } from '@/custom/branding'"
    }

    # Permit only the reviewed component adapter import, never arbitrary edits
    # to the account page. All behavior remains inside the Overlay wrapper.
    if ($Path -ne 'frontend/src/views/admin/AccountsView.vue') { return $false }
    $patch = Invoke-Git ($Arguments + @('--no-color', '--unified=0', '--', $Path))
    $added = @($patch | Where-Object { $_.StartsWith('+') -and -not $_.StartsWith('+++') })
    $removed = @($patch | Where-Object { $_.StartsWith('-') -and -not $_.StartsWith('---') })
    return $added.Count -eq 1 -and $removed.Count -eq 1 -and
        $removed[0] -ceq "-import UpstreamBillingRateCell from '@/components/account/UpstreamBillingRateCell.vue'" -and
        $added[0] -ceq "+import UpstreamBillingRateCell from '@/custom/modules/upstream-finance/UpstreamBillingRateCell.vue'"
}

function Test-ExactHistoricalUpstreamRevert {
    param(
        [string]$Path,
        [bool]$AgainstWorktree
    )

    # This proof applies only to the currently reviewed incremental baseline.
    # It accepts a shared path only when its final content is byte-for-byte the
    # same as that immutable upstream commit, so it cannot mask new logic.
    if ($Mode -ne 'IncrementalOverlay') {
        return $false
    }

    if ($AgainstWorktree) {
        & $script:GitExecutable diff --quiet $script:HistoricalUpstreamCommit -- $Path
    } else {
        & $script:GitExecutable diff --quiet $script:HistoricalUpstreamCommit $script:TargetCommit -- $Path
    }

    if ($LASTEXITCODE -eq 0) {
        return $true
    }
    if ($LASTEXITCODE -eq 1) {
        return $false
    }
    throw "Cannot compare $Path with approved historical upstream $($script:HistoricalUpstreamCommit)."
}

function Test-ExactReviewedUpstreamHotfix {
    param(
        [string]$Path,
        [bool]$AgainstWorktree
    )

    # A reviewed shared change is accepted only against its immutable review
    # commit or exact upstream file, and with one exact final blob per path.
    $reviewedBlobs = $null
    $expectedTargetBlob = $null
    if ($Mode -eq 'OverlayBoundary' -and $script:BaselineCommit -eq $script:ReviewedUpstreamHotfixBase) {
        $reviewedBlobs = $script:ReviewedUpstreamHotfixBlobs
    } elseif ($Mode -eq 'OverlayBoundary' -and $script:ReviewedOverlayHotfixBlobPairs.ContainsKey($Path)) {
        $upstreamBlob = [string](Invoke-Git @('ls-tree', '-r', '--format=%(objectname)', $script:BaselineCommit, '--', $Path))
        if (-not $upstreamBlob) {
            return $false
        }
        $expectedTargetBlob = $script:ReviewedOverlayHotfixBlobPairs[$Path][$upstreamBlob]
    } elseif ($Mode -eq 'IncrementalOverlay' -and $script:BaselineCommit -eq $script:ReviewedIncrementalHotfixBase) {
        $reviewedBlobs = $script:ReviewedIncrementalHotfixBlobs
    }
    if ($null -ne $reviewedBlobs) {
        $expectedTargetBlob = $reviewedBlobs[$Path]
    }
    if (-not $expectedTargetBlob) {
        return $false
    }

    if ($AgainstWorktree) {
        if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
            return $false
        }
        $actualBlob = [string](Invoke-Git @('hash-object', '--', $Path))
    } else {
        $actualBlob = [string](Invoke-Git @('rev-parse', "$($script:TargetCommit):$Path"))
    }

    return $actualBlob -ceq $expectedTargetBlob
}

function Get-ChangedRows {
    param(
        [string]$Scope,
        [string[]]$DiffArguments
    )

    $changes = Invoke-Git ($DiffArguments + @('--name-status', '--diff-filter=ACMRD', '--find-renames'))
    foreach ($change in $changes | Where-Object { $_ }) {
        $parts = $change -split "`t"
        $changeKind = $parts[0]
        if ($parts.Count -lt 2) {
            throw "Unexpected git name-status row: $change"
        }

        # A rename away from a published migration must fail just like an edit.
        # The destination remains the audited row for all ordinary renames.
        if ($changeKind -match '^R' -and $parts.Count -ge 3 -and $script:PublishedImmutableMigrationPaths.Contains($parts[1])) {
            [pscustomobject]@{
                Scope  = $Scope
                Bucket = 'immutable-migration-change'
                Path   = $parts[1]
            }
        }

        $path = if ($changeKind -match '^[RC]') { $parts[$parts.Count - 1] } else { $parts[1] }
        $bucket = Get-OverlayBucket -Path $path -ChangeKind $changeKind
        if ($bucket -eq 'shared') {
            if (Test-ExactHistoricalUpstreamRevert -Path $path -AgainstWorktree ($Scope -eq 'worktree-tracked')) {
                $bucket = 'historical-upstream-revert'
            } elseif ($changeKind -eq 'D') {
                $bucket = 'shared-cleanup'
            } elseif (Test-ExactReviewedUpstreamHotfix -Path $path -AgainstWorktree ($Scope -eq 'worktree-tracked')) {
                $bucket = 'reviewed-upstream-hotfix'
            } elseif (Test-ApprovedOverlayImport -Arguments $DiffArguments -Path $path) {
                $bucket = 'fixed-mount'
            } else {
                $addedLines = Get-AddedLineCount -Arguments ($DiffArguments + @('--numstat', '--find-renames')) -Path $path
                if (($null -ne $addedLines -and $addedLines -eq 0) -or (Test-ApprovedCleanupTransformation -Arguments $DiffArguments -Path $path)) {
                    $bucket = 'shared-cleanup'
                }
            }
        }

        [pscustomobject]@{
            Scope  = $Scope
            Bucket = $bucket
            Path   = $path
        }
    }
}

function Get-UntrackedWorktreeRows {
    $paths = Invoke-Git @('ls-files', '--others', '--exclude-standard')
    foreach ($path in $paths | Where-Object { $_ }) {
        # An untracked file is necessarily an addition. Do not classify it as
        # deletion-only cleanup merely because it has no numstat entry yet.
        [pscustomobject]@{
            Scope  = 'worktree-untracked'
            Bucket = Get-OverlayBucket -Path $path -ChangeKind 'A'
            Path   = $path
        }
    }
}

function Write-AuditResult {
    param(
        [string]$Scope,
        [object[]]$Rows
    )

    if ($Rows.Count -eq 0) {
        Write-Host "${Scope}: no added or modified paths to classify."
        return @()
    }

    $Rows | Group-Object Bucket | Sort-Object Name | ForEach-Object {
        Write-Host ("{0}: {1}" -f $_.Name, $_.Count)
    }

    $violations = @($Rows | Where-Object { $_.Bucket -in @('shared', 'immutable-migration-change') })
    if ($violations.Count -eq 0) {
        Write-Host "${Scope}: boundary classification passed."
        return @()
    }

    Write-Host "${Scope}: boundary classification failed. Disallowed paths:"
    $violations | Select-Object -ExpandProperty Path | Sort-Object -Unique | ForEach-Object {
        Write-Host "  $_"
    }
    return $violations
}

$script:GitExecutable = Resolve-GitPath -RequestedPath $GitPath
$script:HistoricalUpstreamCommit = '43d4bae2464387817560a1aeb0b023cd0c9b22ee'
$script:ReviewedUpstreamHotfixBase = '396a9d1130c9a8ab977e6a959a4fdd2d9f95dd27'
$script:ReviewedUpstreamHotfixBlobs = @{
    'backend/internal/repository/custom_group_usage_rollup_repo.go' = '1342478ab68e32dac4d1f8708a11decd6f31267a'
    'backend/internal/repository/dashboard_aggregation_repo.go' = '5266aef6f6fa4346619e882feb116d1284757105'
}
$script:ReviewedOverlayHotfixBlobPairs = @{
    # The streaming usage helper takes the semantic output marker in Bedrock.
    'backend/internal/service/gateway_bedrock.go' = @{
        '196d9775790f01cd8f883149a0bff11f256756c1' = '9a2c98d629c330d6fa0302fa4c3b28290b813c80'
    }
    # The native probe supplies the locked prior multiplier to an injected
    # audit factory. The v0.2.27 upstream change is only an Ollama comment.
    'backend/internal/service/upstream_billing_probe.go' = @{
        '55c07c17861ba004adb18a36fb10d74bcf06729b' = '1fde7e8ad06159b3108f015ed524b8b5e5aea57e'
        '46a898f4589a5e9fe6977b001b5c631ae6cf5344' = 'bfee51204d094ea572f85c6e8ce819e037658024'
    }
    # Channel mapping can invalidate the canonical image classification hint.
    'backend/internal/service/openai_image_intent_hint.go' = @{
        'f8f966e5fca5a12c5b8122c8d1e266afc6b38ca0' = '4e34f07ce8f94e33db496b655af16c4ac202a638'
    }
    # Native composite dispatch carries the authenticated group into both
    # audit scopes without replacing the serving group in audit records.
    'backend/internal/handler/security_audit_helper.go' = @{
        '21e8f2a0354934721f14db67abbf9ea8272b3731' = '54cc403545273286dfe224547fddac51a4278288'
    }
    'backend/internal/securityaudit/coordinator_legacy.go' = @{
        '280288431f1b2ef7dcb0d51adde218edc5f44e31' = 'e370dc0c5edca23a359956c9a10dd7de1d93de48'
    }
    'backend/internal/securityaudit/prompt_config.go' = @{
        '92603d9ff456110e2218d1a0667a02f89a2bd896' = '17efbe03b3794fcd0602531715d1c0095fc43635'
    }
    'backend/internal/securityaudit/prompt_enqueue.go' = @{
        '6336b477dd2975893f88cb53859b78042432045b' = '39b7d8a93bfa7c2ea8831c99c5ea0d2ac241f170'
    }
    'backend/internal/securityaudit/prompt_service.go' = @{
        '5f04322b1d1257fe815127a85ade8b6f72c702b6' = '27617cc329d7e1ec49ad30b112818dd6953ecb32'
    }
    'backend/internal/securityaudit/prompt_types.go' = @{
        'c63fa626a4adf7fff99a84e1004c1d590e059fc2' = '78e315794959808403ad3d0bdcf34049ec9cc38c'
    }
    'backend/internal/service/content_moderation_accounts.go' = @{
        'c1efcde852183a7968a0b58295d4f154ba44dbb7' = 'ecbc2c23baade13fc53f5388279b7fc88ce0774f'
    }
}
$script:ReviewedIncrementalHotfixBase = '54dcc7eacebe5075077ce6ab5bfed18321e05c67'
$script:ReviewedIncrementalHotfixBlobs = @{
    # Smart-routing shared request lifecycle adapters. Provider policy,
    # persistence, retention, strategy presets, and UI normalization remain
    # owned by the backend/frontend custom smart-routing modules.
    'backend/internal/handler/failover_loop.go' = '42471ec7cda1386e08af7f79a27121bbede17098'
    'backend/internal/handler/openai_chat_completions.go' = 'b1437942c9357e79c09f2adec51b18b3dc57b14e'
    # Reviewed 6db9b39d: group-scoped exclusions, bounded capacity retries,
    # final permission checks, and stable outcome/audit context adapters.
    'backend/internal/handler/gateway_handler.go' = 'b5ad13d349712d91d3afa42a483e7846a03e3a50'
    'backend/internal/handler/gateway_handler_chat_completions.go' = '0ae7780c4b6d114d9b72eeba9e54dd6e45261f5f'
    'backend/internal/handler/gateway_handler_responses.go' = '3f6ce431d04565321723a3d579e3d003fb1029d8'
    'backend/internal/handler/gemini_v1beta_handler.go' = '55f720f405dbdf2c87d97e6b9879e8fda9ad7043'
    'backend/internal/handler/openai_gateway_handler.go' = '92ccd3738aa0e6ca586f95548944040992ab3d4b'
    'backend/internal/handler/smart_routing_retry.go' = '34638ab5588615ea6ff2a78e2dcc3b84eddac489'
    'backend/internal/server/middleware/api_key_auth.go' = '1d25137b90b70eb05513b8a3cc394aeb5af06e4f'
    'backend/internal/server/middleware/audit_log.go' = 'f85db4d5747e80c8033fffa88d548e61214c03d0'
    'backend/internal/service/gateway_scheduling.go' = 'b0184ef2588c79e0e1639c39959096a1a316cc60'
    'backend/internal/service/openai_account_scheduler.go' = '7e01be914e7de40bba276aa02be7d969ead6febf'
    'backend/internal/service/smart_routing_context.go' = 'f0132179637b00db6c924bd85fa8f12d3603957b'
    'backend/internal/service/smart_routing_feedback.go' = '099028e38f633c5957b206a14737143f65e19376'
    'backend/internal/service/smart_routing_permission.go' = '0a10846036f5d711a81cad8e1b076f75efa94bac'
    # Reviewed generic UI fixes and existing presentation text. These hashes
    # prevent the exception from becoming a reusable shared-path allowlist.
    'frontend/src/components/common/DateRangePicker.vue' = '78c70c3e69f5af4c9defe1fcc25f3c0f7a06d401'
    'frontend/src/components/user/dashboard/UserDashboardCharts.vue' = '6a662cfd8e65555f37005ba6694433a41af07864'
    'frontend/src/features/channel-monitor-v2/monitorFormat.ts' = 'a1100bfb789775840144342f5899536792a9f894'
    'frontend/src/i18n/locales/en/dashboard.ts' = '521da623a750db18fa73eb841a48401b89c29c03'
    'frontend/src/i18n/locales/zh/dashboard.ts' = '0299b31aae3e8ccc663550509f36f351b115c7ce'
    'frontend/src/views/admin/DashboardView.vue' = 'df8c62fc28b9c1482a3e3cc7588008a9abc41a91'
    'frontend/src/views/admin/UsageView.vue' = 'cb28e2add30d4789d3670748581d25ab1edcd32c'
    'frontend/src/views/user/UsageView.vue' = 'b5dda9378f7796d8a2676e33a3fec3a6309b2ff3'
}
$script:FixedMountAllowlist = [System.Collections.Generic.HashSet[string]]::new([string[]]@(
    'backend/internal/server/http.go',
    'backend/internal/server/router.go',
    'backend/internal/handler/settingsext/mount.go',
    'backend/internal/handler/setting_handler.go',
    'backend/internal/handler/admin/setting_handler.go',
    'backend/internal/handler/admin/setting_handler_update.go',
    'backend/internal/handler/dto/settings.go',
    'backend/internal/web/embed_on.go',
    'frontend/src/components/layout/AppHeader.vue',
    'frontend/src/components/layout/AppSidebar.vue',
    'frontend/src/i18n/locales/en/admin/index.ts',
    'frontend/src/i18n/locales/en/index.ts',
    'frontend/src/i18n/locales/zh/admin/index.ts',
    'frontend/src/i18n/locales/zh/index.ts',
    'frontend/src/router/index.ts',
    'frontend/src/router/meta.d.ts',
    'frontend/src/stores/app.ts',
    'frontend/src/api/admin/settings.ts',
    'frontend/src/types/index.ts',
    'frontend/src/utils/featureFlags.ts',
    'frontend/src/views/admin/SettingsView.vue',
    # Channel monitor V2 presentation mounts. These files may render generic
    # registered settings/source components and carry generic extension data;
    # provider-specific probe rules remain under frontend/src/custom.
    'frontend/src/api/channelMonitorV2.ts',
    'frontend/src/features/channel-monitor-v2/MonitorSettingsPanel.vue',
    'frontend/src/views/admin/ChannelMonitorView.vue',
    'frontend/src/views/user/ChannelStatusV2View.vue',
    # Presentation-only Overlay adapters. They delegate display classification
    # or formatting to frontend/src/custom and must not contain custom rules.
    'frontend/src/views/admin/UsersView.vue',
    'frontend/src/components/admin/user/UserBalanceHistoryModal.vue',
    'frontend/src/views/user/AffiliateView.vue',
    'frontend/src/views/user/RedeemView.vue',
    # Site identity display mounts: only consume the Overlay's name, title,
    # logo, or shared copyright year. No branding rules live in these files.
    'frontend/src/main.ts',
    'frontend/src/App.vue',
    'frontend/src/router/title.ts',
    'frontend/src/components/layout/AuthLayout.vue',
    'frontend/src/components/modelPlaza/PlazaNavBar.vue',
    'frontend/src/components/keys/UseKeyModal.vue',
    'frontend/src/views/HomeView.vue',
    'frontend/src/views/KeyUsageView.vue',
    'frontend/src/views/auth/RegisterView.vue',
    # Login consumes a settings projection; no provider policy lives here.
    'frontend/src/views/auth/LoginView.vue',
    'frontend/src/views/auth/EmailVerifyView.vue',
    'frontend/src/views/public/LegalDocumentView.vue',
    'frontend/src/views/user/BatchImageGuideView.vue'
))
$script:CompositionRootAllowlist = [System.Collections.Generic.HashSet[string]]::new([string[]]@(
    'backend/cmd/server/wire.go',
    'backend/cmd/server/wire_gen.go',
    'backend/internal/handler/wire.go',
    'backend/internal/service/wire.go'
))
$script:RestrictedPlatformPortAllowlist = [System.Collections.Generic.HashSet[string]]::new([string[]]@(
    'backend/internal/service/setting_service.go',
    'backend/internal/service/admin_service.go',
    'backend/internal/service/admin_user.go',
    'backend/internal/service/code_generator.go',
    'backend/internal/service/redeem_service.go',
    # Generic channel-monitor scheduling, observation, and V2 result ports.
    # Concrete active-probe settings, persistence, and merge policy remain in
    # backend/internal/custom/modules/channel-monitor-v2-active-probes.
    'backend/internal/service/channel_monitor_runner.go',
    'backend/internal/service/channel_monitor_service.go',
    'backend/internal/service/channel_monitor_v2.go',
    # Display configuration/email/payment identity mounts. These only use the
    # narrow branding adapter or its default; no new core business behavior.
    'backend/internal/service/setting_features.go',
    'backend/internal/service/setting_parse.go',
    'backend/internal/service/setting_public.go',
    'backend/internal/service/auth_email_binding.go',
    'backend/internal/service/auth_oauth_email_flow.go',
    'backend/internal/service/auth_service.go',
    'backend/internal/service/user_service.go',
    'backend/internal/service/balance_notify_service.go',
    'backend/internal/service/notification_email_service.go',
    'backend/internal/service/content_moderation.go',
    'backend/internal/service/openai_codex_models_service.go',
    'backend/internal/service/openai_live_attestation.go',
    'backend/internal/service/totp_service.go',
    'backend/internal/service/payment_order.go',
    # Password login invokes a generic CAPTCHA policy port with upstream fallback.
    'backend/internal/handler/auth_handler.go'
))
$script:PublishedImmutableMigrationPaths = [System.Collections.Generic.HashSet[string]]::new([string[]]@(
    'backend/migrations/173_port_balance_features.sql',
    'backend/migrations/174_add_entry_feature_switches.sql',
    'backend/migrations/175_add_game_hall_dedicated_tables.sql',
    'backend/migrations/176_backfill_game_hall_dedicated_balances.sql',
    'backend/migrations/177_migrate_legacy_checkin_records.sql',
    'backend/migrations/178_add_game_hall_rounds.sql',
    'backend/migrations/179_repair_legacy_checkin_migration.sql',
    'backend/migrations/180_add_user_game_hall_disabled.sql',
    'backend/migrations/181_create_reward_deliveries.sql',
    'backend/migrations/185_widen_large_balance_amount_columns.sql',
    'backend/migrations/187_move_game_hall_user_access.sql',
    # Historical repair migration. It is keyed by full filename in
    # schema_migrations and must stay byte-for-byte immutable after release.
    'backend/migrations/192_restore_ops_monitoring_schema.sql'
))

# rev-parse produces exactly one line. Do not index the scalar result: in
# PowerShell that would select the first character of the SHA.
$targetCommit = [string](Invoke-Git @('rev-parse', '--verify', "$TargetRef^{commit}"))
$script:TargetCommit = $targetCommit
if ($Mode -eq 'OverlayBoundary') {
    if (-not $UpstreamRef) {
        throw 'OverlayBoundary requires -UpstreamRef with a reviewed upstream commit SHA.'
    }
    if ($UpstreamRef -match '(^|/)origin/main$') {
        throw 'OverlayBoundary does not accept a floating origin/main reference. Resolve and pass its commit SHA.'
    }
    $baselineCommit = [string](Invoke-Git @('rev-parse', '--verify', "$UpstreamRef^{commit}"))
    if (-not (Test-GitAncestor -Ancestor $baselineCommit -Descendant $targetCommit)) {
        throw "OverlayBoundary requires upstream $baselineCommit to be an ancestor of target $targetCommit."
    }
    $auditBaseLabel = "reviewed upstream $baselineCommit"
} else {
    if ([string]::IsNullOrWhiteSpace($BaselineRef)) {
        $BaselineRef = if ($Mode -eq 'HistoricalAudit') { $script:HistoricalBaselineRef } else { $script:IncrementalBaselineRef }
    }
    $baselineCommit = [string](Invoke-Git @('rev-parse', '--verify', "$BaselineRef^{commit}"))
    $auditBaseLabel = "reviewed $Mode baseline $baselineCommit"
}
$script:BaselineCommit = $baselineCommit

$range = "$baselineCommit..$targetCommit"
if ($baselineCommit -eq $targetCommit) {
    Write-Host "Committed audit: no commits after $auditBaseLabel. This is not a worktree audit."
    $committedRows = @()
    $committedViolations = @()
} else {
    $committedRows = @(Get-ChangedRows -Scope "committed $range" -DiffArguments @('diff', $range))
    $committedViolations = @(Write-AuditResult -Scope "Committed audit ($range)" -Rows $committedRows)
}

$worktreeViolations = @()
if ($IncludeWorktree) {
    $trackedWorktreeRows = @(Get-ChangedRows -Scope 'worktree-tracked' -DiffArguments @('diff', $targetCommit))
    $untrackedWorktreeRows = @(Get-UntrackedWorktreeRows)
    $worktreeRows = @($trackedWorktreeRows + $untrackedWorktreeRows)
    $worktreeViolations = @(Write-AuditResult -Scope "Worktree audit (against $TargetRef)" -Rows $worktreeRows)
} else {
    Write-Host 'Worktree audit skipped. Use -IncludeWorktree before accepting uncommitted migration work.'
}

if (($committedViolations.Count + $worktreeViolations.Count) -gt 0) {
    if ($ReportPath) {
        $report = [pscustomobject]@{
            Mode = $Mode; BaseCommit = $baselineCommit; TargetCommit = $targetCommit
            CommittedRows = @($committedRows); WorktreeRows = @($worktreeRows)
            Violations = @($committedViolations + $worktreeViolations)
        }
        $reportDirectory = Split-Path -Parent $ReportPath
        if ($reportDirectory) { New-Item -ItemType Directory -Force -Path $reportDirectory | Out-Null }
        $report | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $ReportPath -Encoding UTF8
    }
    Write-Host 'Move business code into custom/, restore immutable migrations, or obtain a reviewed mount, composition-root, or platform-port allowlist change.'
    exit 1
}

if ($ReportPath) {
    $report = [pscustomobject]@{
        Mode = $Mode; BaseCommit = $baselineCommit; TargetCommit = $targetCommit
        CommittedRows = @($committedRows); WorktreeRows = @($worktreeRows)
        Violations = @()
    }
    $reportDirectory = Split-Path -Parent $ReportPath
    if ($reportDirectory) { New-Item -ItemType Directory -Force -Path $reportDirectory | Out-Null }
    $report | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $ReportPath -Encoding UTF8
}

Write-Host 'Overlay boundary gate completed without shared additions in the selected audit scope.'
