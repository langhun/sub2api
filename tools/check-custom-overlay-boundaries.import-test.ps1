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
Write-Output 'PASS: exact Overlay import and four rejection cases'
