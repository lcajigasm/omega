package safety

import "testing"

func FuzzClassify(f *testing.F) {
	for _, c := range UnixCorpus() {
		f.Add(c.Cmd)
	}
	f.Fuzz(func(t *testing.T, cmd string) {
		if len(cmd) > 4096 {
			t.Skip("truncate edge")
		}
		_ = Classify(cmd)
	})
}

func FuzzClassifyPowerShell(f *testing.F) {
	for _, c := range PowerShellCorpus() {
		f.Add(c.Cmd)
	}
	f.Fuzz(func(t *testing.T, cmd string) {
		if len(cmd) > 4096 {
			t.Skip("truncate edge")
		}
		got := Classify(cmd)
		switch got {
		case Safe, Normal, Dangerous, Blocked:
		default:
			t.Fatalf("invalid risk %v for %q", got, cmd)
		}
	})
}

func TestCorpusRegression(t *testing.T) {
	for _, c := range UnixCorpus() {
		if got := Classify(c.Cmd); got != c.Want {
			t.Errorf("unix %q: got %v want %v", c.Cmd, got, c.Want)
		}
	}
	for _, c := range PowerShellCorpus() {
		if got := Classify(c.Cmd); got != c.Want {
			t.Errorf("ps %q: got %v want %v", c.Cmd, got, c.Want)
		}
	}
}
