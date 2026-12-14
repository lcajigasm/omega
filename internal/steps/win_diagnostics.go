package steps

import "github.com/lcajigasm/omega/internal/safety"

func init() {
	for _, step := range []Step{
		{ID: "wsl-status", Name: "WSL distributions and virtual disks", Requires: "wsl", Command: winWSLStatus},
		{ID: "windows-storage", Name: "Windows maintenance storage", Requires: "dism", Command: winStorage},
		{ID: "windows-integrity", Name: "Verify component store and protected files", Requires: "sfc", Command: winIntegrity},
	} {
		step.OS, step.Category, step.Risk = windows, Check, safety.Safe
		builtin[step.ID] = true
		Register(step)
	}
}

// wsl.exe writes UTF-16 unless WSL_UTF8 is set. --list never starts a
// distribution; nothing here enters, stops or compacts one.
const winWSLStatus = winNative + `
$env:WSL_UTF8='1'
wsl.exe --version
wsl.exe --list --verbose
` + winStatus + `
Get-ChildItem 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Lxss' | ForEach-Object {
    $d=Get-ItemProperty -LiteralPath $_.PSPath
    if ($d.DistributionName -and $d.Version -eq 2) {
        $leaf='ext4.vhdx'
        if ($d.VhdFileName) { $leaf=$d.VhdFileName }
        if ($d.BasePath -match '^[A-Za-z]:\\' -and $leaf -match '^[^\\/:]+\.vhdx$') {
            $disk=Get-Item -LiteralPath (Join-Path $d.BasePath $leaf) -Force -ErrorAction SilentlyContinue
            if ($disk) { '{0} VHDX bytes={1}' -f $d.DistributionName,$disk.Length; return }
        }
        '{0} VHDX size unavailable' -f $d.DistributionName
    }
}
`

const winStorage = winNative + `
function MeasureLocal($path) {
    $total=0L
    foreach ($item in (Get-ChildItem -LiteralPath $path -Force -ErrorAction Stop)) {
        if ($item.Attributes -band 0x541400) { continue }
        if ($item.PSIsContainer) { $total+=MeasureLocal $item.FullName }
        else { $total+=$item.Length }
    }
    return $total
}
foreach ($path in @("$env:ProgramData\Microsoft\Windows\WER","$env:LOCALAPPDATA\CrashDumps","$env:SystemRoot\Minidump","$env:SystemRoot\MEMORY.DMP")) {
    try {
        if ($path -notmatch '^[A-Za-z]:\\') { throw 'remote' }
        $root=Get-Item -LiteralPath $path -Force
        if ($root.Attributes -band 0x541400) { throw 'offline or linked' }
        $bytes=$root.Length
        if ($root.PSIsContainer) { $bytes=MeasureLocal $path }
        "$path logical bytes=$bytes"
    } catch { "$path unavailable" }
}
if (Get-Command Get-DeliveryOptimizationPerfSnap -ErrorAction SilentlyContinue) {
    Get-DeliveryOptimizationPerfSnap | Format-List *Cache* | Out-String
}
Dism.exe /Online /Cleanup-Image /AnalyzeComponentStore
` + winStatus

const winIntegrity = winNative + `
foreach ($key in @('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending','HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired')) {
    if (Test-Path $key) { throw 'RebootRequired=True; verify after restart' }
}
"Reports: $env:SystemRoot\Logs\DISM\dism.log and $env:SystemRoot\Logs\CBS\CBS.log"
Dism.exe /Online /Cleanup-Image /CheckHealth
` + winStatus + "sfc.exe /verifyonly; " + winStatus
