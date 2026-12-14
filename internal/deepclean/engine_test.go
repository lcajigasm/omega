package deepclean

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMaintenanceEngine(t *testing.T) {
	t.Setenv("DOCKER_CONTEXT", "")
	for host, want := range map[string]string{"unix:///tmp/podman.sock": "Podman", "unix:///tmp/orbstack/docker.sock": "OrbStack", "unix:///var/run/docker.sock": "Docker", "ssh://remote": "", "tcp://host:2376": ""} {
		t.Setenv("DOCKER_HOST", host)
		got, e := LocalEngine(context.Background())
		if got != want || (e != nil) != (want == "") {
			t.Fatal(host, got, e)
		}
	}
}
func TestMaintenanceStoppedDatabase(t *testing.T) {
	t.Setenv("DOCKER_CONTEXT", "")
	t.Setenv("DOCKER_HOST", "unix:///tmp/docker.sock")
	old := command
	t.Cleanup(func() { command = old })
	command = func(_ context.Context, _, name string, args ...string) (string, error) {
		if strings.Join(args, " ") != "volume ls -q --filter dangling=true" {
			t.Fatal("unexpected mutation", args)
		}
		return "unused\n", nil
	}
	_, e := Apply(context.Background(), Finding{Kind: KindDockerVolume, Ref: "stopped-postgres-data", Verdict: Review})
	if !errors.Is(e, ErrChanged) {
		t.Fatal(e)
	}
}

func TestMaintenanceMountedVolumeOverridesDanglingList(t *testing.T) {
	t.Setenv("DOCKER_CONTEXT", "")
	t.Setenv("DOCKER_HOST", "unix:///tmp/docker.sock")
	old := command
	t.Cleanup(func() { command = old })
	command = func(_ context.Context, _, name string, args ...string) (string, error) {
		switch strings.Join(args[:2], " ") {
		case "ps -a":
			return "postgres", nil
		case "container inspect":
			return "postgres\timage\texited\t/db\t2024-01-01T00:00:00Z\t0\tpostgres:16\t2023-01-01T00:00:00Z\tdb-data,", nil
		case "volume ls":
			return "db-data\nunused", nil
		}
		return "", nil
	}
	found, e := scanDocker(context.Background(), time.Now())
	if e != nil {
		t.Fatal(e)
	}
	seen := false
	for _, f := range found {
		if f.Kind == KindDockerVolume {
			if f.Ref != "unused" || f.Verdict != Review {
				t.Fatal(f)
			}
			seen = true
		}
	}
	if !seen {
		t.Fatal("missing review candidate")
	}
}

// MAN-04: every finding names its engine; a volume is never safe, and one
// mounted by a stopped container is not offered at all.
func TestMaintenanceEngineLabelsAndVolumes(t *testing.T) {
	t.Setenv("DOCKER_CONTEXT", "")
	t.Setenv("DOCKER_HOST", "unix:///tmp/podman/podman.sock")
	old := command
	t.Cleanup(func() { command = old })
	command = func(_ context.Context, _, name string, args ...string) (string, error) {
		switch strings.Join(args[:2], " ") {
		case "ps -a":
			return "pg", nil
		case "container inspect":
			return "pg\tsha256:img\texited\t/db\t2024-01-01T00:00:00Z\t0\tpostgres:16\t2023-01-01T00:00:00Z\tpgdata,", nil
		case "volume ls":
			return "pgdata\norphan", nil
		case "image ls":
			return "sha256:other", nil
		case "image inspect":
			return "sha256:other\t1000\t1\tredis:7\t2024-01-01T00:00:00Z\tsha256:l1,sha256:l2", nil
		}
		return "", nil
	}
	found, e := scanDocker(context.Background(), time.Now())
	if e != nil || len(found) == 0 {
		t.Fatal(found, e)
	}
	for _, f := range found {
		if f.Engine != "Podman" {
			t.Fatal("engine", f)
		}
		if f.Kind == KindDockerVolume && (f.Ref == "pgdata" || f.Verdict == Safe) {
			t.Fatal("persistent data offered", f)
		}
		if f.Kind == KindDockerImage && !strings.Contains(strings.Join(f.Reasons, " "), "layers sha256:l1,sha256:l2") {
			t.Fatal("layers missing", f)
		}
	}
	t.Setenv("DOCKER_HOST", "ssh://build@remote")
	if found, e := scanDocker(context.Background(), time.Now()); e == nil || found != nil {
		t.Fatal("remote endpoint scanned", found)
	}
}
