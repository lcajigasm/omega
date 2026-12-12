package macos

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Magnet: left half": "magnet-left-half",
		"toggleLauncher":    "togglelauncher",
		"show_window":       "show-window",
		"":                  "",
		"---":               "",
	} {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}

// Every hardcoded shortcut string in systemHotkeys and knownAppHotkeys must
// parse; mustCombo logs and returns empty on failure (never panics).
func TestBuiltinHotkeyCombosParse(t *testing.T) {
	var combos []string
	for _, s := range systemHotkeys {
		combos = append(combos, s.combo)
	}
	for _, k := range knownAppHotkeys {
		combos = append(combos, k.combo)
	}
	for _, s := range combos {
		want, err := ParseCombo(s)
		if err != nil {
			t.Errorf("ParseCombo(%q): %v", s, err)
			continue
		}
		if got := mustCombo(s); got != want {
			t.Errorf("mustCombo(%q) = %+v, want %+v", s, got, want)
		}
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	got := mustCombo("hyper+q")
	w.Close()
	os.Stderr = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	if got != (Combo{}) {
		t.Errorf("invalid combo: got %+v, want zero Combo", got)
	}
	if buf.Len() == 0 {
		t.Error("invalid combo should log to stderr")
	}
}
