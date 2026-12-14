package steps

// The runner has no stdin. Agreements must be reviewed in the native UI.
const (
	winNative        = "$ErrorActionPreference='Stop'; $PSNativeCommandUseErrorActionPreference=$false; "
	winStatus        = `$ok=$?; $rc=$LASTEXITCODE; if ($rc -eq 3010) { 'RebootRequired=True' }; if ($rc) { exit $rc }; if (!$ok) { exit 1 }; `
	winWinget        = winNative + `if (!(Get-Command winget -ErrorAction SilentlyContinue)) { throw 'Intervention required: install App Installer' }; `
	winWingetResult  = `$rc=$LASTEXITCODE; if ($rc -eq 3010) { 'RebootRequired=True' } elseif ($rc) { 'Intervention required: review sources with winget source list and agreements with winget show --id <ID> --source <source> in a terminal' }; exit $rc`
	winWingetCheck   = winWinget + "winget upgrade --disable-interactivity; " + winWingetResult
	winWingetUpgrade = winWinget + "winget source list --disable-interactivity; " + winWingetResultCheck +
		"winget upgrade --all --silent --disable-interactivity; " + winWingetResult
	winWingetResultCheck = "if ($LASTEXITCODE) { " + winWingetResult + " }; "
	winScoopUpdate       = winNative + "scoop update; " + winStatus + "scoop update *; " + winStatus
	winScoopCleanup      = winNative + "scoop cleanup *; " + winStatus + "scoop cache rm *; " + winStatus
)

const winSearch = `
$ErrorActionPreference='Stop'
$s=New-Object -ComObject Microsoft.Update.Session
$searcher=$s.CreateUpdateSearcher()
$r=$searcher.Search('IsInstalled=0 and IsHidden=0')
if ($r.ResultCode -ne 2) { throw ('Incomplete Windows Update search: {0}' -f ($r.ResultCode)) }
function DescribeUpdate($u) {
    $kind='other'
    if ($u.Type -eq 2) { $kind='driver' }
    elseif ($u.Title -match 'Preview|Preliminar|Vorschau|Aperçu|Anteprima') { $kind='preview' }
    elseif ($u.BrowseOnly -or !$u.AutoSelectOnWebSites) { $kind='optional' }
    elseif ($u.Categories | Where-Object { $_.CategoryID -eq '0fa1201d-4330-4fa8-8ae9-b877473b6441' }) { $kind='security' }
    return $kind
}
function Identity($u) {
    ('UpdateID={0} Revision={1} KB={2}' -f ($u.Identity.UpdateID),($u.Identity.RevisionNumber),($u.KBArticleIDs -join ','))
}
('{0} update(s) pending' -f ($r.Updates.Count))
foreach ($u in $r.Updates) {
    ('{0} {1} {2}' -f (DescribeUpdate $u),(Identity $u),($u.Title))
    if (!$u.EulaAccepted) { ('License pending: {0}' -f ($u.EulaText)) }
}
`

const winUpdates = winSearch + `
$n=[Math]::Min(50,$searcher.GetTotalHistoryCount())
if ($n) {
    $searcher.QueryHistory(0,$n) | ForEach-Object {
        ('History {0} {1} UpdateID={2} Revision={3} ResultCode={4} HRESULT={5}' -f ($_.Date),($_.Title),($_.UpdateIdentity.UpdateID),($_.UpdateIdentity.RevisionNumber),($_.ResultCode),($_.HResult))
    }
}
'RebootRequired={0}' -f (New-Object -ComObject Microsoft.Update.SystemInfo).RebootRequired
$wuPolicy='HKLM:\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate'
if (Test-Path $wuPolicy) {
    $p=Get-ItemProperty $wuPolicy
    if ($p.WUServer) { 'Managed by WSUS: {0}' -f $p.WUServer }
    foreach ($n in @('DeferFeatureUpdatesPeriodInDays','DeferQualityUpdatesPeriodInDays','TargetReleaseVersionInfo','ExcludeWUDriversInQualityUpdate')) {
        if ($null -ne $p.$n) { 'Policy {0}={1}' -f $n,($p.$n) }
    }
}
$ux='HKLM:\SOFTWARE\Microsoft\WindowsUpdate\UX\Settings'
if (Test-Path $ux) {
    $settings=Get-ItemProperty $ux
    if ($null -ne $settings.ActiveHoursStart) { 'Active hours {0}:00-{1}:00; omega never restarts' -f ($settings.ActiveHoursStart),($settings.ActiveHoursEnd) }
    foreach ($q in $settings.PSObject.Properties) { if ($q.Name -like 'Pause*EndTime' -and $q.Value) { '{0}={1}' -f $q.Name,$q.Value } }
}
`

const winUpdatesInstall = winSearch + `
if (!$r.Updates.Count) { exit 0 }
if ((New-Object -ComObject Microsoft.Update.SystemInfo).RebootRequired) { throw 'RebootRequired=True; check again after restart' }
$ux='HKLM:\SOFTWARE\Microsoft\WindowsUpdate\UX\Settings'
if (Test-Path $ux) {
    $settings=Get-ItemProperty $ux
    foreach ($p in $settings.PSObject.Properties) {
        if ($p.Name -like 'Pause*EndTime' -and $p.Value -and [datetimeoffset]::Parse($p.Value) -gt [datetimeoffset]::Now) { throw 'Updates paused' }
    }
}
foreach ($key in @('HKLM:\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate','HKLM:\SOFTWARE\Microsoft\PolicyManager\current\device\Update')) {
    if (Test-Path $key) { throw 'Managed updates: use Windows Update or contact your administrator' }
}
$selected=New-Object -ComObject Microsoft.Update.UpdateColl
foreach ($u in $r.Updates) {
    if ((DescribeUpdate $u) -ne 'security') { continue }
    if (!$u.EulaAccepted -or $u.InstallationBehavior.CanRequestUserInput) { throw 'Intervention required: review the license and install in Windows Update' }
    [void]$selected.Add($u)
}
if (!$selected.Count) { 'No eligible automatic security updates'; exit 0 }
` + winApplyUpdates

// Keep the two collection indices independent. A failed download never
// disappears from the final status when the remaining installations succeed.
const winApplyUpdates = `
$failed=0
$success=0
$ready=New-Object -ComObject Microsoft.Update.UpdateColl
$dl=$s.CreateUpdateDownloader()
$dl.Updates=$selected
$d=$dl.Download()
for ($i=0; $i -lt $selected.Count; $i++) {
    $u=$selected.Item($i)
    $v=$d.GetUpdateResult($i)
    ('Download {0} ResultCode={1} HRESULT={2}' -f (Identity $u),($v.ResultCode),($v.HResult))
    if ($v.ResultCode -eq 2 -and $u.IsDownloaded) { [void]$ready.Add($u) } else { $failed++ }
}
if ($ready.Count) {
    $installer=$s.CreateUpdateInstaller()
    $installer.Updates=$ready
    $res=$installer.Install()
    for ($i=0; $i -lt $ready.Count; $i++) {
        $u=$ready.Item($i)
        $v=$res.GetUpdateResult($i)
        ('Install {0} ResultCode={1} HRESULT={2} RebootRequired={3}' -f (Identity $u),($v.ResultCode),($v.HResult),($v.RebootRequired))
        if ($v.ResultCode -eq 2) { $success++ } else { $failed++ }
    }
    ('RebootRequired={0}' -f ($res.RebootRequired))
}
"Installed=$success Failed=$failed"
if ($failed -or $d.ResultCode -ne 2 -or ($ready.Count -and $res.ResultCode -ne 2)) { exit 1 }
exit 0
`
