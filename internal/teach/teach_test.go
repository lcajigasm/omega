package teach

import (
	"strings"
	"testing"
)

func TestLookupKnownSteps(t *testing.T) {
	for _, id := range IDs() {
		lesson, err := Lookup(id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if lesson.ID != id || lesson.Topgrade == "" || lesson.Mole == "" || lesson.Omega == "" || lesson.Why == "" {
			t.Fatalf("%s: incomplete %+v", id, lesson)
		}
	}
	trash, err := Lookup("trash")
	if err != nil {
		t.Fatal(err)
	}
	clean, err := Lookup("clean")
	if err != nil {
		t.Fatal(err)
	}
	if trash.Omega != clean.Omega || !strings.Contains(trash.Omega, "skip_steps") {
		t.Fatalf("clean/trash notes diverged or omit the ci skip: %q / %q", trash.Omega, clean.Omega)
	}
	brew, _ := Lookup("brew")
	if strings.Contains(brew.Mole, "brew upgrade") {
		t.Fatal("Mole does not upgrade Homebrew")
	}
	apt, _ := Lookup("apt")
	if !strings.Contains(apt.Mole, "no apt") || !strings.Contains(apt.Omega, "apt-autoremove") {
		t.Fatalf("apt note: %+v", apt)
	}
	docker, _ := Lookup("docker")
	if !strings.Contains(docker.Omega, "volumes") || !strings.Contains(docker.Why, "docker-volumes") && !strings.Contains(docker.Omega, "docker-volumes") {
		t.Fatalf("docker note: %+v", docker)
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, err := Lookup("phone"); err == nil {
		t.Fatal("unknown id was accepted")
	}
	if _, err := Lookup(""); err == nil {
		t.Fatal("empty id was accepted")
	}
}
