package safety

import "testing"

// Third review, Windows: network commands that change state, a UNC path
// (listing one signs in to the host with the NTLM hash), and Get- cmdlets
// outside the known readers.
func TestReview4Windows(t *testing.T) {
	for _, cmd := range []string{
		`ipconfig /release`,
		`ipconfig /flushdns`,
		`net use * /delete`,
		`net use Z: \\host\share`,
		`net start spooler`,
		`net stop spooler`,
		`dir \\host\share`,
		`Get-ChildItem \\10.0.0.5\c$`,
		`Get-Credential`,
		`Get-Secret -Name x`,
		`Get-AzAccessToken`,
		`Get-WindowsUpdate -Install`,
		`ConvertFrom-SecureString $s -AsPlainText`,
	} {
		if r := Classify(cmd); r == Safe || r == Normal {
			t.Errorf("%q is %s", cmd, r)
		}
	}
	for _, cmd := range []string{
		`ipconfig`, `ipconfig /all`, `net use`, `net start`,
		`Get-ChildItem C:\Users\ana\Downloads`, `Get-Process | Sort-Object CPU`, `Get-CimInstance Win32_OperatingSystem`,
	} {
		if r := Classify(cmd); r != Safe {
			t.Errorf("%q is %s, want read-only", cmd, r)
		}
	}
}

// A pattern in quotes is not a subshell with an assignment: a grep for
// "pre_sudo = true" before a sudo step is not an environment change.
