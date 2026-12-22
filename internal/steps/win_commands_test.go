package steps

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func runPowerShellFixture(t *testing.T, script string, code int, want ...string) {
	t.Helper()
	shell, err := exec.LookPath("pwsh")
	if err != nil {
		shell, err = exec.LookPath("powershell")
		if err != nil {
			t.Skip("requires PowerShell")
		}
	}
	cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", script)
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code {
		t.Fatalf("expected %d, got %v: %s", code, err, out)
	}
	for _, part := range want {
		if !strings.Contains(strings.ReplaceAll(string(out), "\r\n", "\n"), part) {
			t.Errorf("missing %q in %s", part, out)
		}
	}
}

func TestWindowsConsent(t *testing.T) {
	for _, cmd := range []string{winWingetCheck, winWingetUpgrade, winUpdates, winUpdatesInstall} {
		for _, bad := range []string{"--accept-", "AcceptEula(", "--include-unknown", "--include-pinned", "--force"} {
			if strings.Contains(cmd, bad) {
				t.Fatal(bad)
			}
		}
	}
	runPowerShellFixture(t, `function winget { $global:LASTEXITCODE=17 }; `+winWingetUpgrade, 17, "Intervention required")
}

func TestWindowsScoopFailFast(t *testing.T) {
	for _, cmd := range []string{winScoopUpdate, winScoopCleanup} {
		runPowerShellFixture(t, `$called=0; function scoop { if ($global:called++) { exit 99 }; $global:LASTEXITCODE=37 }; `+cmd, 37)
	}
}

func TestWindowsPartialDownload(t *testing.T) {
	const fixture = `
$ErrorActionPreference='Stop'
function Identity($u) { 'UpdateID={0} Revision=7' -f $u.ID }
function New-Object { return ,([Collections.ArrayList]::new()) }
$selected=[Collections.ArrayList]::new()
foreach ($id in 'A','B','C') { [void]$selected.Add(([pscustomobject]@{IsDownloaded=$id -ne 'B';ID=$id})) }
$s=[pscustomobject]@{Updates=$null;ResultCode=2;RebootRequired=$true}
$s | Add-Member ScriptMethod CreateUpdateDownloader { return $this }
$s | Add-Member ScriptMethod CreateUpdateInstaller { return $this }
$s | Add-Member ScriptMethod Download { return $this }
$s | Add-Member ScriptMethod Install { return $this }
$s | Add-Member ScriptMethod GetUpdateResult {
 param($i)
 if ($this.Updates.Item($i).ID -eq 'B') { return @{ResultCode=4;HResult=-5} }
 return @{ResultCode=2;HResult=0;RebootRequired=$true}
}
`
	runPowerShellFixture(t, fixture+winApplyUpdates, 1, "Installed=2 Failed=1", "HRESULT=-5", "RebootRequired=True", "Install UpdateID=C Revision=7")
}

func TestWindowsPowerShellSyntax(t *testing.T) {
	var script strings.Builder
	for _, s := range For("windows") {
		if s.OS == "windows" {
			script.WriteString("[void][scriptblock]::Create('" + strings.ReplaceAll(s.Command, "'", "''") + "')\n")
		}
	}
	runPowerShellFixture(t, "$ErrorActionPreference='Stop'\n"+script.String(), 0)
}

func TestWindowsUpdatePolicy(t *testing.T) {
	const fixture = `
$s=[pscustomobject]@{}
$s | Add-Member ScriptMethod CreateUpdateSearcher { return $this }
$s | Add-Member ScriptMethod Search {
 return @{ResultCode=2; Updates=@(@{
 Title='Security';EulaText='Review terms';EulaAccepted=$false;Type=1
 AutoSelectOnWebSites=$true;Categories=@(@{CategoryID='0fa1201d-4330-4fa8-8ae9-b877473b6441'})
 Identity=@{UpdateID='abc';RevisionNumber=5};KBArticleIDs=@('12345')
 })}
}
function New-Object {
 param($ComObject)
 if ($ComObject -eq 'Microsoft.Update.Session') {return $s}
 if ($ComObject -eq 'Microsoft.Update.SystemInfo') {return @{RebootRequired=$false}}
 if ($ComObject -eq 'Microsoft.Update.UpdateColl') {return ,([Collections.ArrayList]::new())}
 exit 98
}
`
	runPowerShellFixture(t, fixture+`function Test-Path { return $false }; `+winUpdatesInstall, 1, "security UpdateID=abc Revision=5 KB=12345", "License pending: Review terms", "Intervention required")
	runPowerShellFixture(t, fixture+`function Test-Path { return $args[0] -like '*Policies*' }; `+winUpdatesInstall, 1, "Managed updates")
	runPowerShellFixture(t, fixture+`function Test-Path { return $true }; function Get-ItemProperty { [pscustomobject]@{PauseUpdatesEndTime='2099-01-01T00:00:00Z'} }; `+winUpdatesInstall, 1, "Updates paused")
}

func TestWindowsWingetMissingOrReboot(t *testing.T) {
	runPowerShellFixture(t, `function Get-Command { return $null }; `+winWingetCheck, 1, "install App Installer")
	// Unix truncates the process exit status to eight bits.
	code := 3010
	if runtime.GOOS != "windows" {
		code &= 255
	}
	runPowerShellFixture(t, `function winget { $global:LASTEXITCODE=3010 }; `+winWingetCheck, code, "RebootRequired=True")
}
