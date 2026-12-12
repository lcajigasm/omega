package orbmigrate

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssessImplicationsCoverProjects(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("DOCKER_HOST", "unix:///var/run/docker.sock")
	oldLook, oldStat, oldHome, oldRun, oldFree, oldGOOS := lookPath, stat, userHome, runCmd, diskFree, goos
	defer func() {
		lookPath, stat, userHome, runCmd, diskFree, goos = oldLook, oldStat, oldHome, oldRun, oldFree, oldGOOS
	}()
	goos = "darwin"
	userHome = func() (string, error) { return home, nil }
	lookPath = func(file string) (string, error) {
		if file == "docker" || file == "orb" {
			return "/bin/" + file, nil
		}
		return "", os.ErrNotExist
	}
	mustWrite(t, filepath.Join(home, "Applications", "Docker.app", "Contents", "Info.plist"), "x")
	mustWrite(t, filepath.Join(home, "Applications", "OrbStack.app", "Contents", "Info.plist"), "x")
	mustWrite(t, filepath.Join(home, ".docker", "config.json"), `{"credsStore":"desktop"}`)
	stat = os.Stat
	diskFree = func(string) (int64, error) { return 200 << 30, nil }
	runCmd = func(_ context.Context, name string, args ...string) (string, error) {
		cmd := name + " " + strings.Join(args, " ")
		switch {
		case cmd == "docker context show":
			return "desktop-linux", nil
		case strings.HasPrefix(cmd, "docker context ls"):
			return "default\ndesktop-linux\norbstack\n", nil
		case cmd == "docker ps -a -q":
			return "a\nb\n", nil
		case cmd == "docker ps -q":
			return "a\n", nil
		case cmd == "docker images -q":
			return "i1\ni2\ni3\n", nil
		case cmd == "docker volume ls -q":
			return "v1\n", nil
		default:
			return "", nil
		}
	}

	r := Assess(context.Background())
	if !r.DockerDesktopApp || !r.OrbStackApp || !r.DockerCLI {
		t.Fatalf("apps/cli not detected: %+v", r)
	}
	if r.ActiveContext != "desktop-linux" || r.Containers != 2 || r.RunningContainers != 1 || r.Images != 3 || r.Volumes != 1 {
		t.Fatalf("counts/context: %+v", r)
	}
	joined := strings.Join(r.Implications, "\n")
	for _, want := range []string{
		"DOCKER_HOST",
		"credsStore",
		"docker compose",
		"Kubernetes",
		"running",
		"uninstalling Docker Desktop",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("implications missing %q:\n%s", want, joined)
		}
	}
	if !r.Ready {
		t.Fatalf("expected ready, blockers=%v", r.Blockers)
	}
}

func TestAssessNonDarwinBlocked(t *testing.T) {
	old := goos
	defer func() { goos = old }()
	goos = "linux"
	r := Assess(context.Background())
	if len(r.Blockers) == 0 {
		t.Fatal("expected blockers on linux")
	}
}

func TestPhaseCredsRewritesDesktopStore(t *testing.T) {
	home := t.TempDir()
	oldHome := userHome
	defer func() { userHome = oldHome }()
	userHome = func() (string, error) { return home, nil }
	path := filepath.Join(home, ".docker", "config.json")
	mustWrite(t, path, `{"credsStore":"desktop","auths":{}}`)
	p := phaseCreds(context.Background())
	if !p.OK || p.Skipped {
		t.Fatalf("phase: %+v", p)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"credsStore": "osxkeychain"`) {
		t.Fatalf("config = %s", b)
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
