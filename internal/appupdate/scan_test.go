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
	listApps = func(ctx context.Context) map[string]macos.App {
		a, ok := macos.ReadApp(app)
		if !ok {
			t.Fatal("ReadApp failed")
		}
		return map[string]macos.App{a.Bundle: a}
	}
	brewCasks = func(context.Context) caskIndex { return nil }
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

func TestChannelsAndBlocks(t *testing.T) {
	b := []byte(`<rss><channel><item><channel>beta</channel><shortVersionString>5</shortVersionString><enclosure sparkle:edSignature="abc"/></item><item><shortVersionString>4</shortVersionString><minimumSystemVersion>15</minimumSystemVersion></item></channel></rss>`)
	for channel, want := range map[string]string{"stable": "4", "beta": "5"} {
		r, err := parseSparkle(b, channel)
		if err != nil || r.Version != want {
			t.Fatal(channel, r, err)
		}
	}
	if r, _ := parseSparkle(b, "beta"); r.Signature != "ed25519" {
		t.Fatalf("beta signature %+v", r)
	}
	if r, _ := parseSparkle(b, "stable"); r.Signature != "none" || r.MinOS != "15" {
		t.Fatalf("stable %+v", r)
	}
	if _, err := parseSparkle(b[:len(b)-4], "stable"); err == nil {
		t.Fatal("truncated release")
	}
	ok := blockInput{Entry: Entry{Signed: true, Team: "A", MinimumOS: "15", UpdateSignature: "ed25519"}, System: "16"}
	cases := map[string]func(*blockInput){
		"identity changed": func(in *blockInput) { in.RemoteTeam = "B" },
		"running":          func(in *blockInput) { in.Open = true },
		"incomplete or":    func(in *blockInput) { in.Incomplete = true },
		"incomplete download": func(in *blockInput) {
			in.Partial, in.Open = true, true // the partial download is named first
		},
		"requires macOS 15": func(in *blockInput) { in.System = "14.6" },
		"HTTPS":             func(in *blockInput) { in.Insecure = true },
		"EdDSA":             func(in *blockInput) { in.NeedsEdDSA, in.UpdateSignature = true, "none" },
		"unverified":        func(in *blockInput) { in.Signed = false },
		"process status":    func(in *blockInput) { in.Unknown = true },
		"report only":       func(*blockInput) {},
	}
	for want, change := range cases {
		in := ok
		change(&in)
		reason := blockReason(in)
		if !strings.Contains(reason, want) {
			t.Errorf("%s: %q", want, reason)
		}
		if want != "report only" && !strings.Contains(reason, "installed copy is kept") {
			t.Errorf("%s does not say the working copy is kept: %q", want, reason)
		}
	}
	// Identity outranks every convenience reason.
	in := ok
	in.RemoteTeam, in.Open, in.Partial = "B", true, true
	if r := blockReason(in); !strings.Contains(r, "identity changed (A → B)") {
		t.Fatal(r)
	}
}

func TestDuplicateOwner(t *testing.T) {
	old := execCombined
	defer func() { execCombined = old }()
	execCombined = func(context.Context, string, ...string) (string, error) { return "pkgid: vendor", nil }
	dir := t.TempDir()
	a := macos.App{Bundle: "vendor.demo", Path: filepath.Join(dir, "Demo.app")}
	o := ownership(context.Background(), a, []string{a.Path, filepath.Join(dir, "Other", "Demo.app")}, "sparkle", caskIndex{"demo": {"/opt/homebrew"}})
	if o.Owner != "choose manually" || len(o.Candidates) != 2 {
		t.Fatal(o)
	}
}

func TestOwnershipSources(t *testing.T) {
	old := execCombined
	defer func() { execCombined = old }()
	receipt := ""
	execCombined = func(context.Context, string, ...string) (string, error) {
		if receipt == "" {
			return "", os.ErrNotExist
		}
		return receipt, nil
	}
	dir := t.TempDir()
	mas := filepath.Join(dir, "Store.app")
	if err := os.MkdirAll(filepath.Join(mas, "Contents", "_MASReceipt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mas, "Contents", "_MASReceipt", "receipt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	one := func(path string) []string { return []string{path} }
	cases := []struct {
		name, path, src, receipt, want string
		casks                          caskIndex
		candidates                     int
	}{
		{name: "app store", path: mas, want: "app-store"},
		{name: "arm brew", path: filepath.Join(dir, "Brewed.app"), casks: caskIndex{"brewed.app": {"/opt/homebrew"}}, want: "homebrew"},
		{name: "brew wins over sparkle", path: filepath.Join(dir, "Both.app"), src: "sparkle", casks: caskIndex{"both": {"/usr/local"}}, want: "homebrew"},
		{name: "intel and arm brew", path: filepath.Join(dir, "Twice.app"), casks: caskIndex{"twice": {"/opt/homebrew", "/usr/local"}}, want: "choose manually", candidates: 2},
		{name: "store and brew", path: mas, casks: caskIndex{"store": {"/opt/homebrew"}}, want: "choose manually", candidates: 2},
		{name: "macports", path: "/Applications/MacPorts/Ports.app", want: "macports"},
		{name: "installer receipt", path: filepath.Join(dir, "Pkg.app"), receipt: "pkgid: com.vendor.pkg", want: "installer-receipt"},
		{name: "self updater", path: filepath.Join(dir, "Self.app"), src: "sparkle", want: "sparkle"},
		{name: "nobody", path: filepath.Join(dir, "Loose.app"), want: "unknown"},
	}
	for _, c := range cases {
		receipt = c.receipt
		o := ownership(context.Background(), macos.App{Bundle: "b." + c.name, Path: c.path}, one(c.path), c.src, c.casks)
		if o.Owner != c.want || len(o.Candidates) != c.candidates {
			t.Errorf("%s: %+v", c.name, o)
		}
	}
}

// Caskroom fixtures for both prefixes: the index knows which prefix (and
// so which architecture) installed each cask and the app it ships.
func TestCaskIndexPerPrefix(t *testing.T) {
	arm, intel := filepath.Join(t.TempDir(), "opt", "homebrew"), filepath.Join(t.TempDir(), "usr", "local")
	writeCask := func(root, token, app string) {
		meta := filepath.Join(root, "Caskroom", token, ".metadata", "1.0", "20240101", "Casks")
		if err := os.MkdirAll(meta, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(meta, token+".json"), []byte(`{"artifacts":[{"app":["`+app+`"]}]}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeCask(arm, "visual-studio-code", "Visual Studio Code.app")
	writeCask(intel, "visual-studio-code", "Visual Studio Code.app")
	writeCask(intel, "old-tool", "Old Tool.app")
	oldPrefixes := brewPrefixes
	defer func() { brewPrefixes = oldPrefixes }()
	brewPrefixes = []string{arm, intel}
	idx := brewCaskIndex(context.Background())
	binary, err := os.ReadFile("/usr/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	copies := []string{filepath.Join(arm, "Visual Studio Code.app"), filepath.Join(intel, "Visual Studio Code.app")}
	for _, path := range copies {
		mustApp(t, path, map[string]any{"CFBundleIdentifier": "org.example.demo", "CFBundleExecutable": "demo"})
		dir := filepath.Join(path, "Contents", "MacOS")
		if err = os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "demo"), binary, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range copies {
		o := ownership(t.Context(), macos.App{Bundle: "org.example.demo", Path: path}, copies, "sparkle", idx)
		evidence := strings.Join(o.Evidence, " ")
		if o.Path != path || len(o.Architectures) == 0 || o.Owner != "choose manually" || len(o.Candidates) != 2 || !strings.Contains(evidence, arm+" (arm64)") || !strings.Contains(evidence, intel+" (x86_64)") {
			t.Fatal(o)
		}
	}
	if got := idx.owners("/Applications/Visual Studio Code.app"); len(got) != 2 {
		t.Fatalf("vscode owners %v", got)
	}
	if got := idx.owners("/Applications/Old Tool.app"); len(got) != 1 || got[0] != intel {
		t.Fatalf("old tool owners %v", got)
	}
	if idx.count(arm) != 1 || idx.count(intel) != 2 {
		t.Fatalf("counts %d %d", idx.count(arm), idx.count(intel))
	}
	if brewArch(arm) != "arm64" || brewArch("/usr/local") != "x86_64" {
		t.Fatal("arch")
	}
}

func TestCaskStagedLinks(t *testing.T) {
	old := brewPrefixes
	defer func() { brewPrefixes = old }()
	brewPrefixes = []string{filepath.Join(t.TempDir(), "opt/homebrew"), filepath.Join(t.TempDir(), "usr/local")}
	for _, prefix := range brewPrefixes {
		dir := filepath.Join(prefix, "Caskroom", "omega-fixture", "1.0")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(prefix, "omega-test", "OmegaFixture.app"), filepath.Join(dir, "OmegaFixture.app")); err != nil {
			t.Fatal(err)
		}
	}
	if owners := brewCaskIndex(t.Context()).owners("/Applications/OmegaFixture.app"); len(owners) != 2 {
		t.Fatal(owners)
	}
}

func TestPartialDownloadFixtures(t *testing.T) {
	home := t.TempDir()
	oldHome := homeDir
	defer func() { homeDir = oldHome }()
	homeDir = func() string { return home }
	app := macos.App{Bundle: "com.example.demo", Path: "/Applications/Demo App.app"}
	if partialDownload(app) {
		t.Fatal("clean home reported a partial download")
	}
	sparkle := filepath.Join(home, "Library", "Caches", app.Bundle, "org.sparkle-project.Sparkle", "PersistentDownloads", "x")
	if err := os.MkdirAll(sparkle, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sparkle, "Demo.zip"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if partialDownload(app) {
		t.Fatal("a finished Sparkle download is not partial")
	}
	if err := os.WriteFile(filepath.Join(sparkle, "Demo.zip.download"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !partialDownload(app) {
		t.Fatal("Sparkle partial download missed")
	}
	other := macos.App{Bundle: "com.example.other", Path: "/Applications/Demo App.app"}
	if err := os.MkdirAll(filepath.Join(home, "Downloads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "Downloads", "demo-app-2.0.dmg.crdownload"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !partialDownload(other) {
		t.Fatal("browser partial download missed")
	}
}

// A GitHub app on the beta channel gets the newest prerelease; drafts are
// never offered and stable keeps /releases/latest.
func TestGitHubChannels(t *testing.T) {
	oldGet := httpGet
	defer func() { httpGet = oldGet }()
	var asked []string
	httpGet = func(_ context.Context, u string) ([]byte, error) {
		asked = append(asked, u)
		if strings.HasSuffix(u, "/latest") {
			return []byte(`{"tag_name":"v2.0.0"}`), nil
		}
		return []byte(`[{"tag_name":"v3.0.0","draft":true},{"tag_name":"v2.1.0-beta.1","prerelease":true},{"tag_name":"v2.0.0"}]`), nil
	}
	m := feedMeta{Owner: "o", Repo: "r"}
	stable, err := release(context.Background(), "github", m, "stable")
	if err != nil || stable.Version != "2.0.0" || stable.Signature != "github-release" {
		t.Fatal(stable, err)
	}
	beta, err := release(context.Background(), "github", m, "beta")
	if err != nil || beta.Version != "2.1.0-beta.1" {
		t.Fatal(beta, err)
	}
	if provenance("github", m) != "github.com/o/r" || provenance("sparkle", feedMeta{URL: "https://u:p@example.org/a.xml?k=1"}) != "https://example.org" {
		t.Fatal("provenance")
	}
}

// End to end on a fixture app: an identity change in the feed and an open
// app are reported, the update stays a handoff and the entry explains why.
func TestScanBlocksIdentityChange(t *testing.T) {
	home := t.TempDir()
	app := filepath.Join(home, "Applications", "Demo.app")
	mustApp(t, app, map[string]any{
		"CFBundleIdentifier":         "com.example.demo",
		"CFBundleShortVersionString": "1.0.0",
		"SUFeedURL":                  "https://updates.example.org/appcast.xml",
		"SUPublicEDKey":              "key",
	})
	oldList, oldGet, oldBrew, oldExec, oldHome := listApps, httpGet, brewCasks, execCombined, homeDir
	defer func() {
		listApps, httpGet, brewCasks, execCombined, homeDir = oldList, oldGet, oldBrew, oldExec, oldHome
	}()
	homeDir = func() string { return home }
	listApps = func(ctx context.Context) map[string]macos.App {
		a, _ := macos.ReadApp(app)
		return map[string]macos.App{a.Path: a}
	}
	brewCasks = func(context.Context) caskIndex { return caskIndex{} }
	execCombined = func(_ context.Context, name string, args ...string) (string, error) {
		switch name {
		case "codesign":
			return "TeamIdentifier=AAAA\n", nil
		case "ps":
			return app + "/Contents/MacOS/Demo\n", nil
		case "sw_vers":
			return "15.1\n", nil
		}
		return "", os.ErrNotExist
	}
	httpGet = func(context.Context, string) ([]byte, error) {
		return []byte(`<rss><channel><item><shortVersionString>2.0.0</shortVersionString><teamIdentifier>BBBB</teamIdentifier><enclosure sparkle:edSignature="sig"/></item></channel></rss>`), nil
	}
	rep := Scan(context.Background(), Options{})
	if len(rep.Outdated) != 1 {
		t.Fatalf("%+v", rep)
	}
	e := rep.Outdated[0]
	if !strings.Contains(e.Blocked, "identity changed (AAAA → BBBB)") || !strings.Contains(e.Handoff, "installed copy is kept") ||
		e.Provenance != "https://updates.example.org" || e.UpdateSignature != "ed25519" || e.RemoteTeam != "BBBB" {
		t.Fatalf("%+v", e)
	}
	if len(rep.Apps) != 1 || rep.Apps[0].Owner != "sparkle" {
		t.Fatalf("ownership %+v", rep.Apps)
	}
}

func TestHostedManagers(t *testing.T) {
	if os.Getenv("OMEGA_HOSTED_MANAGERS") != "1" {
		t.Skip("requires disposable Homebrew and MacPorts installations")
	}
	casks := brewCaskIndex(t.Context())
	copies := []string{"/opt/homebrew/omega-test/OmegaFixture.app", "/usr/local/omega-test/OmegaFixture.app"}
	for _, path := range copies {
		o := ownership(t.Context(), macos.App{Bundle: "org.omega.fixture", Path: path}, copies, "sparkle", casks)
		if len(o.Architectures) == 0 || len(casks.owners(path)) != 2 || o.Owner != "choose manually" || len(o.Candidates) != 2 {
			t.Errorf("missing ownership evidence: %+v", o)
		}
	}
	app := macos.App{Bundle: "org.omega.receipt", Path: "/opt/local/share/omega-receipt/Receipt.app"}
	o := ownership(t.Context(), app, []string{app.Path}, "", casks)
	if o.Owner != "macports" || !strings.Contains(strings.Join(o.Evidence, " "), "omega-receipt") {
		t.Fatal(o)
	}
}
