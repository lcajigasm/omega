package macos

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ReviewSources is scoped to a single sequential review.
type ReviewSources struct {
	Sources []SourceStatus `json:"sources"`
	Partial bool           `json:"partial"`
}
type SourceStatus struct {
	Source string `json:"source"`
	Status string `json:"status"`
}
type reviewKey struct{}

func WithSources(ctx context.Context) (context.Context, *ReviewSources) {
	s := &ReviewSources{Sources: []SourceStatus{}}
	return context.WithValue(ctx, reviewKey{}, s), s
}
func (s *ReviewSources) Add(name, status string) {
	if status != "ok" && status != "absent" && status != "no_destination" {
		s.Partial = true
	}
	s.Sources = append(s.Sources, SourceStatus{name, status})
}
func source(ctx context.Context, name, status string) {
	if s, ok := ctx.Value(reviewKey{}).(*ReviewSources); ok {
		s.Add(name, status)
	}
}
func probeStatus(ctx context.Context, name string, args ...string) (string, string) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	id := name
	if len(args) > 0 {
		id += " " + args[0]
	}
	if name == "codesign" {
		id += " " + args[len(args)-1]
	}
	status := "ok"
	defer func() { source(ctx, id, status) }()
	if ctx.Err() != nil {
		status = "cancelled"
		return "unknown", status
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = time.Second
	// softwareupdate writes the "no updates" result on stderr even on
	// success. Do not mix diagnostics into plist/JSON from other tools.
	var notices bytes.Buffer
	if name == "softwareupdate" {
		cmd.Stderr = &notices
	}
	b, err := cmd.Output()
	if err == nil && notices.Len() > 0 {
		text := strings.ToLower(notices.String())
		if noUpdates(text) {
			b = append(append(b, '\n'), notices.Bytes()...)
		}
	}
	if err != nil {
		var exit *exec.ExitError
		msg := strings.ToLower(string(b))
		if errors.As(err, &exit) {
			msg += strings.ToLower(string(exit.Stderr))
		}
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			status = "timeout"
		case ctx.Err() != nil:
			status = "cancelled"
		case errors.Is(err, exec.ErrNotFound), os.IsNotExist(err):
			status = "missing_tool"
		case os.IsPermission(err), strings.Contains(msg, "not permitted"), strings.Contains(msg, "permission denied"), strings.Contains(msg, "full disk access"):
			status = "permission_denied"
		case name == "tmutil" && strings.Contains(msg, "no destinations"):
			status = "no_destination"
		default:
			status = "failed"
		}
		return "unknown", status
	}
	v := strings.TrimSpace(string(b))
	if v == "" && name != "codesign" {
		status = "unexpected_output"
		return "unknown", status
	}
	return v, status
}
func probe(ctx context.Context, name string, args ...string) string {
	v, _ := probeStatus(ctx, name, args...)
	return v
}

func sortedAssets(a []Asset) []Asset {
	for i := range a {
		if a[i].Owners == nil {
			a[i].Owners = []string{}
		}
		if a[i].Kind == "Group Containers" {
			sort.Strings(a[i].Owners)
		}
	}
	sort.SliceStable(a, func(i, j int) bool {
		if a[i].Kind != a[j].Kind {
			return a[i].Kind < a[j].Kind
		}
		if a[i].Path != a[j].Path {
			return a[i].Path < a[j].Path
		}
		return strings.Join(a[i].Owners, "/") < strings.Join(a[j].Owners, "/")
	})
	return a
}

// AppCopiesContext visits the same two levels as InstalledApps, checking
// cancellation before opening each bundle and reporting inaccessible roots.
func AppCopiesContext(ctx context.Context) []App {
	var apps []App
	for _, dir := range []string{"/Applications", filepath.Join(Home, "Applications"), "/System/Applications"} {
		if ctx.Err() != nil {
			break
		}
		roots := []string{dir}
		for len(roots) > 0 {
			if ctx.Err() != nil {
				return apps
			}
			root := roots[0]
			roots = roots[1:]
			entries, err := os.ReadDir(root)
			switch {
			case os.IsNotExist(err):
				source(ctx, root, "absent")
			case os.IsPermission(err):
				source(ctx, root, "permission_denied")
			case err != nil:
				source(ctx, root, "failed")
			case root == dir:
				source(ctx, root, "ok")
			}
			for _, e := range entries {
				if ctx.Err() != nil {
					return apps
				}
				p := filepath.Join(root, e.Name())
				if root == dir && e.IsDir() {
					roots = append(roots, p)
				}
				if !strings.HasSuffix(e.Name(), ".app") {
					continue
				}
				if a, ok := ReadApp(p); ok && a.Bundle != "" {
					apps = append(apps, a)
				} else {
					source(ctx, p, "unreadable_bundle")
				}
			}
		}
	}
	return apps
}
