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
$script:upstreamBlob = '46a898f4589a5e9fe6977b001b5c631ae6cf5344'
$script:targetBlob = 'bfee51204d094ea572f85c6e8ce819e037658024'
if (-not (Test-ExactReviewedUpstreamHotfix -Path $script:path)) { throw 'Reviewed v0.2.27 probe audit mount rejected' }
$script:targetBlob = '1fde7e8ad06159b3108f015ed524b8b5e5aea57e'
if (Test-ExactReviewedUpstreamHotfix -Path $script:path) { throw 'Probe audit accepted a target for a different upstream blob' }

$script:path = 'backend/internal/service/openai_image_intent_hint.go'
$script:upstreamBlob = 'f8f966e5fca5a12c5b8122c8d1e266afc6b38ca0'
$script:targetBlob = '4e34f07ce8f94e33db496b655af16c4ac202a638'
if (-not (Test-ExactReviewedUpstreamHotfix -Path $script:path)) { throw 'Reviewed image intent cache invalidation rejected' }
if (Test-ExactReviewedUpstreamHotfix -Path 'backend/internal/service/other.go') { throw 'Unreviewed shared path accepted' }
$script:path = 'backend/internal/securityaudit/prompt_service.go'
$script:upstreamBlob = '5f04322b1d1257fe815127a85ade8b6f72c702b6'
$script:targetBlob = '27617cc329d7e1ec49ad30b112818dd6953ecb32'
if (-not (Test-ExactReviewedUpstreamHotfix -Path $script:path)) { throw 'Reviewed composite audit scope rejected' }
$script:targetBlob = '3333333333333333333333333333333333333333'
if (Test-ExactReviewedUpstreamHotfix -Path $script:path) { throw 'Changed composite audit scope accepted' }
$script:targetBlob = '27617cc329d7e1ec49ad30b112818dd6953ecb32'
$Mode = 'IncrementalOverlay'
if (Test-ExactReviewedUpstreamHotfix -Path $script:path) { throw 'OverlayBoundary reviewed blobs leaked into IncrementalOverlay' }
Write-Output 'PASS: exact upstream and downstream hotfix blobs; changed blobs rejected'
