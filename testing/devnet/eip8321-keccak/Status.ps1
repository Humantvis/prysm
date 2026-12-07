param([string]$KurtosisPath, [string]$Enclave = 'bct-eip8321-keccak')
$ErrorActionPreference = 'Stop'
if (-not $KurtosisPath) {
    $workspace = (Resolve-Path (Join-Path $PSScriptRoot '../../../..')).Path
    $KurtosisPath = Join-Path $workspace '.tools/kurtosis-1.23/kurtosis.exe'
}
$nodes = foreach ($index in 1,2) {
    $endpoint = & $KurtosisPath port print $Enclave "cl-$index-prysm-geth" http
    if ($LASTEXITCODE -ne 0 -or -not $endpoint) { throw "Could not locate running node $index in $Enclave" }
    $url = ([string]$endpoint).Trim()
    $head = Invoke-RestMethod "$url/eth/v1/beacon/headers/head"
    $fork = Invoke-RestMethod "$url/eth/v1/beacon/states/head/fork"
    $finality = Invoke-RestMethod "$url/eth/v1/beacon/states/head/finality_checkpoints"
    [pscustomobject]@{
        node = $index; url = $url; slot = $head.data.header.message.slot
        root = $head.data.root; fork_version = $fork.data.current_version
        finalized_epoch = $finality.data.finalized.epoch
        execution_optimistic = $head.execution_optimistic
    }
}
$nodes | Format-Table
