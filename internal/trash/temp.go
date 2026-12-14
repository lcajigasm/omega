package trash

// WindowsTemp reports partial progress even when files are locked. Never
// recurse through junctions or other reparse points.
const WindowsTemp = `$ErrorActionPreference='Stop'
$counts=@{removed=0;blocked=0;failed=0}
function Clear-OmegaTempEntry($entry) {
 try {
  if ($entry.Attributes -band [IO.FileAttributes]::ReparsePoint) { $entry.Delete() }
  else {
   if ($entry.PSIsContainer) {
    foreach ($child in @(Get-ChildItem -LiteralPath $entry.FullName -Force)) { Clear-OmegaTempEntry $child }
    $entry.Delete($false)
   } else { Remove-Item -LiteralPath $entry.FullName -Force }
  }
  $counts.removed++
 } catch {
  $cause=$_.Exception.GetBaseException()
  if (($cause.HResult -band 65535) -in 32,33) { $counts.blocked++ } else { $counts.failed++ }
 }
}
if (!$env:TEMP) { throw 'TEMP is unset' }
$dir=Get-Item -LiteralPath $env:TEMP -Force
if (!$dir.PSIsContainer -or !$dir.Parent -or ($dir.Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw 'Unsafe TEMP directory' }
foreach ($entry in @(Get-ChildItem -LiteralPath $dir.FullName -Force)) { Clear-OmegaTempEntry $entry }
'removed={0} blocked={1} failed={2}' -f $counts.removed,$counts.blocked,$counts.failed
if ($counts.failed -or $counts.blocked) { exit 1 }`
