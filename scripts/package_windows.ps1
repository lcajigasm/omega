# Build the native Windows WinUI 3 GUI + omega-gui-bridge.exe.
# Usage: pwsh scripts/package_windows.ps1 -Version 0.48.0 -Arch amd64 -OutDir dist
param(
    [string]$Version = "dev",
    [ValidateSet("amd64", "arm64")]
    [string]$Arch = "amd64",
    [string]$OutDir = "bin"
)

$ErrorActionPreference = "Stop"
$ver = $Version.TrimStart("v")
$rid = if ($Arch -eq "arm64") { "win-arm64" } else { "win-x64" }
$plat = if ($Arch -eq "arm64") { "ARM64" } else { "x64" }

$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    $stage = Join-Path $OutDir "omega-gui-win-$Arch"
    if (Test-Path $stage) { Remove-Item -Recurse -Force $stage }
    New-Item -ItemType Directory -Force -Path $stage | Out-Null

    # 1. Build Go headless bridge (no console window: -H windowsgui)
    $env:GOOS = "windows"
    $env:GOARCH = $Arch
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags "-s -w -X main.version=v$ver -H windowsgui" `
        -o (Join-Path $stage "omega-gui-bridge.exe") ./cmd/omega-gui-bridge
    if ($LASTEXITCODE -ne 0) { throw "go build omega-gui-bridge failed ($LASTEXITCODE)" }

    # 2. Publish native WinUI 3 app (unpackaged, self-contained Windows App SDK)
    dotnet publish windows/OmegaApp/OmegaApp.csproj `
        -c Release `
        -r $rid `
        -p:Platform=$plat `
        -p:SelfContained=true `
        -p:WindowsAppSDKSelfContained=true `
        -o $stage
    if ($LASTEXITCODE -ne 0) { throw "dotnet publish OmegaApp failed ($LASTEXITCODE)" }

    Copy-Item LICENSE (Join-Path $stage "LICENSE")
    Write-Output $stage
} finally {
    Pop-Location
}
