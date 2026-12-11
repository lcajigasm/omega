package quarantine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenAuditLogCreate(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "audit.log")
	l, err := OpenAuditLog(p)
	if err != nil {
		t.Fatal(err)
	}
	if l.Path() != p {
		t.Errorf("path = %q, want %q", l.Path(), p)
	}
	if l.LastSeq() != 0 {
		t.Errorf("initial seq = %d, want 0", l.LastSeq())
	}
	if _, err := os.Stat(p); os.IsNotExist(err) {
		t.Error("log file not created")
	}
}

func TestAppendChain(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "audit.log")
	l, err := OpenAuditLog(p)
	if err != nil {
		t.Fatal(err)
	}
	e1, err := l.Append("quarantine_move", "/tmp/test1", "clean", "test")
	if err != nil {
		t.Fatal(err)
	}
	if e1.Seq != 1 {
		t.Errorf("seq = %d, want 1", e1.Seq)
	}
	if e1.PrevSeq != 0 {
		t.Errorf("prev_seq = %d, want 0", e1.PrevSeq)
	}
	if e1.Action != "quarantine_move" {
		t.Errorf("action = %q, want %q", e1.Action, "quarantine_move")
	}
	e2, err := l.Append("quarantine_restore", "/tmp/test1", "clean", "")
	if err != nil {
		t.Fatal(err)
	}
	if e2.Seq != 2 {
		t.Errorf("seq = %d, want 2", e2.Seq)
	}
	if e2.PrevSeq != 1 {
		t.Errorf("prev_seq = %d, want 1", e2.PrevSeq)
	}
	if e2.Action != "quarantine_restore" {
		t.Errorf("action = %q, want %q", e2.Action, "quarantine_restore")
	}
}

func TestVerify(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "audit.log")
	l, err := OpenAuditLog(p)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = l.Append("quarantine_move", "/tmp/a", "clean", "")
	_, _ = l.Append("quarantine_delete", "/tmp/b", "clean", "")
	if err := l.Verify(); err != nil {
		t.Errorf("verify: %v", err)
	}
}

func TestTamperDetect(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "audit.log")
	l, err := OpenAuditLog(p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = l.Append("quarantine_move", "/tmp/a", "clean", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = l.Append("quarantine_restore", "/tmp/a", "clean", "")
	if err != nil {
		t.Fatal(err)
	}
	// Tamper: overwrite the file, keeping the sentinel and entry 2, but
	// changing entry 1's digest so the chain breaks.
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	lines := splitLines(string(data))
	if len(lines) < 3 {
		t.Fatal("expected at least 3 lines (sentinel + 2 entries)")
	}
	// The file layout is: line[0]=sentinel, line[1]=entry1, line[2]=entry2.
	// Corrupt entry1 by replacing its digest value with zeros.
	raw := lines[1]
	const key = `"digest":"`
	idx := strings.Index(raw, key)
	if idx == -1 {
		t.Fatal("no digest field")
	}
	valStart := idx + len(key)
	valEnd := strings.Index(raw[valStart:], `"`)
	if valEnd == -1 {
		t.Fatal("no closing quote")
	}
	valEnd += valStart
	lines[1] = raw[:valStart] + strings.Repeat("0", 64) + raw[valEnd:]
	// Rewrite the file.
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range lines {
		f.WriteString(line)
		f.WriteString("\n")
	}
	f.Close()
	// Open fails closed on a broken chain.
	if _, err := OpenAuditLog(p); err == nil {
		t.Error("expected integrity error after tampering")
	}
}

func TestReopenPreservesSeq(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "audit.log")
	l, err := OpenAuditLog(p)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = l.Append("quarantine_move", "/tmp/a", "clean", "")
	_, _ = l.Append("quarantine_restore", "/tmp/a", "clean", "")
	// Reopen should preserve seq.
	l2, err := OpenAuditLog(p)
	if err != nil {
		t.Fatal(err)
	}
	if l2.LastSeq() != 2 {
		t.Errorf("seq after reopen = %d, want 2", l2.LastSeq())
	}
	// Next append should be 3.
	e, err := l2.Append("quarantine_delete", "/tmp/a", "clean", "")
	if err != nil {
		t.Fatal(err)
	}
	if e.Seq != 3 {
		t.Errorf("seq = %d, want 3", e.Seq)
	}
}

func TestDefaultAuditPath(t *testing.T) {
	p := DefaultAuditPath()
	if p == "" {
		t.Error("DefaultAuditPath returned empty")
	}
}

func TestEntries(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "audit.log")
	l, err := OpenAuditLog(p)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = l.Append("quarantine_move", "/tmp/a", "clean", "")
	_, _ = l.Append("quarantine_restore", "/tmp/a", "clean", "")
	entries := l.Entries()
	if len(entries) != 2 {
		t.Errorf("got %d entries, want 2", len(entries))
	}
	if entries[0].Seq != 1 || entries[1].Seq != 2 {
		t.Errorf("seqs = %d, %d, want 1, 2", entries[0].Seq, entries[1].Seq)
	}
}

func splitLines(s string) []string {
	var lines []string
	var current []rune
	inQuote := false
	for _, r := range s {
		if r == '"' {
			inQuote = !inQuote
		}
		if r == '\n' && !inQuote {
			lines = append(lines, string(current))
			current = nil
			continue
		}
		current = append(current, r)
	}
	if len(current) > 0 {
		lines = append(lines, string(current))
	}
	return lines
}
