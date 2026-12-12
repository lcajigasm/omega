package display

import (
	"strings"
	"testing"
)

func TestSafeTextHostileFilename(t *testing.T) {
	hostile := "/tmp/\x1b[31mfake\x1b[0m\nreal"
	got := SafePath(hostile)
	if strings.Contains(got, "\x1b") {
		t.Fatalf("ANSI left in %q", got)
	}
	if strings.Contains(got, "\n") {
		t.Fatalf("newline left in %q", got)
	}
}

func TestSafeTextOSCAndBidi(t *testing.T) {
	in := "ok\x1b]8;;https://evil\x07?\x1b\\x202eelba"
	got := SafeText(in)
	if strings.Contains(got, "\x1b") {
		t.Fatalf("escape left in %q", got)
	}
	if strings.ContainsRune(got, '\u202e') {
		t.Fatal("bidi override left")
	}
	if !strings.HasPrefix(got, "ok") {
		t.Fatalf("got %q", got)
	}
}

func TestSafeTextPreservesPlain(t *testing.T) {
	plain := "~/Library/Caches/Claude Code/2025-12"
	if SafePath(plain) != plain {
		t.Fatalf("mutated %q", plain)
	}
}
