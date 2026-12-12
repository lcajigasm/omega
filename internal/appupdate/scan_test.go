//go:build darwin

package appupdate

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"

	"github.com/lcajigasm/omega/internal/macos"
)

func TestScanSparkleOutdated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<?xml version="1.0"?><rss><channel><item><title>9.9.9</title>` +
			`<enclosure sparkle:shortVersionString="9.9.9"/></item></channel></rss>`))
	}))
	defer srv.Close()

	home := t.TempDir()
	app := filepath.Join(home, "Applications", "Demo.app")
	mustApp(t, app, map[string]any{
		"CFBundleIdentifier":         "com.example.demo",
		"CFBundleName":               "Demo",
		"CFBundleShortVersionString": "1.0.0",
		"SUFeedURL":                  srv.URL + "/appcast.xml",
	})

	oldList, oldGet, oldBrew, oldGOOS := listApps, httpGet, brewCasks, goos
	defer func() {
		listApps, httpGet, brewCasks, goos = oldList, oldGet, oldBrew, oldGOOS
	}()
	goos = "darwin"
	listApps = func() map[string]macos.App {
		a, ok := macos.ReadApp(app)
		if !ok {
			t.Fatal("ReadApp failed")
		}
		return map[string]macos.App{a.Bundle: a}
	}
	brewCasks = func(context.Context) map[string]bool { return nil }
	httpGet = func(ctx context.Context, url string) ([]byte, error) {
		return defaultHTTPGet(ctx, url)
	}

	rep := Scan(context.Background(), Options{DryRun: true, MaxChecks: 5})
	if len(rep.Outdated) != 1 {
		t.Fatalf("outdated=%d rep=%+v", len(rep.Outdated), rep)
	}
	if rep.Outdated[0].Latest != "9.9.9" || rep.Outdated[0].Source != "sparkle" {
		t.Fatalf("entry: %+v", rep.Outdated[0])
	}
	if !strings.Contains(rep.Outdated[0].Handoff, srv.URL) {
		t.Fatalf("handoff %q", rep.Outdated[0].Handoff)
	}
}

func mustApp(t *testing.T, app string, info map[string]any) {
	t.Helper()
	contents := filepath.Join(app, "Contents")
	if err := os.MkdirAll(contents, 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := plist.Marshal(info, plist.XMLFormat)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}
