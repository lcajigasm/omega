package plan

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGenerateAndDigest(t *testing.T) {
	muts := []Mutation{
		{ID: "m1", Action: "delete", Original: "/tmp/test.txt", Size: 1024, Category: "clean"},
		{ID: "m2", Action: "restore", Original: "/tmp/other.txt", Size: 2048},
	}
	plan, err := Generate(muts, 7*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Digest == "" {
		t.Error("digest is empty")
	}
	if plan.Version != 1 {
		t.Errorf("version = %d, want 1", plan.Version)
	}
	if plan.ExpiresAt == nil {
		t.Error("expires_at is nil")
	}
	if plan.TotalSize() != 3072 {
		t.Errorf("total size = %d, want 3072", plan.TotalSize())
	}
}

func TestValidDigest(t *testing.T) {
	muts := []Mutation{{ID: "m1", Action: "delete"}}
	plan, err := Generate(muts, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Valid(); err != nil {
		t.Errorf("plan should be valid: %v", err)
	}

	// Tamper with the digest.
	plan.Digest = "bad"
	if err := plan.Valid(); err == nil {
		t.Error("expected error for tampered digest")
	}
}

func TestExpiredPlan(t *testing.T) {
	muts := []Mutation{{ID: "m1", Action: "delete"}}
	plan, err := Generate(muts, time.Nanosecond)
	if err != nil {
		t.Fatal(err)
	}
	// Wait for expiry.
	time.Sleep(10 * time.Millisecond)
	if err := plan.Valid(); err == nil {
		t.Error("expected error for expired plan")
	}
}

func TestNoExpiryPlan(t *testing.T) {
	muts := []Mutation{{ID: "m1", Action: "delete"}}
	plan, err := Generate(muts, 0)
	if err != nil {
		t.Fatal(err)
	}
	if plan.ExpiresAt != nil {
		t.Error("expires_at should be nil when TTL is 0")
	}
	if err := plan.Valid(); err != nil {
		t.Errorf("plan with no expiry should be valid: %v", err)
	}
}

func TestSaveAndLoad(t *testing.T) {
	muts := []Mutation{{ID: "m1", Action: "delete", Original: "/tmp/x.txt", Size: 100, Category: "test"}}
	plan, err := Generate(muts, 0)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "plan.json")

	if err := plan.Save(path); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Digest != plan.Digest {
		t.Error("loaded digest mismatch")
	}
	if len(loaded.Mutations) != 1 {
		t.Errorf("loaded %d mutations, want 1", len(loaded.Mutations))
	}
	if loaded.Mutations[0].Original != "/tmp/x.txt" {
		t.Error("mutation original mismatch")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plan.json")
	os.WriteFile(path, []byte("not json"), 0o600)
	_, err := Load(path)
	if err == nil {
		t.Error("expected error loading invalid JSON")
	}
}

func TestMutationsByCategory(t *testing.T) {
	muts := []Mutation{
		{ID: "m1", Action: "delete", Category: "clean"},
		{ID: "m2", Action: "delete", Category: "clean"},
		{ID: "m3", Action: "delete", Category: "disk"},
	}
	plan, err := Generate(muts, 0)
	if err != nil {
		t.Fatal(err)
	}
	byCat := plan.MutationsByCategory()
	if len(byCat) != 2 {
		t.Errorf("categories = %d, want 2", len(byCat))
	}
	if len(byCat["clean"]) != 2 {
		t.Errorf("clean count = %d, want 2", len(byCat["clean"]))
	}
	if len(byCat["disk"]) != 1 {
		t.Errorf("disk count = %d, want 1", len(byCat["disk"]))
	}
}

func TestMutationsForAction(t *testing.T) {
	muts := []Mutation{
		{ID: "m1", Action: "delete"},
		{ID: "m2", Action: "restore"},
		{ID: "m3", Action: "delete"},
	}
	plan, err := Generate(muts, 0)
	if err != nil {
		t.Fatal(err)
	}
	del := plan.MutationsForAction("delete")
	if len(del) != 2 {
		t.Errorf("delete count = %d, want 2", len(del))
	}
}

func TestReadableBytes(t *testing.T) {
	tests := []struct {
		input  int64
		expect string
	}{
		{500, "500 B"},
		{1024, "1.0 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}
	for _, tt := range tests {
		got := ReadableBytes(tt.input)
		if got != tt.expect {
			t.Errorf("ReadableBytes(%d) = %q, want %q", tt.input, got, tt.expect)
		}
	}
}

func TestDefaultPath(t *testing.T) {
	p := DefaultPath()
	if p == "" {
		t.Error("DefaultPath is empty")
	}
	if !filepath.IsAbs(p) {
		t.Errorf("DefaultPath is relative: %s", p)
	}
}

func TestSizeBytes(t *testing.T) {
	plan, err := Generate([]Mutation{{ID: "m1", Action: "delete"}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	n := plan.SizeBytes()
	if n <= 0 {
		t.Errorf("size bytes = %d, want > 0", n)
	}
}

func TestWriteTemporary(t *testing.T) {
	plan, err := Generate([]Mutation{{ID: "m1", Action: "delete"}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	path, err := WriteTemporary(plan)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(path))

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Digest != plan.Digest {
		t.Error("temp plan digest mismatch")
	}
}
