package cli

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/plan"
	"github.com/lcajigasm/omega/internal/quarantine"
	"github.com/spf13/cobra"
)

type nativeManager struct{}

var flatRef = regexp.MustCompile(`^app/[A-Za-z0-9_][A-Za-z0-9._-]*/[A-Za-z0-9_]+/[A-Za-z0-9._-]+$`)
var unitName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_@.-]*\.service$`)
var remoteName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
var commitID = regexp.MustCompile(`^[a-f0-9]{64}$`)

func nativeQuery(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 2 * time.Second
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return "", fmt.Errorf("%s returned no evidence", name)
	}
	return s, nil
}

func nativeArgs(a plan.NativeAction) []string {
	switch a.Kind {
	case "package":
		return []string{"flatpak", "--user", "update", "--noninteractive", "--no-deps", "--no-related", "--commit=" + a.Version, a.Target}
	case "service":
		return []string{"systemctl", "--user", "start", a.Target}
	default:
		return []string{"omega", "config", "set", "telemetry", "off"}
	}
}

func (nativeManager) Inspect(ctx context.Context, kind, target string) (plan.NativeAction, error) {
	a := plan.NativeAction{Kind: kind, Target: target}
	cfg, err := config.Load()
	if err != nil {
		return a, err
	}
	step := kind
	switch kind {
	case "package":
		step = "flatpak"
		if !flatRef.MatchString(target) {
			return a, errors.New("expected installed user app/ID/ARCH/BRANCH")
		}
		remote, e := nativeQuery(ctx, "flatpak", "--user", "info", "--show-origin", target)
		if e != nil {
			return a, e
		}
		if !remoteName.MatchString(remote) {
			return a, errors.New("invalid remote")
		}
		remotes, e := nativeQuery(ctx, "flatpak", "--user", "remotes", "--columns=name,url")
		if e != nil {
			return a, e
		}
		for _, line := range strings.Split(remotes, "\n") {
			if f := strings.Fields(line); len(f) == 2 && f[0] == remote {
				a.Origin = fmt.Sprintf("%s url-sha256=%x", remote, sha256.Sum256([]byte(f[1])))
			}
		}
		if a.Origin == "" {
			return a, errors.New("unknown remote URL")
		}
		a.Current, err = nativeQuery(ctx, "flatpak", "--user", "info", "--show-commit", target)
		if err != nil {
			return a, err
		}
		a.Version, err = nativeQuery(ctx, "flatpak", "--user", "remote-info", "--show-commit", remote, target)
		if err != nil {
			return a, err
		}
		if !commitID.MatchString(a.Version) || !commitID.MatchString(a.Current) {
			return a, errors.New("invalid commit")
		}
		a.Recovery = "manager rollback only if previous commit remains available"
	case "service":
		if !unitName.MatchString(target) {
			return a, errors.New("expected user .service unit")
		}
		body, e := nativeQuery(ctx, "systemctl", "--user", "cat", target)
		if e != nil {
			return a, e
		}
		a.Origin = fmt.Sprintf("systemd --user sha256=%x", sha256.Sum256([]byte(body)))
		a.Current, err = nativeQuery(ctx, "systemctl", "--user", "show", "--property=ActiveState", "--value", target)
		if err != nil {
			return a, err
		}
		if a.Current != "inactive" {
			return a, errors.New("service must be inactive")
		}
		a.Version = "active"
		a.Recovery = "mitigation only (stop service)"
	case "config":
		if target != "telemetry" || cfg.Telemetry != "on" || len(config.UnknownKeys()) != 0 {
			return a, errors.New("requires telemetry=on and known config keys")
		}
		b, e := os.ReadFile(config.Path())
		if e != nil {
			return a, e
		}
		a.Origin = fmt.Sprintf("%s sha256=%x", config.Path(), sha256.Sum256(b))
		a.Current = "on"
		a.Version = "off"
		a.Recovery = "mitigation only (re-enable telemetry, config is rewritten)"
	default:
		return a, errors.New("expected package, service or config")
	}
	if cfg.Skipped(step) || cfg.CommandDenied(strings.Join(nativeArgs(a), " ")) {
		return a, errors.New("action denied by policy")
	}
	a.Policy = step + " allowed, approval=" + cfg.Approval
	return a, ctx.Err()
}

func (nativeManager) Apply(ctx context.Context, a plan.NativeAction) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if a.Kind == "config" {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		cfg.Telemetry = "off"
		return cfg.Save()
	}
	args := nativeArgs(a)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.WaitDelay = 2 * time.Second
	return cmd.Run()
}

func (nativeManager) Completed(ctx context.Context, a plan.NativeAction) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	var value string
	var err error
	switch a.Kind {
	case "package":
		if !flatRef.MatchString(a.Target) {
			return false, errors.New("invalid ref")
		}
		value, err = nativeQuery(ctx, "flatpak", "--user", "info", "--show-commit", a.Target)
	case "service":
		if !unitName.MatchString(a.Target) {
			return false, errors.New("invalid unit")
		}
		value, err = nativeQuery(ctx, "systemctl", "--user", "show", "--property=ActiveState", "--value", a.Target)
	case "config":
		cfg, e := config.Load()
		if e != nil {
			return false, e
		}
		value = cfg.Telemetry
	default:
		return false, errors.New("unknown operation")
	}
	return value == a.Version, err
}

func nativePlanCmd() *cobra.Command {
	var output string
	var jsonOut bool
	c := &cobra.Command{Use: "native package|service|config TARGET", Short: "Plan a Flatpak update, service start or telemetry opt-out", Example: "  omega plan native package app/org.example.App/x86_64/stable\n  omega plan native service example.service\n  omega plan native config telemetry", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := signalContext()
		defer cancel()
		p, err := plan.NewNative(ctx, nativeManager{}, args[0], args[1])
		if err != nil {
			return err
		}
		if output == "" {
			err = p.SaveLatest()
		} else {
			err = p.Save(output)
		}
		if err != nil {
			return err
		}
		if jsonOut {
			return writeVersionedJSON(cmd.OutOrStdout(), schemaPlan, p)
		}
		printNative(cmd.OutOrStdout(), p)
		return nil
	}}
	c.Flags().StringVarP(&output, "output", "o", "", "Plan file")
	c.Flags().BoolVar(&jsonOut, "json", false, "JSON")
	return c
}

func printNative(w io.Writer, p *plan.Plan) {
	a := p.Native
	fmt.Fprintf(w, "%q %q %q → %q\norigin %q\npolicy %q\nrecovery %q\nrun %s\nexpires %v\n", a.Kind, a.Target, a.Current, a.Version, a.Origin, a.Policy, a.Recovery, p.Digest, p.ExpiresAt)
}
func checkReviewedPlan(ctx context.Context, p *plan.Plan) error {
	if p.Native != nil {
		return p.CheckNative(ctx, nativeManager{})
	}
	return quarantine.CheckPlan(ctx, quarantine.DefaultPath(), p)
}
