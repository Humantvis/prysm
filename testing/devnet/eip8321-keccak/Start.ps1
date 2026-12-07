param([string]$KurtosisPath, [string]$PackagePath, [string]$Enclave = 'bct-eip8321-keccak')
$ErrorActionPreference = 'Stop'
if (-not $KurtosisPath) {
    $workspace = (Resolve-Path (Join-Path $PSScriptRoot '../../../..')).Path
    $KurtosisPath = Join-Path $workspace '.tools/kurtosis-1.23/kurtosis.exe'
}
if (-not (Test-Path -LiteralPath $KurtosisPath)) { throw 'Provide -KurtosisPath pointing to your Kurtosis CLI' }
$prepared = & (Join-Path $PSScriptRoot 'Prepare-Package.ps1') -PackagePath $PackagePath
$PackagePath = [string](@($prepared)[-1])
& $KurtosisPath engine start
if ($LASTEXITCODE -ne 0) { throw 'Could not start Kurtosis engine' }
$argsFile = Join-Path $PSScriptRoot 'network-params.yaml'
$runCli = $KurtosisPath
$temporary = $null
try {
    # Windows Kurtosis cannot reliably archive local packages under paths containing spaces.
    if ([Environment]::OSVersion.Platform -eq 'Win32NT' -and ($PackagePath -match '\s' -or $KurtosisPath -match '\s')) {
        $tempParent = [IO.Path]::GetFullPath([IO.Path]::GetTempPath())
        $temporary = Join-Path $tempParent ('prysm-keccak-' + [guid]::NewGuid().ToString('N'))
        New-Item -ItemType Directory -Path $temporary | Out-Null
        $packageCopy = Join-Path $temporary 'ethereum-package'
        New-Item -ItemType Directory -Path $packageCopy | Out-Null
        foreach ($item in Get-ChildItem -LiteralPath $PackagePath -Force) {
            if ($item.Name -ne '.git') { Copy-Item -LiteralPath $item.FullName -Destination $packageCopy -Recurse -Force }
        }
        $runCli = Join-Path $temporary 'kurtosis.exe'
        Copy-Item -LiteralPath $KurtosisPath -Destination $runCli
        Copy-Item -LiteralPath $argsFile -Destination (Join-Path $temporary 'network-params.yaml')
        $PackagePath = $packageCopy
        $argsFile = Join-Path $temporary 'network-params.yaml'
    }
    & $runCli run $PackagePath --enclave $Enclave --args-file $argsFile --image-download missing --verbosity brief
    if ($LASTEXITCODE -ne 0) { throw 'Devnet launch failed; inspect Kurtosis output' }
} finally {
    if ($temporary -and (Test-Path -LiteralPath $temporary)) {
        $resolved = (Resolve-Path -LiteralPath $temporary).Path
        $boundary = $tempParent.TrimEnd([IO.Path]::DirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar
        if (-not $resolved.StartsWith($boundary, [StringComparison]::OrdinalIgnoreCase)) { throw 'Unsafe temporary cleanup path' }
        Remove-Item -LiteralPath $resolved -Recurse -Force
    }
}
& (Join-Path $PSScriptRoot 'Status.ps1') -KurtosisPath $KurtosisPath -Enclave $Enclave
