package steps

import (
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func windowsStep(t *testing.T, id string) Step {
	t.Helper()
	for _, s := range For("windows") {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("missing windows step %s", id)
	return Step{}
}

// Queries never accept terms, wake a WSL distribution or delete servicing stores.
func TestWindowsCatalogueBoundaries(t *testing.T) {
	forbidden := regexp.MustCompile(`(?i)(--accept-|AcceptEula\(|wsl(\.exe)? +(-d|--distribution|--shutdown|--terminate|--manage|--unregister)|Optimize-VHD|diskpart|Remove-Item[^;\n]*(WinSxS|\\Installer)|Set-Service|Start-Service|Restart-Computer|shutdown(\.exe)? )`)
	for _, s := range For("windows") {
		if s.OS != "windows" {
			continue
		}
		if m := forbidden.FindString(s.Command); m != "" {
			t.Errorf("%s contains %q", s.ID, m)
		}
	}
}

func TestWindowsDiagnosisSeparateFromRepair(t *testing.T) {
	check := windowsStep(t, "windows-integrity")
	if check.Category != Check || strings.Contains(check.Command, "RestoreHealth") || strings.Contains(check.Command, "/scannow") {
		t.Fatal("integrity check must not repair")
	}
	repair := windowsStep(t, "windows-repair")
	if repair.Category == Check || !repair.AlwaysConfirm || Resource(repair) == "" {
		t.Fatal("repair must be an approved, serialized change")
	}
	for _, want := range []string{"WindowsBuiltInRole]::Administrator", "RebootPending", "pending.xml", `Policies\Servicing`, "/LimitAccess", "StartType", "/RestoreHealth", "/scannow", "/CheckHealth", "CBS.log", "exit $failed"} {
		if !strings.Contains(repair.Command, want) {
			t.Errorf("windows-repair lacks %s", want)
		}
	}
	// WindowsIdentity is unavailable off Windows; pwsh on Linux/macOS throws
	// before the New-Object stub can run. Catalogue checks above still cover
	// the elevated-guard strings on every OS.
	if runtime.GOOS == "windows" {
		runPowerShellFixture(t, `function New-Object { $o=[pscustomobject]@{}; $o | Add-Member ScriptMethod IsInRole { $false }; return $o }; `+winRepair, 1, "Intervention required")
	}
}

func TestWindowsPackageOwnership(t *testing.T) {
	s := windowsStep(t, "windows-packages")
	if s.Category != Check || Resource(s) != "" {
		t.Fatal("inventory must stay read-only")
	}
	for _, bad := range []string{"winget upgrade", "winget install", "choco upgrade", "scoop update", "source update", "source reset", "--include-unknown"} {
		if strings.Contains(s.Command, bad) {
			t.Errorf("windows-packages runs %q", bad)
		}
	}
	runPowerShellFixture(t, winPackageKey+`PackageKey '7-Zip 23.01 (x64)'; PackageKey '7zip'; PackageKey 'Google Chrome'`, 0, "7zip\n7zip\ngooglechrome")
}

func TestWindowsWSLStatusReadOnly(t *testing.T) {
	s := windowsStep(t, "wsl-status")
	if s.Category != Check || !strings.Contains(s.Command, "WSL_UTF8") || !strings.Contains(s.Command, "--list --verbose") {
		t.Fatal(s.Command)
	}
	if u := windowsStep(t, "wsl"); u.Category != Update || strings.Contains(u.Command, "--exec") {
		t.Fatal("wsl update must stay outside distributions")
	}
}
