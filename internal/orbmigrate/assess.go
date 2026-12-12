// Package orbmigrate plans and runs a Docker Desktop → OrbStack migration on macOS.
package orbmigrate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Report is a read-only snapshot of what a migration would touch.
type Report struct {
	OS                string   `json:"os"`
	DockerDesktopApp  bool     `json:"docker_desktop_app"`
	OrbStackApp       bool     `json:"orbstack_app"`
	OrbCLI            bool     `json:"orb_cli"`
	DockerCLI         bool     `json:"docker_cli"`
	ActiveContext     string   `json:"active_context,omitempty"`
	Contexts          []string `json:"contexts,omitempty"`
	DockerHostEnv     string   `json:"docker_host_env,omitempty"`
	CredsStore        string   `json:"creds_store,omitempty"`
	DesktopDiskBytes  int64    `json:"desktop_disk_bytes,omitempty"`
	OrbDiskBytes      int64    `json:"orb_disk_bytes,omitempty"`
	FreeBytes         int64    `json:"free_bytes,omitempty"`
	Containers        int      `json:"containers,omitempty"`
	RunningContainers int      `json:"running_containers,omitempty"`
	Images            int      `json:"images,omitempty"`
	Volumes           int      `json:"volumes,omitempty"`
	AlreadyOnOrbStack bool     `json:"already_on_orbstack"`
	Implications      []string `json:"implications"`
	Ready             bool     `json:"ready"`
	Blockers          []string `json:"blockers,omitempty"`
}

// Seams for tests.
var (
	lookPath = exec.LookPath
	stat     = os.Stat
	userHome = os.UserHomeDir
	runCmd   = func(ctx context.Context, name string, args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		return string(out), err
	}
	diskFree = freeBytes
)

// Assess collects the current Docker Desktop / OrbStack state and the
// implications of switching. It never mutates anything.
func Assess(ctx context.Context) Report {
	r := Report{OS: goos}
	if goos != "darwin" {
		r.Blockers = append(r.Blockers, "OrbStack is macOS-only")
		return r
	}
	home, _ := userHome()
	r.DockerDesktopApp = exists(filepath.Join("/Applications", "Docker.app")) ||
		exists(filepath.Join(home, "Applications", "Docker.app"))
	r.OrbStackApp = exists(filepath.Join("/Applications", "OrbStack.app")) ||
		exists(filepath.Join(home, "Applications", "OrbStack.app"))
	_, err := lookPath("orb")
	r.OrbCLI = err == nil
	_, err = lookPath("docker")
	r.DockerCLI = err == nil
	r.DockerHostEnv = strings.TrimSpace(os.Getenv("DOCKER_HOST"))
	r.CredsStore = dockerCredsStore(home)
	r.DesktopDiskBytes = diskUsage(ctx, filepath.Join(home, "Library/Containers/com.docker.docker/Data/vms/0/data/Docker.raw"))
	r.OrbDiskBytes = diskUsage(ctx, filepath.Join(home, "Library/Group Containers/HUAQ24HBR6.dev.orbstack/data/data.img"))
	r.FreeBytes, _ = diskFree(home)

	if r.DockerCLI {
		r.ActiveContext = strings.TrimSpace(mustOut(ctx, "docker", "context", "show"))
		r.Contexts = listContexts(ctx)
		r.AlreadyOnOrbStack = r.ActiveContext == "orbstack" && (r.OrbStackApp || r.OrbCLI)
		r.Containers = countLines(mustOut(ctx, "docker", "ps", "-a", "-q"))
		r.RunningContainers = countLines(mustOut(ctx, "docker", "ps", "-q"))
		r.Images = countLines(mustOut(ctx, "docker", "images", "-q"))
		r.Volumes = countLines(mustOut(ctx, "docker", "volume", "ls", "-q"))
	}

	r.Implications = implications(r)
	r.Ready, r.Blockers = ready(r)
	return r
}

func implications(r Report) []string {
	var out []string
	out = append(out,
		"docker / docker compose keep the same CLI; only the engine behind the active context changes",
		"projects that pin DOCKER_HOST or a custom socket ignore docker context use and must be updated",
		"OrbStack migration copies data (default skips unused pullable images; use --all for everything)",
		"you need free disk roughly the size of Docker Desktop's disk image while both copies coexist",
		"Kubernetes clusters are not shared: Docker Desktop Kubernetes ≠ OrbStack Kubernetes",
		"IDE Docker plugins (VS Code, JetBrains) follow the active context or DOCKER_HOST",
		"Docker Desktop can stay installed until you verify volumes and containers under OrbStack",
		"uninstalling Docker Desktop afterwards reclaims the Docker.raw disk image and login helpers",
	)
	if r.DockerHostEnv != "" {
		out = append(out, "DOCKER_HOST is set to "+r.DockerHostEnv+": unset it or point it at ~/.orbstack/run/docker.sock after switching")
	}
	if r.CredsStore == "desktop" {
		out = append(out, `~/.docker/config.json uses credsStore "desktop"; after switching set it to "osxkeychain" and re-run docker login if pulls fail`)
	}
	if r.RunningContainers > 0 {
		out = append(out, fmt.Sprintf("%d container(s) are running under the current engine; stop them before migrating if you need a clean cutover", r.RunningContainers))
	}
	if r.DesktopDiskBytes > 0 && r.FreeBytes > 0 && r.FreeBytes < r.DesktopDiskBytes {
		out = append(out, fmt.Sprintf("free space (%s) is less than Docker Desktop's disk image (%s); free space or migrate with --all only after pruning",
			bytes(r.FreeBytes), bytes(r.DesktopDiskBytes)))
	}
	if r.AlreadyOnOrbStack {
		out = append(out, "the active Docker context is already orbstack")
	}
	return out
}

func ready(r Report) (bool, []string) {
	var blockers []string
	if !r.DockerDesktopApp && !r.AlreadyOnOrbStack {
		// Still useful to install OrbStack alone, but "migrate from DD" needs DD data.
		if !r.OrbStackApp && !r.OrbCLI {
			// install path is fine
		}
	}
	if r.DesktopDiskBytes > 0 && r.FreeBytes > 0 && r.FreeBytes < r.DesktopDiskBytes/2 {
		blockers = append(blockers, "not enough free disk to keep a copy of Docker Desktop data during migration")
	}
	return len(blockers) == 0, blockers
}

func listContexts(ctx context.Context) []string {
	out := mustOut(ctx, "docker", "context", "ls", "--format", "{{.Name}}")
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			names = append(names, line)
		}
	}
	return names
}

func countLines(out string) int {
	n := 0
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

func dockerCredsStore(home string) string {
	b, err := os.ReadFile(filepath.Join(home, ".docker", "config.json"))
	if err != nil {
		return ""
	}
	var cfg struct {
		CredsStore string `json:"credsStore"`
	}
	if json.Unmarshal(b, &cfg) != nil {
		return ""
	}
	return cfg.CredsStore
}

func mustOut(ctx context.Context, name string, args ...string) string {
	out, err := runCmd(ctx, name, args...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func exists(path string) bool {
	_, err := stat(path)
	return err == nil
}

// diskUsage prefers `du -k` so sparse Docker.raw / OrbStack images report
// bytes actually allocated, not the logical sparse size.
func diskUsage(ctx context.Context, path string) int64 {
	if !exists(path) {
		return 0
	}
	out, err := runCmd(ctx, "du", "-k", path)
	if err != nil {
		return 0
	}
	f := strings.Fields(out)
	if len(f) == 0 {
		return 0
	}
	kb, err := strconv.ParseInt(f[0], 10, 64)
	if err != nil {
		return 0
	}
	return kb * 1024
}

func bytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func freeBytes(path string) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := runCmd(ctx, "df", "-k", path)
	if err != nil {
		return 0, err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 {
		return 0, fmt.Errorf("df: unexpected output")
	}
	f := strings.Fields(lines[len(lines)-1])
	if len(f) < 4 {
		return 0, fmt.Errorf("df: bad fields")
	}
	kb, err := strconv.ParseInt(f[3], 10, 64)
	if err != nil {
		return 0, err
	}
	return kb * 1024, nil
}
