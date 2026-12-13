package plan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFromPathsEvidenceUsesSizeAndModTime(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-15 * 24 * time.Hour)
	if err := os.Chtimes(file, past, past); err != nil {
		t.Fatal(err)
	}
	p, err := FromPaths([]string{file}, "plan", "omega plan")
	if err != nil {
		t.Fatal(err)
	}
	ev := p.Mutations[0].Evidence
	for _, want := range []string{"size 5", "age 15d", "ownership "} {
		if !strings.Contains(ev, want) {
			t.Fatalf("evidence %q lacks %q", ev, want)
		}
	}

	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "a"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err = FromPaths([]string{sub}, "plan", "omega plan")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.Mutations[0].Evidence, "size 3") {
		t.Fatalf("directory evidence = %q", p.Mutations[0].Evidence)
	}
}

func TestEvidenceOmitEmptyAndOldPlansParse(t *testing.T) {
	p, err := Generate([]Mutation{{ID: "m1", Action: "keep"}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "evidence") {
		t.Fatalf("empty evidence was serialized: %s", b)
	}
	var loaded Plan
	old := []byte(`{"version":1,"written_at":"2020-01-01T00:00:00Z","digest":"abc","mutations":[{"id":"m1","action":"keep","original":"/tmp/x"}]}`)
	if err := json.Unmarshal(old, &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.Mutations[0].Evidence != "" || loaded.Mutations[0].Original != "/tmp/x" || loaded.Mutations[0].ID != "m1" {
		t.Fatalf("old plan: %+v", loaded.Mutations[0])
	}
}
