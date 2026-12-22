# Windows black-box checks with a WinGet double. Runs under Windows PowerShell
# 5.1 and PowerShell 7. The double records arguments and exit codes; no real
# package manager, source or agreement is touched.
param([Parameter(Mandatory = $true)][string]$Omega)
$ErrorActionPreference = 'Stop'
$Omega = (Resolve-Path -LiteralPath $Omega).Path
# cmd.exe reads batch files in the OEM code page: keep the double's paths ASCII
# and put the profile under a Unicode name with a space.
$work = Join-Path ([IO.Path]::GetTempPath()) ('omega-qa-' + [guid]::NewGuid())
$fake = Join-Path $work 'bin'
$profileDir = Join-Path $work 'perfil Ω'
New-Item -ItemType Directory -Force -Path $fake, (Join-Path $profileDir 'local'), (Join-Path $profileDir 'roaming') | Out-Null
$calls = Join-Path $work 'calls.txt'
$rcFile = Join-Path $work 'rc.txt'
$double = @"
@echo off
echo %*>>"$calls"
set RC=0
if exist "$rcFile" set /p RC=<"$rcFile"
echo qa-package 1.0 2.0
exit /b %RC%
"@
[IO.File]::WriteAllText((Join-Path $fake 'winget.cmd'), $double, [Text.Encoding]::ASCII)
$env:PATH = "$fake;$env:PATH"
$env:OMEGA_LANG = 'en'
$env:NO_COLOR = '1'
$failures = @()
function Check($label, $ok) { if (!$ok) { $script:failures += $label; Write-Host "FAIL $label" } else { Write-Host "ok   $label" } }
# Profiles: Unicode with a space, beyond MAX_PATH, and the same tree through UNC.
$longDir = $profileDir
while ($longDir.Length -lt 300) { $longDir = Join-Path $longDir 'segment-0123456789abcdef' }
$uncDir = '\\localhost\' + $profileDir.Substring(0, 1) + '$' + $profileDir.Substring(2)
try {
  foreach ($root in @($profileDir, $longDir, $uncDir)) {
    $env:USERPROFILE = Join-Path $root 'home'
    $env:LOCALAPPDATA = Join-Path $root 'local'
    $env:APPDATA = Join-Path $root 'roaming'
    $where = @{ $profileDir = 'unicode'; $longDir = 'long'; $uncDir = 'unc' }[$root]
    if ($where -eq 'unc' -and !(Test-Path -LiteralPath $root)) { Write-Host 'skip UNC profile: administrative share unavailable'; continue }
    foreach ($case in @(
            @{ rc = '0'; ok = $true; want = 'qa-package' },
            @{ rc = '3010'; ok = $false; want = 'RebootRequired=True' },
            @{ rc = '17'; ok = $false; want = 'Intervention required' })) {
        Set-Content -LiteralPath $rcFile -Value $case.rc -Encoding ASCII
        if (Test-Path -LiteralPath $calls) { Remove-Item -LiteralPath $calls }
        $started = Get-Date
        # Windows PowerShell 5.1 turns redirected native stderr into
        # NativeCommandError. Inspect expected failures by exit code and text.
        $previousAction = $ErrorActionPreference
        try {
            $ErrorActionPreference = 'Continue'
            $out = (& $Omega steps run winget-outdated 2>&1 | Out-String)
            $code = $LASTEXITCODE
        } finally {
            $ErrorActionPreference = $previousAction
        }
        $seconds = ((Get-Date) - $started).TotalSeconds
        Check "$where winget-outdated rc=$($case.rc) result" (($code -eq 0) -eq $case.ok)
        Check "$where winget-outdated rc=$($case.rc) cause" ($out -like "*$($case.want)*")
        Check "$where winget-outdated rc=$($case.rc) bounded" ($seconds -lt 60)
        $recorded = @(Get-Content -LiteralPath $calls)
        Check "$where winget-outdated rc=$($case.rc) single query" ($recorded.Count -eq 1 -and $recorded[0] -like 'upgrade*')
        Check "$where winget-outdated rc=$($case.rc) no consent" (!($recorded -match '--accept'))
    }
  }
  $env:USERPROFILE = Join-Path $profileDir 'home'
  $env:LOCALAPPDATA = Join-Path $profileDir 'local'
  $env:APPDATA = Join-Path $profileDir 'roaming'
    Remove-Item -LiteralPath (Join-Path $fake 'winget.cmd')
    $out = (& $Omega steps --json | Out-String) | ConvertFrom-Json
    if (Get-Command winget -ErrorAction SilentlyContinue) {
        Write-Host 'skip absent App Installer: the runner has its own winget'
    } else {
        Check 'absent App Installer hides winget' (!(@($out | Where-Object { $_.id -eq 'winget-outdated' -and $_.available }).Count))
    }
    Check 'package inventory is listed' (@($out | Where-Object { $_.id -eq 'windows-packages' }).Count -eq 1)
} finally {
    Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
}
if ($failures.Count) { throw ('{0} Windows QA check(s) failed' -f $failures.Count) }
