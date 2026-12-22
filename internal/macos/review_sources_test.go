//go:build !windows

package macos

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReviewSpanishMultipleReasons(t *testing.T) {
	list := "* Etiqueta: macOS 16\nVersión: 16.1, Tamaño: 20GiB, Acción: reiniciar\n* Label: Mystery\nVersion: 15\n* Label: macOS 15\n"
	updates := classifyUpdates(list, Preflight{OS: "15.2", APFSFree: 11 << 30})
	if len(updates) != 3 || updates[0].EstimatedBytes != 20<<30 || strings.Join(updates[0].Reasons, ",") != "major,restart,mdm,owner,ac,space" || updates[1].Kind != "unknown" || updates[2].Kind != "unknown" {
		t.Fatal(updates)
	}
}
func TestReviewSourcesCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ctx, s := WithSources(ctx)
	if a := ReviewAssets(ctx); len(a) != 0 {
		t.Fatal(a)
	}
	if _, status := probeStatus(ctx, "never-run"); status != "cancelled" || !s.Partial {
		t.Fatal(s)
	}
}
func TestReviewHealthFixture(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for name, value := range map[string]string{"pmset": "Now drawing from 'AC Power'", "tmutil": "/backup/" + time.Now().Add(-time.Hour).Format("2006-01-02-150405") + ".backup", "memory_pressure": "System-wide memory free percentage: 80%"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\necho \""+value+"\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	ctx, s := WithSources(context.Background())
	r := Health(ctx, &Inventory{})
	if r["guidance"] != "" || r["battery_present"] != false || s.Partial {
		t.Fatal(r, s)
	}
	if err := os.WriteFile(filepath.Join(dir, "tmutil"), []byte("#!/bin/sh\necho 'permission denied' >&2; exit 1"), 0700); err != nil {
		t.Fatal(err)
	}
	r = Health(ctx, &Inventory{NoBTM: true})
	if r["backup_status"] != "permission_denied" || r["guidance"] == "" || !s.Partial {
		t.Fatal(r, s)
	}
}

func TestReviewAssetsWithExtension(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PATH", home)
	a := App{Bundle: "demo.1", Path: filepath.Join(home, "[Demo].app")}
	b := App{Bundle: "demo.2", Path: filepath.Join(home, "Demo2.app")}
	ext := filepath.Join(a.Path, "Contents", "PlugIns", "Demo.appex", "Contents")
	for _, dir := range []string{ext, filepath.Join(home, "Library", "Group Containers", "group.demo")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(ext, "Info.plist"), `<plist version="1.0"><dict><key>CFBundleIdentifier</key><string>demo.ext</string></dict></plist>`)
	write(filepath.Join(home, "codesign"), `#!/bin/sh
echo '<plist version="1.0"><dict><key>com.apple.security.application-groups</key><array><string>group.demo</string></array></dict></plist>'
`)
	write(filepath.Join(home, "xcrun"), `#!/bin/sh
echo '{"devices":{"R":[{"Name":"Demo","State":"Booted","UDID":"U"}]},"runtimes":[{"Identifier":"R"}]}'
`)
	ctx, s := WithSources(context.Background())
	assets := reviewAssets(ctx, home, []App{b, a})
	if s.Partial || len(assets) != 3 {
		t.Fatal(s, assets)
	}
	for _, a := range assets {
		if !a.Protected {
			t.Fatal(a)
		}
		switch a.Kind {
		case "Group Containers":
			if strings.Join(a.Owners, ",") != "demo.1,demo.2,demo.ext" {
				t.Fatal(a)
			}
		case "runtime":
			if a.Owners[0] != "R" {
				t.Fatal(a)
			}
		case "Demo (Booted)":
			if strings.Join(a.Owners, ",") != "R,U" {
				t.Fatal(a)
			}
		default:
			t.Fatal(a)
		}
	}
}

func TestReviewStartupDomains(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "profiles"), []byte("#!/bin/sh\necho 'MDM enrollment: Yes'"), 0700); err != nil {
		t.Fatal(err)
	}
	inv := &Inventory{Items: []Item{
		{Kind: KindAgent, Label: "example", Enabled: true, KeepAlive: true, Plist: filepath.Join(Home, "Library", "LaunchAgents", "example.plist")},
		{Kind: KindDaemon, Label: "example", System: true, Running: true, Enabled: true},
		{Kind: KindAgent, Label: "foreign", Enabled: true, RunAtLoad: true, Plist: "/Users/another/Library/LaunchAgents/foreign.plist"},
	}}
	for _, partial := range []bool{false, true} {
		inv.NoBTM = partial
		r := Health(context.Background(), inv)
		b, err := json.Marshal(r["startup"])
		if err != nil || strings.Contains(string(b), "omega mac background") || !strings.Contains(string(b), "system/example") || !strings.Contains(string(b), "gui/") {
			t.Fatal(err, string(b))
		}
	}
}

func TestReviewEmptyAndUnavailable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	fixtures := map[string]string{
		"profiles":       "MDM enrollment: No\nEnrolled via DEP: No",
		"sw_vers":        "15.3",
		"pmset":          "AC Power",
		"id":             "demo",
		"dscl":           "GeneratedUID: demo-id",
		"diskutil":       `<plist version="1.0"><dict><key>FilesystemType</key><string>apfs</string><key>APFSContainerFree</key><integer>40000000000</integer></dict></plist>`,
		"softwareupdate": "No new software available.",
	}
	for name, value := range fixtures {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\necho '"+value+"'\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	ctx, s := WithSources(context.Background())
	if r := ReviewUpdates(ctx); s.Partial || r.Updates == nil || len(r.Updates) != 0 {
		t.Fatal(s, r)
	}
	if err := os.WriteFile(filepath.Join(dir, "softwareupdate"), []byte("#!/bin/sh\nexec /bin/sleep 20\n"), 0700); err != nil {
		t.Fatal(err)
	}
	deadline, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	ctx, s = WithSources(deadline)
	start := time.Now()
	if _, status := probeStatus(ctx, "softwareupdate", "--list"); !s.Partial || status != "timeout" || time.Since(start) > 4*time.Second {
		t.Fatal(s)
	}
}

func TestStartupCancellation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for _, cmd := range []string{"sfltool", "codesign"} {
		if err := os.WriteFile(filepath.Join(dir, cmd), []byte("#!/bin/sh\nexec /bin/sleep 15\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "launchctl"), []byte("#!/bin/sh\n/usr/bin/touch "+shellQuote(filepath.Join(dir, "ran"))), 0700); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	_, err := StartupReview(ctx, &UserPolicy{})
	cancel()
	if err == nil {
		t.Fatal("cancelled inventory reported complete")
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
		t.Fatal("probe after cancellation")
	}
	ctx, cancel = context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	reviewAssets(ctx, dir, []App{{Path: dir, Bundle: "demo"}})
	if ctx.Err() == nil || time.Since(start) > 4*time.Second {
		t.Fatal("cancelled probe was not stopped")
	}
}

func TestReviewEmptyListingOnStderr(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for _, message := range []string{"No new software available.", "No hay actualizaciones disponibles."} {
		script := "#!/bin/sh\necho 'Software Update Tool\n\nFinding available software'\necho '" + message + "' >&2\n"
		if err := os.WriteFile(filepath.Join(dir, "softwareupdate"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		ctx, s := WithSources(context.Background())
		list := probe(ctx, "softwareupdate", "--list")
		if s.Partial || !noUpdates(strings.ToLower(list)) || len(classifyUpdates(list, Preflight{})) != 0 {
			t.Fatal(list, s)
		}
	}
}

// Captured on the macOS 26.7.3 runner in Actions run 50981556533.
func TestReviewTahoeListing(t *testing.T) {
	list := `
* Label: Safari27.3.1TahoeAuto-27.3.1
	Title: Safari, Version: 27.3.1, Size: 254666KiB, Recommended: YES,
* Label: macOS Tahoe 26.7.5-25G450
	Title: macOS Tahoe 26.7.5, Version: 26.7.5, Size: 2940709KiB, Recommended: YES, Action: restart,
* Label: macOS 27.3.1-26C91
	Title: macOS 27.3.1, Version: 27.3.1, Size: 11490590KiB, Recommended: YES, Action: restart,
`
	u := classifyUpdates(list, Preflight{OS: "26.7.3", Unmanaged: true, AC: true, VolumeOwner: true, APFSFree: 100 << 30})
	if len(u) != 3 || u[0].Kind != "unknown" || u[0].Deferred == "" || u[1].Kind != "patch" || u[2].Kind != "major" || u[2].EstimatedBytes != 11490590<<10 || strings.Join(u[2].Reasons, ",") != "major,restart" {
		t.Fatal(u)
	}
}

// macOS 27.3, es-ES. Keep Apple's non-breaking space in the original label.
func TestReviewSpanishLocaleListing(t *testing.T) {
	const label = "macOS\u00a027.3.1-26C91"
	const list = "* Label: " + label + "\n\tTitle: macOS\u00a027.3.1, Version: 27.3.1, Size: 3023594KiB, Recommended: YES, Action: restart, "
	u := classifyUpdates(list, Preflight{OS: "27.3", Unmanaged: true, AC: true, VolumeOwner: true, APFSFree: 80 << 30})
	if len(u) != 1 || u[0].Label != label || u[0].Kind != "patch" || u[0].EstimatedBytes != 3023594<<10 || strings.Join(u[0].Reasons, ",") != "restart" {
		t.Fatal(u)
	}
}
