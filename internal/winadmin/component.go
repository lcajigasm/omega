package winadmin

const ComponentCleanup = "Dism.exe /Online /Cleanup-Image /StartComponentCleanup"

// Never pass user arguments, a shell command or the omega executable to runas.
// The fixed DISM operation is the only supported elevation request.
const ElevatedCleanup = `
$ErrorActionPreference='Stop'
if (![Environment]::UserInteractive -or $env:SSH_CONNECTION -or $env:SESSIONNAME -like 'RDP*' -or $PSSenderInfo -or [Diagnostics.Process]::GetCurrentProcess().SessionId -eq 0) {
    throw 'Interactive local desktop required for elevation'
}
$system=[Environment]::SystemDirectory
try {
    $child=Start-Process -FilePath (Join-Path $system 'Dism.exe') -WorkingDirectory $system -ArgumentList '/Online','/Cleanup-Image','/StartComponentCleanup' -Verb RunAs -Wait -PassThru
} catch {
    throw "UAC cancelled or elevation unavailable: $_"
}
if ($child.ExitCode -eq 3010) { 'RebootRequired=True' }
exit $child.ExitCode
`
