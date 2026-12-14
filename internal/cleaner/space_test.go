//go:build darwin || linux

package cleaner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSized(t *testing.T, path string, n int) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte(strings.Repeat("x", n)), 0600); e != nil {
		t.Fatal(e)
	}
}

// A file with a link outside the measured tree frees nothing when removed.
func TestMeterReclaimableHardLinks(t *testing.T) {
	old := detectFileSystem
	t.Cleanup(func() { detectFileSystem = old })
	detectFileSystem = func(string) (string, bool, bool) { return "ext4", false, true }
	root := t.TempDir()
	tree, outside := filepath.Join(root, "tree"), filepath.Join(root, "outside")
	a, c := filepath.Join(tree, "a"), filepath.Join(tree, "c")
	writeSized(t, a, 8192)
	writeSized(t, c, 16384)
	if e := os.Link(a, filepath.Join(tree, "a2")); e != nil {
		t.Skip(e)
	}
	if e := os.MkdirAll(outside, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Link(c, filepath.Join(outside, "c2")); e != nil {
		t.Fatal(e)
	}
	var m Meter
	if got := m.Measure(context.Background(), tree); got != 8192+16384 {
		t.Fatal("logical", got)
	}
	if len(m.Volumes) != 1 {
		t.Fatal(m.Volumes)
	}
	var v *VolumeUsage
	for _, v = range m.Volumes {
	}
	ia, _ := os.Stat(a)
	allocA, _ := Allocated(ia)
	ic, _ := os.Stat(c)
	allocC, _ := Allocated(ic)
	if v.Reclaimable == nil || *v.Reclaimable != allocA || *v.Allocated != allocA+allocC {
		t.Fatalf("%+v want reclaimable %d", v, allocA)
	}
	if got := m.Measure(context.Background(), outside); got != 0 {
		t.Fatal("double counted", got)
	}
	if *v.Reclaimable != allocA+allocC || v.Logical != 8192+16384 {
		t.Fatalf("%+v", v)
	}
}

// Clone-capable or unknown file systems never promise savings.
func TestMeterClonesUnknown(t *testing.T) {
	old := detectFileSystem
	t.Cleanup(func() { detectFileSystem = old })
	for _, shares := range []bool{true} {
		detectFileSystem = func(string) (string, bool, bool) { return "apfs", shares, true }
		dir := t.TempDir()
		writeSized(t, filepath.Join(dir, "f"), 4096)
		var m Meter
		m.Measure(context.Background(), dir)
		for _, v := range m.Volumes {
			if v.Reclaimable != nil || v.FileSystem != "apfs" || v.Allocated == nil {
				t.Fatalf("%+v", v)
			}
		}
	}
	detectFileSystem = func(string) (string, bool, bool) { return "", true, false }
	dir := t.TempDir()
	writeSized(t, filepath.Join(dir, "f"), 4096)
	var m Meter
	m.Measure(context.Background(), dir)
	for _, v := range m.Volumes {
		if v.Reclaimable != nil {
			t.Fatalf("%+v", v)
		}
	}
}

// An unreadable folder is reported, the rest is still measured.
func TestMeterInaccessibleTree(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	dir := t.TempDir()
	writeSized(t, filepath.Join(dir, "ok"), 100)
	locked := filepath.Join(dir, "locked")
	writeSized(t, filepath.Join(locked, "hidden"), 1000)
	if e := os.Chmod(locked, 0); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0700) })
	var m Meter
	if got := m.Measure(context.Background(), dir); got != 100 || !m.Partial() {
		t.Fatal(got, m.Errors)
	}
}

// Freed is what the volume reports afterwards, not what was promised.
func TestMeterFreed(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "big")
	writeSized(t, f, 4<<20)
	var m Meter
	m.Measure(context.Background(), dir)
	for _, v := range m.Volumes {
		if v.Freed != nil {
			t.Fatal("freed before any removal")
		}
	}
	before := m.FreeSpace()
	if len(before) != 1 {
		t.Fatal(before)
	}
	if e := os.Remove(f); e != nil {
		t.Fatal(e)
	}
	m.RecordFreed(before)
	for _, v := range m.Volumes {
		if v.Freed == nil {
			t.Fatalf("%+v", v)
		}
	}
}

// Two projects whose node_modules share a store file count it once overall.
func TestArtifactsSharedStoreCountedOnce(t *testing.T) {
	root := t.TempDir()
	var mods []string
	for _, p := range []string{"a", "b"} {
		dir := filepath.Join(root, p)
		writeSized(t, filepath.Join(dir, "package.json"), 2)
		mods = append(mods, filepath.Join(dir, "node_modules"))
	}
	store := filepath.Join(mods[0], "dep", "index.js")
	writeSized(t, store, 10000)
	if e := os.MkdirAll(filepath.Join(mods[1], "dep"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Link(store, filepath.Join(mods[1], "dep", "index.js")); e != nil {
		t.Skip(e)
	}
	found, vols := FindArtifactsUsage([]string{root}, 0)
	if len(found) != 2 {
		t.Fatal(found)
	}
	var total int64
	for _, v := range vols {
		total += v.Logical
	}
	if total != 10000 {
		t.Fatal("total", total)
	}
	for _, a := range found {
		if a.Size != 10000 || a.Usage == nil {
			t.Fatalf("%+v", a)
		}
		// Each folder alone holds one of two links: removing it frees nothing.
		if a.Usage.Reclaimable != nil && *a.Usage.Reclaimable != 0 {
			t.Fatalf("%+v", *a.Usage)
		}
	}
}

func TestProjectVersionPerEcosystem(t *testing.T) {
	for file, want := range map[string]map[string]string{
		"node":   {"package.json": `{"name":"x","version":"3.1.4","engines":{"node":">=20"}}`},
		"nodeNo": {"package.json": `{"name":"x","version":"3.1.4"}`},
		"py":     {"pyproject.toml": "[project]\nname='x'\nversion='9.9'\nrequires-python = \">=3.11\"\n"},
		"go":     {"go.mod": "module m\n\ngo 1.23.4\n"},
		"rust":   {"Cargo.toml": "[package]\nversion = \"0.1.0\"\nrust-version = \"1.80\"\n"},
		"maven":  {"pom.xml": "<project><version>2.0</version><properties><java.version>21</java.version></properties></project>"},
		"gradle": {"build.gradle.kts": "java { toolchain { languageVersion.set(JavaLanguageVersion.of(17)) } }"},
		"dotnet": {"app.csproj": "<Project><PropertyGroup><Version>4.0</Version><TargetFramework>net8.0</TargetFramework></PropertyGroup></Project>"},
		"sdk":    {"global.json": `{"sdk":{"version":"8.0.100"}}`},
	} {
		dir := t.TempDir()
		for name, body := range want {
			if e := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); e != nil {
				t.Fatal(e)
			}
		}
		expect := map[string]string{"node": ">=20", "nodeNo": "", "py": ">=3.11", "go": "1.23.4", "rust": "1.80", "maven": "21", "gradle": "17", "dotnet": "net8.0", "sdk": "8.0.100"}[file]
		if got := projectVersion(dir); got != expect {
			t.Errorf("%s: got %q want %q", file, got, expect)
		}
	}
}
