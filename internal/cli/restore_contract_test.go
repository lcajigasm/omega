package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/quarantine"
)

func TestRestoreUsageBeforeJournal(t *testing.T) {
	isolateConfig(t)
	writeFile(t, quarantine.DefaultPath(), "{")
	for _, args := range [][]string{{"restore", "--all", "--expired"}, {"restore", "--json", "--all"}, {"restore", "--id", "x", "a"}, {"restore", "a", "b"}, {"restore", "--expired"}, {"restore", "--id="}, {"purge", "extra"}} {
		out, err := execRoot(t, args...)
		if usageCode(err) != 64 || !strings.Contains(err.Error(), "omega "+args[0]+" --help") || out != "" {
			t.Errorf("%v: %q, %v", args, out, err)
		}
	}
}

func TestRestoreGenerationsAndJSON(t *testing.T) {
	isolateConfig(t)
	out, err := execRoot(t, "restore", "--json")
	if err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty: %s %v", out, err)
	}
	j, err := quarantine.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	original := filepath.Join(dir, "original with spaces")
	for _, id := range []string{"older", "newer"} {
		moved := filepath.Join(dir, id)
		writeFile(t, moved, id)
		if err = j.Add(quarantine.Entry{ID: id, Original: original, Moved: moved, MovedAt: time.Now(), Size: 5, Category: "a\"b\x1b[31m\u202e"}); err != nil {
			t.Fatal(err)
		}
	}
	out, err = execRoot(t, "restore")
	for _, id := range []string{"older", "newer"} {
		if err != nil || !strings.Contains(out, "omega restore --id "+id) {
			t.Fatalf("%v %s", err, out)
		}
	}
	out, err = execRoot(t, "restore", "--json")
	var rows []restoreEntry
	if err != nil || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != 2 || rows[0].ExpiresAt == "" || strings.ContainsAny(rows[0].Category, "\x1b\u202e") {
		t.Fatalf("full: %v %s", err, out)
	}
	if _, err = execRoot(t, "restore", "--id", "older"); err != nil {
		t.Fatal(err)
	}
	if _, err = execRoot(t, "restore", "--all"); err == nil {
		t.Fatal("overwriting a restored file should fail")
	}
	data, err := os.ReadFile(original)
	if err != nil || string(data) != "older" {
		t.Fatalf("%q %v", data, err)
	}
	out, err = execRoot(t, "restore", "--json")
	if err != nil || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != 1 || rows[0].ID != "newer" {
		t.Fatalf("partial: %v %s", err, out)
	}
}

func TestPurgeRequiresApprovalAndUsesPreview(t *testing.T) {
	dir := t.TempDir()
	j, err := quarantine.Open(filepath.Join(dir, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	add := func(id string) {
		path := filepath.Join(dir, id)
		writeFile(t, path, "old")
		if err := j.Add(quarantine.Entry{ID: id, Moved: path, Original: path + ".original", Size: 3, MovedAt: time.Now().Add(-40 * 24 * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	add("first")
	var buf bytes.Buffer
	if err := purgeExpired(&buf, j, false, true, false, nil); err != nil || !strings.Contains(buf.String(), "first") || !strings.Contains(buf.String(), "3 bytes") {
		t.Fatalf("preview: %s %v", buf.String(), err)
	}
	if err := purgeExpired(io.Discard, j, false, false, false, nil); err == nil {
		t.Fatal("no approval")
	}
	if err := purgeExpired(io.Discard, j, false, false, true, func(string) bool { return false }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "first")); err != nil {
		t.Fatal(err)
	}
	if err := purgeExpired(io.Discard, j, false, false, true, func(string) bool { add("later"); return true }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "first")); !os.IsNotExist(err) {
		t.Fatal("first was not purged")
	}
	if _, err := os.Stat(filepath.Join(dir, "later")); err != nil {
		t.Fatal(err)
	}
	if err := purgeExpired(io.Discard, j, true, false, false, nil); err != nil || len(j.Entries()) != 0 {
		t.Fatal("explicit batch approval failed", err)
	}
}

func TestStructuredStringsKeepBoundaries(t *testing.T) {
	var buf bytes.Buffer
	v := []any{"-----BEGIN PRIVATE KEY-----", "quoted \" and \n", "-----END PRIVATE KEY-----", uint64(1<<63 + 1), "token=example"}
	if err := writeJSON(&buf, v); err != nil {
		t.Fatal(err)
	}
	var out []json.RawMessage
	if json.Unmarshal(buf.Bytes(), &out) != nil || len(out) != len(v) || string(out[3]) != fmt.Sprint(v[3]) || strings.Contains(buf.String(), "example") {
		t.Fatal(buf.String())
	}
}

func TestRootHelpFitsTerminal(t *testing.T) {
	old := i18n.OS
	defer func() { i18n.OS = old; i18n.Init("en") }()
	for _, system := range []string{"darwin", "linux", "windows"} {
		i18n.OS = system
		for _, lang := range i18n.Supported {
			i18n.Init(lang)
			root := testRoot()
			var buf bytes.Buffer
			root.SetOut(&buf)
			if err := root.Help(); err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(buf.String(), "\n") {
				if ansi.StringWidth(line) > 80 {
					t.Errorf("%s/%s too wide: %s", system, lang, line)
				}
			}
		}
	}
}

func TestPurgeJSONAuditAndApproval(t *testing.T) {
	isolateConfig(t)
	j, err := quarantine.OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "copy")
	writeFile(t, moved, "abc")
	if err := j.Add(quarantine.Entry{ID: "old", Original: moved + ".original", Moved: moved, Size: 3, MovedAt: time.Now().Add(-40 * 24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, quarantine.DefaultAuditPath(), "broken")
	for _, yes := range []bool{false, true} {
		args := []string{"purge", "--json"}
		if yes {
			args = append(args, "--yes")
		}
		out, err := execRoot(t, args...)
		var result struct {
			DryRun     bool   `json:"dry_run"`
			AuditError string `json:"audit_error"`
			Entries    []struct{ Deleted bool }
		}
		if err != nil || json.Unmarshal([]byte(out), &result) != nil || result.DryRun == yes || result.AuditError == "" || len(result.Entries) != 1 || result.Entries[0].Deleted != yes {
			t.Fatalf("%v %v %s", args, err, out)
		}
		if _, err := os.Stat(moved); os.IsNotExist(err) != yes {
			t.Fatalf("file state %v, yes=%v", err, yes)
		}
	}
}
