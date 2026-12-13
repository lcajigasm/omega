package stepmatch

import "testing"

func TestMatchBrewOutdated(t *testing.T) {
	id, name := Match("darwin", "df -h && brew outdated && rm -rf node_modules")
	if id != "brew-outdated" {
		t.Fatalf("id = %q (%s), want brew-outdated", id, name)
	}
}

func TestMatchTooShort(t *testing.T) {
	if id, _ := Match("darwin", "true"); id != "" {
		t.Fatalf("id = %q, a short command matched a step", id)
	}
}
