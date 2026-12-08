param(
    [Parameter(Mandatory=$true)][string]$ServerUrl,
    [Parameter(Mandatory=$true)][string]$Token,
    [string]$BinaryPath = ".\xmhub.exe",
    [switch]$Readonly
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $BinaryPath)) {
    throw "xmhub.exe not found at: $BinaryPath"
}

$resolved = (Resolve-Path $BinaryPath).Path
$argsList = @("agent", "install", "--server", $ServerUrl, "--token", $Token)
if ($Readonly) {
    $argsList += "--readonly"
}

& $resolved @argsList
& $resolved agent start
Write-Host "xmhub-agent Windows service installed and started."
