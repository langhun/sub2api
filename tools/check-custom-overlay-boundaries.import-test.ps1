$ErrorActionPreference = 'Stop'
$tokens = $null
$parseErrors = $null
$ast = [System.Management.Automation.Language.Parser]::ParseFile(
    (Join-Path $PSScriptRoot 'check-custom-overlay-boundaries.ps1'), [ref]$tokens, [ref]$parseErrors)
if ($parseErrors.Count) { throw 'Boundary script has parse errors' }
$definition = $ast.Find({ param($node) $node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $node.Name -eq 'Test-ApprovedOverlayImport' }, $true)
. ([scriptblock]::Create($definition.Extent.Text))
function Invoke-Git { param([string[]]$Arguments) return $script:fixture }
$original = @(
    "-import UpstreamBillingRateCell from '@/components/account/UpstreamBillingRateCell.vue'",
    "+import UpstreamBillingRateCell from '@/custom/modules/upstream-finance/UpstreamBillingRateCell.vue'"
)
$script:fixture = $original
$path = 'frontend/src/views/admin/AccountsView.vue'
if (-not (Test-ApprovedOverlayImport -Path $path)) { throw 'Exact mount rejected' }
$script:fixture = $original + '+const businessLogic = true'
if (Test-ApprovedOverlayImport -Path $path) { throw 'Extra business code accepted' }
$script:fixture = $original + '-existingBusinessLogic()'
if (Test-ApprovedOverlayImport -Path $path) { throw 'Unrelated deletion accepted' }
$script:fixture = @($original[0], "+import UpstreamBillingRateCell from '@/custom/another-module.vue'")
if (Test-ApprovedOverlayImport -Path $path) { throw 'Unreviewed import accepted' }
$script:fixture = $original
if (Test-ApprovedOverlayImport -Path 'frontend/src/views/admin/UsersView.vue') { throw 'Unreviewed page accepted' }
$script:fixture = @(
    ('-' + [char]9 + 'script := []byte(`<script nonce="` + NonceHTMLPlaceholder + `">window.__APP_CONFIG__=` + string(settingsJSON) + `;</script>`)'),
    ('+' + [char]9 + 'script := []byte(`<script nonce="` + NonceHTMLPlaceholder + `" data-cfasync="false">window.__APP_CONFIG__=` + string(settingsJSON) + `;</script>`)')
)
if (-not (Test-ApprovedOverlayImport -Path 'backend/internal/web/embed_on.go')) { throw 'Rocket Loader settings mount rejected' }
$script:fixture += '+unreviewedSettingsBehavior()'
if (Test-ApprovedOverlayImport -Path 'backend/internal/web/embed_on.go') { throw 'Extra settings behavior accepted' }
$script:fixture = @(
    "-import { updateFavicon } from '@/utils/branding'",
    "+import { updateFavicon } from '@/custom/branding'"
)
if (-not (Test-ApprovedOverlayImport -Path 'frontend/src/App.vue')) { throw 'Brand favicon mount rejected' }
$script:fixture += '+updateFavicon(newLogo)'
if (Test-ApprovedOverlayImport -Path 'frontend/src/App.vue') { throw 'Extra App.vue behavior accepted' }
Write-Output 'PASS: exact Overlay imports and Rocket Loader mount; extra behavior rejected'
