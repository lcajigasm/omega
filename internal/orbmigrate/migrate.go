package orbmigrate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Options control which phases of the migration run.
type Options struct {
	AllImages       bool // orb docker migrate --all
	Force           bool // orb docker migrate --force
	SkipMigrateData bool // install/switch only
	UninstallDocker bool // after switch, remove Docker Desktop
	Yes             bool // non-interactive: skip confirm hooks (caller still decides)
}

// Phase is one step of the migration pipeline.
type Phase struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Detail  string `json:"detail,omitempty"`
	Skipped bool   `json:"skipped,omitempty"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
}

// Result is what Run returns after attempting the pipeline.
type Result struct {
	Report Report  `json:"report"`
	Phases []Phase `json:"phases"`
}

// Run executes the migration pipeline against the live machine.
// It installs OrbStack if needed, optionally copies Docker Desktop data,
// switches the Docker context, stops Docker Desktop, optionally uninstalls it,
// and fixes credsStore when it still points at "desktop".
func Run(ctx context.Context, opt Options) Result {
	rep := Assess(ctx)
	res := Result{Report: rep}
	if goos != "darwin" {
		res.Phases = append(res.Phases, Phase{ID: "os", Title: "macOS required", Error: "OrbStack is macOS-only"})
		return res
	}
	if len(rep.Blockers) > 0 && !opt.Yes {
		res.Phases = append(res.Phases, Phase{ID: "blockers", Title: "blocked", Error: strings.Join(rep.Blockers, "; ")})
		return res
	}

	res.Phases = append(res.Phases, phaseInstall(ctx, rep))
	res.Phases = append(res.Phases, phaseStart(ctx))
	if opt.SkipMigrateData || !rep.DockerDesktopApp {
		res.Phases = append(res.Phases, Phase{ID: "migrate-data", Title: "Migrate Docker Desktop data", Skipped: true, OK: true,
			Detail: "no Docker Desktop app, or data migration skipped"})
	} else {
		res.Phases = append(res.Phases, phaseMigrateData(ctx, opt))
	}
	res.Phases = append(res.Phases, phaseContext(ctx))
	res.Phases = append(res.Phases, phaseCreds(ctx))
	res.Phases = append(res.Phases, phaseStopDesktop(ctx, rep))
	if opt.UninstallDocker {
		res.Phases = append(res.Phases, phaseUninstall(ctx, rep))
	} else {
		res.Phases = append(res.Phases, Phase{ID: "uninstall-docker", Title: "Uninstall Docker Desktop", Skipped: true, OK: true,
			Detail: "left installed until you verify; re-run with --uninstall-docker"})
	}
	res.Phases = append(res.Phases, phaseVerify(ctx))
	return res
}

// goos is swapped in tests.
var goos = runtime.GOOS

func phaseInstall(ctx context.Context, rep Report) Phase {
	p := Phase{ID: "install", Title: "Install OrbStack"}
	if rep.OrbStackApp || rep.OrbCLI {
		p.OK, p.Skipped, p.Detail = true, true, "already installed"
		return p
	}
	if _, err := lookPath("brew"); err != nil {
		p.Error = "Homebrew is required to install OrbStack (brew install --cask orbstack)"
		return p
	}
	out, err := runCmd(ctx, "brew", "install", "--cask", "orbstack")
	if err != nil {
		p.Error = strings.TrimSpace(out) + ": " + err.Error()
		return p
	}
	p.OK, p.Detail = true, "brew install --cask orbstack"
	return p
}

func phaseStart(ctx context.Context) Phase {
	p := Phase{ID: "start", Title: "Start OrbStack"}
	_, _ = runCmd(ctx, "open", "-ga", "OrbStack")
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			p.Error = err.Error()
			return p
		}
		if _, err := runCmd(ctx, "docker", "--context", "orbstack", "info"); err == nil {
			p.OK, p.Detail = true, "OrbStack Docker engine responds"
			return p
		}
		// Context may not exist until first boot.
		select {
		case <-ctx.Done():
			p.Error = ctx.Err().Error()
			return p
		case <-time.After(2 * time.Second):
		}
	}
	p.Error = "OrbStack opened but its Docker engine did not respond within 90s — finish the setup window, then re-run"
	return p
}

func phaseMigrateData(ctx context.Context, opt Options) Phase {
	p := Phase{ID: "migrate-data", Title: "Migrate Docker Desktop data"}
	if _, err := lookPath("orb"); err != nil {
		p.Error = "orb CLI missing after install"
		return p
	}
	args := []string{"docker", "migrate"}
	if opt.AllImages {
		args = append(args, "--all")
	}
	if opt.Force {
		args = append(args, "--force")
	}
	out, err := runCmd(ctx, "orb", args...)
	if err != nil {
		p.Error = strings.TrimSpace(out)
		if p.Error == "" {
			p.Error = err.Error()
		}
		return p
	}
	p.OK, p.Detail = true, "orb "+strings.Join(args, " ")
	if s := strings.TrimSpace(out); s != "" {
		p.Detail += "\n" + s
	}
	return p
}

func phaseContext(ctx context.Context) Phase {
	p := Phase{ID: "context", Title: "Switch Docker context to orbstack"}
	out, err := runCmd(ctx, "docker", "context", "use", "orbstack")
	if err != nil {
		p.Error = strings.TrimSpace(out)
		if p.Error == "" {
			p.Error = err.Error()
		}
		return p
	}
	p.OK, p.Detail = true, strings.TrimSpace(out)
	if p.Detail == "" {
		p.Detail = "docker context use orbstack"
	}
	return p
}

func phaseCreds(ctx context.Context) Phase {
	p := Phase{ID: "creds", Title: "Fix Docker credential store"}
	home, _ := userHome()
	path := filepath.Join(home, ".docker", "config.json")
	b, err := os.ReadFile(path)
	if err != nil {
		p.OK, p.Skipped, p.Detail = true, true, "no ~/.docker/config.json"
		return p
	}
	var cfg map[string]any
	if json.Unmarshal(b, &cfg) != nil {
		p.OK, p.Skipped, p.Detail = true, true, "config.json not JSON object"
		return p
	}
	store, _ := cfg["credsStore"].(string)
	if store != "desktop" {
		p.OK, p.Skipped, p.Detail = true, true, "credsStore is "+store
		if store == "" {
			p.Detail = "credsStore unset"
		}
		return p
	}
	cfg["credsStore"] = "osxkeychain"
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		p.Error = err.Error()
		return p
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o600); err != nil {
		p.Error = err.Error()
		return p
	}
	p.OK, p.Detail = true, `credsStore "desktop" → "osxkeychain" (re-run docker login if pulls fail)`
	_ = ctx
	return p
}

func phaseStopDesktop(ctx context.Context, rep Report) Phase {
	p := Phase{ID: "stop-desktop", Title: "Stop Docker Desktop"}
	if !rep.DockerDesktopApp {
		p.OK, p.Skipped, p.Detail = true, true, "Docker Desktop not installed"
		return p
	}
	_, _ = runCmd(ctx, "osascript", "-e", `quit app id "com.docker.docker"`)
	uid := strings.TrimSpace(mustOut(ctx, "id", "-u"))
	if uid != "" {
		_, _ = runCmd(ctx, "launchctl", "bootout", "gui/"+uid+"/com.docker.helper")
		_, _ = runCmd(ctx, "launchctl", "disable", "gui/"+uid+"/com.docker.helper")
	}
	p.OK, p.Detail = true, "quit Docker Desktop and disabled com.docker.helper"
	return p
}

func phaseUninstall(ctx context.Context, rep Report) Phase {
	p := Phase{ID: "uninstall-docker", Title: "Uninstall Docker Desktop"}
	if !rep.DockerDesktopApp {
		p.OK, p.Skipped, p.Detail = true, true, "already gone"
		return p
	}
	if _, err := lookPath("brew"); err == nil {
		out, err := runCmd(ctx, "brew", "uninstall", "--cask", "docker")
		if err != nil {
			// Fall through to trash the app bundle if brew does not own it.
			p.Detail = strings.TrimSpace(out)
		} else {
			p.OK, p.Detail = true, "brew uninstall --cask docker"
			return p
		}
	}
	home, _ := userHome()
	for _, path := range []string{
		"/Applications/Docker.app",
		filepath.Join(home, "Applications", "Docker.app"),
	} {
		if !exists(path) {
			continue
		}
		dest := filepath.Join(home, ".Trash", fmt.Sprintf("Docker-%d.app", time.Now().Unix()))
		if err := os.Rename(path, dest); err != nil {
			p.Error = err.Error()
			return p
		}
		p.OK, p.Detail = true, "moved "+path+" to Trash"
		return p
	}
	p.OK, p.Detail = true, "Docker.app not found after brew uninstall"
	return p
}

func phaseVerify(ctx context.Context) Phase {
	p := Phase{ID: "verify", Title: "Verify OrbStack is the active engine"}
	ctxShow := strings.TrimSpace(mustOut(ctx, "docker", "context", "show"))
	if ctxShow != "orbstack" {
		p.Error = "active context is " + ctxShow + ", want orbstack"
		return p
	}
	if _, err := runCmd(ctx, "docker", "info"); err != nil {
		p.Error = "docker info failed against OrbStack"
		return p
	}
	p.OK, p.Detail = true, fmt.Sprintf("context=orbstack; containers=%d images=%d volumes=%d",
		countLines(mustOut(ctx, "docker", "ps", "-a", "-q")),
		countLines(mustOut(ctx, "docker", "images", "-q")),
		countLines(mustOut(ctx, "docker", "volume", "ls", "-q")))
	return p
}
