//go:build darwin || linux || windows

package runner

import "testing"

func TestResourceExclusion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, cmd := range []string{"fake-install", "fake-clean"} {
		RegisterMutation(cmd, "packages")
		defer mutationResources.Delete(cmd)
	}
	f, err := reserve("fake-install")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if g, err := reserve("fake-clean"); err == nil {
		g.Close()
		t.Fatal("overlapping transaction")
	}
	if g, err := reserve("fake-read"); g != nil || err != nil {
		t.Fatal("read-only query blocked")
	}
	f.Close()
	g, err := reserve("fake-clean")
	if err != nil {
		t.Fatal(err)
	}
	g.Close()
}
