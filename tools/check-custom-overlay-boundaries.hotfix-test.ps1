$ErrorActionPreference = 'Stop'
$tokens = $null
$parseErrors = $null
$ast = [System.Management.Automation.Language.Parser]::ParseFile(
    (Join-Path $PSScriptRoot 'check-custom-overlay-boundaries.ps1'), [ref]$tokens, [ref]$parseErrors)
if ($parseErrors.Count) { throw 'Boundary script has parse errors' }

$definition = $ast.Find({ param($node) $node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $node.Name -eq 'Test-ExactReviewedUpstreamHotfix' }, $true)
. ([scriptblock]::Create($definition.Extent.Text))
foreach ($definition in $ast.EndBlock.Statements | Where-Object {
    $_ -is [System.Management.Automation.Language.AssignmentStatementAst] -and $_.Left.Extent.Text -like '$script:Reviewed*'
}) {
    . ([scriptblock]::Create($definition.Extent.Text))
}

function Invoke-Git {
    param([string[]]$Arguments)
    if ($Arguments[0] -eq 'ls-tree' -and $Arguments[-3] -eq $script:BaselineCommit -and $Arguments[-1] -eq $script:path) {
        return $script:upstreamBlob
    }
    if ($Arguments[0] -eq 'rev-parse' -and $Arguments[-1] -eq "${script:TargetCommit}:$script:path") {
        return $script:targetBlob
    }
    throw "Unexpected Git call: $($Arguments -join ' ')"
}

$Mode = 'OverlayBoundary'
$script:BaselineCommit = '1111111111111111111111111111111111111111'
$script:TargetCommit = '2222222222222222222222222222222222222222'
$script:path = 'backend/internal/service/gateway_bedrock.go'
$script:upstreamBlob = '196d9775790f01cd8f883149a0bff11f256756c1'
$script:targetBlob = '9a2c98d629c330d6fa0302fa4c3b28290b813c80'
if (-not (Test-ExactReviewedUpstreamHotfix -Path $script:path)) { throw 'Reviewed Bedrock blobs rejected at a new upstream commit' }

$script:upstreamBlob = '3333333333333333333333333333333333333333'
if (Test-ExactReviewedUpstreamHotfix -Path $script:path) { throw 'Changed upstream Bedrock blob accepted' }
$script:upstreamBlob = $null
if (Test-ExactReviewedUpstreamHotfix -Path $script:path) { throw 'Missing upstream Bedrock file accepted' }
$script:upstreamBlob = '196d9775790f01cd8f883149a0bff11f256756c1'
$script:targetBlob = '3333333333333333333333333333333333333333'
if (Test-ExactReviewedUpstreamHotfix -Path $script:path) { throw 'Changed downstream Bedrock blob accepted' }

$script:path = 'backend/internal/service/upstream_billing_probe.go'
$script:upstreamBlob = '55c07c17861ba004adb18a36fb10d74bcf06729b'
$script:targetBlob = '1fde7e8ad06159b3108f015ed524b8b5e5aea57e'
if (-not (Test-ExactReviewedUpstreamHotfix -Path $script:path)) { throw 'Reviewed native probe audit mount rejected' }
if (Test-ExactReviewedUpstreamHotfix -Path 'backend/internal/service/other.go') { throw 'Unreviewed shared path accepted' }
$Mode = 'IncrementalOverlay'
if (Test-ExactReviewedUpstreamHotfix -Path $script:path) { throw 'OverlayBoundary reviewed blobs leaked into IncrementalOverlay' }
Write-Output 'PASS: exact upstream and downstream hotfix blobs; changed blobs rejected'
