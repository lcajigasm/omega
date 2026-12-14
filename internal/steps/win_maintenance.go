package steps

import (
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
)

// Windows steps that separate inventory from repair. The inventory reads the
// registry and the package managers' own state; it never refreshes sources,
// accepts agreements or starts an installer.
func init() {
	for _, step := range []Step{
		{ID: "windows-packages", Name: "Package owners, pins and sources", Category: Check, Risk: safety.Safe, Command: winPackages,
			Description: "Programs registered twice by scope or architecture, programs two managers update, pinned or held versions, unknown versions and configured sources"},
		{ID: "windows-repair", Name: "Repair Windows component store and system files", Category: Update, Risk: safety.Dangerous, Requires: "dism", AlwaysConfirm: true, Command: winRepair,
			Description: "DISM RestoreHealth, then SFC, then a fresh check. Needs an elevated terminal. Respects servicing policy and a disabled Windows Update service, refuses while a restart is pending and keeps a copy of the CBS and DISM logs"},
	} {
		step.OS = windows
		builtin[step.ID] = true
		Register(step)
		runner.RegisterMutation(step.Command, Resource(step))
	}
}

// winPackageKey removes architecture labels and version numbers so the same
// program matches across the registry, Scoop, Chocolatey and the Store.
const winPackageKey = `
function PackageKey([string]$name) {
    $n=$name -replace '\((x64|x86|arm64|64-bit|32-bit)\)',''
    $n=$n -replace '\b[vV]?\d+(\.\d+)+\b',''
    return ($n -replace '[^\p{L}\p{Nd}]','').ToLowerInvariant()
}
`

const winPackages = winNative + winPackageKey + `
$arp=New-Object System.Collections.ArrayList
foreach ($root in @(
    @{Path='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall';Scope='machine';Arch='native'},
    @{Path='HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall';Scope='machine';Arch='x86'},
    @{Path='HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall';Scope='user';Arch='any'})) {
    if (!(Test-Path -LiteralPath $root.Path)) { continue }
    foreach ($item in (Get-ChildItem -LiteralPath $root.Path -ErrorAction SilentlyContinue)) {
        $p=Get-ItemProperty -LiteralPath $item.PSPath -ErrorAction SilentlyContinue
        if (!$p -or !$p.DisplayName -or $p.SystemComponent -eq 1 -or $p.ParentKeyName) { continue }
        [void]$arp.Add([pscustomobject]@{Ident=(PackageKey $p.DisplayName);Name=$p.DisplayName;Version=$p.DisplayVersion;Place=('{0}/{1}' -f $root.Scope,$root.Arch)})
    }
}
'== Programs registered more than once by scope or architecture'
foreach ($group in ($arp | Group-Object Ident)) {
    if (!$group.Name) { continue }
    if (@($group.Group | ForEach-Object { $_.Place } | Sort-Object -Unique).Count -lt 2) { continue }
    'Duplicate: ' + (($group.Group | ForEach-Object { '{0} {1} {2}' -f $_.Place,$_.Name,$_.Version }) -join '; ')
}
'== Unknown versions (excluded from automatic upgrades)'
foreach ($a in $arp) { if (!$a.Version) { 'Unknown version: {0} ({1})' -f $a.Name,$a.Place } }
$managed=New-Object System.Collections.ArrayList
$scoop=$env:SCOOP
if (!$scoop) { $scoop=Join-Path $env:USERPROFILE 'scoop' }
$apps=Join-Path $scoop 'apps'
if (Test-Path -LiteralPath $apps) {
    '== Scoop buckets and holds'
    Get-ChildItem -LiteralPath (Join-Path $scoop 'buckets') -Directory -ErrorAction SilentlyContinue | ForEach-Object { 'Bucket: ' + $_.Name }
    foreach ($app in (Get-ChildItem -LiteralPath $apps -Directory -ErrorAction SilentlyContinue)) {
        if ($app.Name -eq 'scoop') { continue }
        $info=Join-Path $app.FullName 'current\install.json'
        $j=$null
        try { $j=Get-Content -LiteralPath $info -Raw -ErrorAction Stop | ConvertFrom-Json } catch { 'Scoop state unreadable: {0}' -f $app.Name }
        if ($j -and $j.hold) { 'Held (Scoop): {0} {1}' -f $app.Name,$j.architecture }
        [void]$managed.Add([pscustomobject]@{Ident=(PackageKey $app.Name);Name=$app.Name;Manager='Scoop'})
    }
}
if (Get-Command choco -ErrorAction SilentlyContinue) {
    '== Chocolatey sources and pins'
    choco source list --limit-output
    choco pin list --limit-output
    $chocoRoot=$env:ChocolateyInstall
    if (!$chocoRoot) { $chocoRoot=Join-Path $env:ProgramData 'chocolatey' }
    Get-ChildItem -LiteralPath (Join-Path $chocoRoot 'lib') -Directory -ErrorAction SilentlyContinue | ForEach-Object {
        $id=$_.Name -replace '\.(install|portable)$',''
        [void]$managed.Add([pscustomobject]@{Ident=(PackageKey $id);Name=$_.Name;Manager='Chocolatey'})
    }
}
if (Get-Command winget -ErrorAction SilentlyContinue) {
    '== winget sources and pins'
    winget source list --disable-interactivity
    winget pin list --disable-interactivity
}
try {
    $store=@(Get-AppxPackage -ErrorAction Stop | Where-Object { $_.SignatureKind -eq 'Store' -and !$_.IsFramework })
    '== Microsoft Store packages for this user: {0}' -f $store.Count
    foreach ($s in $store) { [void]$managed.Add([pscustomobject]@{Ident=(PackageKey ($s.Name -split '\.')[-1]);Name=('{0} {1}' -f $s.Name,$s.Architecture);Manager='Store'}) }
} catch { 'Microsoft Store inventory unavailable' }
'== Programs with more than one owner'
$registered=@{}
foreach ($a in $arp) { if ($a.Ident -and !$registered.ContainsKey($a.Ident)) { $registered.Add($a.Ident,$a.Name) } }
foreach ($group in ($managed | Group-Object Ident)) {
    if (!$group.Name) { continue }
    $owners=@($group.Group | ForEach-Object { $_.Manager } | Sort-Object -Unique)
    $names=($group.Group | ForEach-Object { '{0} ({1})' -f $_.Name,$_.Manager }) -join ', '
    if ($owners.Count -gt 1) { 'Several owners: ' + $names }
    elseif ($registered.ContainsKey($group.Name) -and $owners[0] -ne 'Chocolatey') { 'Also registered as {0}: {1}' -f $registered[$group.Name],$names }
    elseif ($registered.ContainsKey($group.Name)) { 'Chocolatey package also visible to winget as {0}: {1}. Pin it in winget or keep one owner' -f $registered[$group.Name],$names }
}
exit 0
`

// winRepair is approved per run. It never starts or reconfigures a service
// and never restarts. Pending servicing work must finish first.
const winRepair = winNative + `
$principal=New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (!$principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    'Intervention required: open an elevated terminal and run omega steps run windows-repair'
    exit 1
}
foreach ($key in @('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending','HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired')) {
    if (Test-Path -LiteralPath $key) { 'RebootRequired=True; repair after restart'; exit 1 }
}
if (Test-Path -LiteralPath (Join-Path $env:SystemRoot 'WinSxS\pending.xml')) { 'Servicing operation pending; repair after restart'; exit 1 }
$restore=@('/Online','/Cleanup-Image','/RestoreHealth')
$servicing='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Servicing'
if (Test-Path -LiteralPath $servicing) {
    $policy=Get-ItemProperty -LiteralPath $servicing
    if ($policy.LocalSourcePath) { 'Repair source set by policy: {0}' -f $policy.LocalSourcePath; $restore+=('/Source:' + $policy.LocalSourcePath) }
    if ($policy.UseWindowsUpdate -eq 2) { 'Policy forbids repair content from Windows Update'; $restore+='/LimitAccess' }
}
$wu=Get-Service -Name wuauserv -ErrorAction SilentlyContinue
if ($wu -and [string]$wu.StartType -eq 'Disabled' -and $restore -notcontains '/LimitAccess') {
    'Windows Update service disabled by an administrator; local sources only'
    $restore+='/LimitAccess'
}
$reports=Join-Path $env:LOCALAPPDATA ('omega\reports\windows-repair-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
New-Item -ItemType Directory -Force -Path $reports | Out-Null
$dism=Join-Path $env:SystemRoot 'System32\Dism.exe'
$sfc=Join-Path $env:SystemRoot 'System32\sfc.exe'
$failed=0
& $dism @restore
$rc=$LASTEXITCODE
if ($rc -eq 3010) { 'RebootRequired=True' } elseif ($rc) { $failed=$rc; 'DISM RestoreHealth exit {0}' -f $rc }
if (!$failed) {
    & $sfc /scannow
    if ($LASTEXITCODE) { $failed=$LASTEXITCODE; 'SFC exit {0}' -f $LASTEXITCODE }
}
'== Verification'
& $dism /Online /Cleanup-Image /CheckHealth
$rc=$LASTEXITCODE
if ($rc -and $rc -ne 3010 -and !$failed) { $failed=$rc; 'DISM CheckHealth exit {0}' -f $rc }
foreach ($log in @((Join-Path $env:SystemRoot 'Logs\CBS\CBS.log'),(Join-Path $env:SystemRoot 'Logs\DISM\dism.log'))) {
    try { Copy-Item -LiteralPath $log -Destination $reports -ErrorAction Stop } catch { 'Report not copied: {0}' -f $log }
}
'Reports: ' + $reports
exit $failed
`
