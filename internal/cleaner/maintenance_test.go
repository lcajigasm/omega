package cleaner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMaintenanceMeter(t *testing.T) {
	// Pin a clone-capable FS so Reclaimable stays null on every runner
	// (ext4 would otherwise credit reclaimable once both hard links are seen).
	oldFS := detectFileSystem
	t.Cleanup(func() { detectFileSystem = oldFS })
	detectFileSystem = func(string) (string, bool, bool) { return "apfs", true, true }

	dir := t.TempDir()
	a := filepath.Join(dir, "one")
	if e := os.WriteFile(a, []byte("abc"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Link(a, filepath.Join(dir, "two")); e != nil {
		t.Skip(e)
	}
	var m Meter
	if got := m.Measure(context.Background(), dir); got != 3 {
		t.Fatal(got)
	}
	if got := m.Measure(context.Background(), a); got != 0 {
		t.Fatal(got)
	}
	for _, v := range m.Volumes {
		if v.Reclaimable != nil || v.Freed != nil {
			t.Fatal(v)
		}
	}
	m.Measure(context.Background(), filepath.Join(dir, "disconnected"))
	if len(m.Errors) != 1 {
		t.Fatal(m.Errors)
	}
}
func TestMaintenanceProject(t *testing.T) {
	root := t.TempDir()
	if e := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.org/test\ngo 1.24\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if v := projectVersion(root); v != "1.24" {
		t.Fatal(v)
	}
	for _, name := range []string{"node_modules", "venv", ".venv"} {
		path := filepath.Join(root, name)
		if e := os.Mkdir(path, 0700); e != nil {
			t.Fatal(e)
		}
		if e := PruneArtifact(path); e == nil {
			t.Fatal("removed", path)
		}
	}
	if _, e := exec.LookPath("lsof"); e != nil {
		t.Skip(e)
	}
	path := filepath.Join(root, ".gocache")
	if e := os.Mkdir(path, 0700); e != nil {
		t.Fatal(e)
	}
	f, e := os.Create(filepath.Join(path, "compiling"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e := PruneArtifact(path); e == nil {
		t.Fatal("removed live cache")
	}
}

func TestMaintenanceOfflineRebuild(t *testing.T) {
	if testing.Short() {
		t.Skip("integration")
	}
	if _, e := exec.LookPath("lsof"); e != nil {
		t.Skip(e)
	}
	dir := t.TempDir()
	cache := filepath.Join(dir, ".gocache")
	mods := filepath.Join(dir, "downloads")
	for name, data := range map[string]string{"go.mod": "module example.org/offline\ngo 1.22\n", "add.go": "package offline\nfunc Add(a,b int)int{return a+b}\n"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	build := func() {
		c := exec.Command("go", "build", ".")
		c.Dir = dir
		c.Env = append(os.Environ(), "GOFLAGS=", "GOENV=off", "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOMODCACHE="+mods, "GOCACHE="+cache)
		if b, e := c.CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, b)
		}
		if dirSize(cache) == 0 {
			t.Fatal("empty cache")
		}
	}
	build()
	before := dirSize(mods)
	if e := PruneArtifact(cache); e != nil {
		t.Fatal(e)
	}
	build()
	if delta := dirSize(mods) - before; delta != 0 {
		t.Fatal(delta)
	} else {
		t.Logf("downloaded %d bytes", delta)
	}
}
