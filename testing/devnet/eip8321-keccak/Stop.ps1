param([string]$KurtosisPath, [string]$Enclave = 'bct-eip8321-keccak', [switch]$Remove)
$ErrorActionPreference = 'Stop'
if (-not $KurtosisPath) {
    $workspace = (Resolve-Path (Join-Path $PSScriptRoot '../../../..')).Path
    $KurtosisPath = Join-Path $workspace '.tools/kurtosis-1.23/kurtosis.exe'
}
if ($Remove) { & $KurtosisPath enclave rm --force $Enclave }
else { & $KurtosisPath enclave stop $Enclave }
if ($LASTEXITCODE -ne 0) { throw "Could not stop/remove $Enclave" }
