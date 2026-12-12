package aiagents

import "testing"

func TestSharedSkipsMachineDaemons(t *testing.T) {
	cases := []struct {
		name, cmd string
		want      bool
	}{
		{"git", "git fsmonitor--daemon", true},
		{"mutagen", "mutagen daemon start", true},
		{"ssh-agent", "/usr/bin/ssh-agent -l", true},
		{"ollama", "ollama serve", true},
		{"git", "git status", false},
		{"node", "node server.js", false},
	}
	for _, c := range cases {
		p := Proc{Command: c.cmd, Path: c.name}
		if got := shared(p); got != c.want {
			t.Errorf("shared(%q %q) = %v, want %v", c.name, c.cmd, got, c.want)
		}
	}
}
