//go:build darwin

package appupdate

import (
	"context"
	"debug/macho"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"howett.net/plist"

	"github.com/lcajigasm/omega/internal/macos"
)

var (
	listApps = func(ctx context.Context) map[string]macos.App {
		m := map[string]macos.App{}
		for _, a := range macos.AppCopiesContext(ctx) {
			m[a.Path] = a
		}
		return m
	}
	httpGet      = defaultHTTPGet
	brewCasks    = brewCaskIndex
	brewPrefixes = []string{"/opt/homebrew", "/usr/local"}
	homeDir      = func() string { return macos.Home }
	rosettaPath  = "/Library/Apple/usr/libexec/oah/libRosettaRuntime"
	execCombined = func(ctx context.Context, name string, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, name, args...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
)

func defaultHTTPGet(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "omega-appupdate/1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	const maxBody = 2 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if len(b) > maxBody {
		return nil, fmt.Errorf("metadata exceeds size limit")
	}
	return b, err
}

func scanPlatform(ctx context.Context, opt Options, rep Report) Report {
	casks := brewCasks(ctx)
	for _, root := range brewPrefixes {
		if _, err := os.Stat(root + "/bin/brew"); err == nil {
			rep.BrewRoots = append(rep.BrewRoots, root)
			rep.Brews = append(rep.Brews, BrewRoot{Path: root, Arch: brewArch(root), Casks: casks.count(root)})
		}
	}
	arches := map[string]bool{}
	for _, b := range rep.Brews {
		arches[b.Arch] = true
	}
	rep.MixedBrew = len(arches) > 1
	_, err := execCombined(ctx, "pkgutil", "--pkg-info", "com.apple.pkg.RosettaUpdateAuto")
	rep.RosettaReceipt = err == nil
	_, statErr := os.Stat(rosettaPath)
	rep.Rosetta = rep.RosettaReceipt || statErr == nil
	apps := listApps(ctx)
	copies := map[string][]string{}
	var paths []string
	for path, a := range apps {
		copies[a.Bundle] = append(copies[a.Bundle], a.Path)
		paths = append(paths, path)
	}
	for _, list := range copies {
		sort.Strings(list)
	}
	sort.Strings(paths)
	running, psErr := execCombined(ctx, "ps", "-axo", "comm=")
	system, _ := execCombined(ctx, "sw_vers", "-productVersion")
	checks := 0
	for _, path := range paths {
		app := apps[path]
		if ctx.Err() != nil {
			rep.Limitation = ctx.Err().Error()
			break
		}
		if strings.HasPrefix(app.Path, "/System/Applications/") {
			continue
		}
		rep.Scanned++
		src, meta := detectFeed(app.Path)
		o := ownership(ctx, app, copies[app.Bundle], src, casks)
		rep.Apps = append(rep.Apps, o)
		if opt.OwnershipOnly || src == "" {
			continue
		}
		rep.Feeds++
		inst := installedVersion(app.Path)
		ent := Entry{Name: app.Name, Bundle: app.Bundle, Path: app.Path, Installed: inst, Source: src, Channel: opt.Channel}
		if o.Owner != src {
			ent.Note = "owner: " + o.Owner
			rep.Unverified = append(rep.Unverified, ent)
			continue
		}
		if checks >= opt.MaxChecks {
			ent.Note = "feed check limit reached"
			rep.Unverified = append(rep.Unverified, ent)
			continue
		}
		checks++
		ent.Handoff = handoffFor(app.Path, src, meta)
		ent.Provenance = provenance(src, meta)
		sig, _ := execCombined(ctx, "codesign", "-dv", "--verbose=4", app.Path)
		ent.Team = teamID(sig)
		_, verify := execCombined(ctx, "codesign", "--verify", "--strict", app.Path)
		ent.Signed = verify == nil
		rel, err := release(ctx, src, meta, opt.Channel)
		latest := rel.Version
		ent.MinimumOS, ent.RemoteTeam, ent.UpdateSignature = rel.MinOS, rel.Team, rel.Signature
		ent.Blocked = blockReason(blockInput{
			Entry:      ent,
			System:     strings.TrimSpace(system),
			Open:       strings.Contains(running, app.Path+"/"),
			Unknown:    psErr != nil,
			Incomplete: err != nil || latest == "",
			Insecure:   strings.HasPrefix(strings.ToLower(meta.URL), "http://"),
			NeedsEdDSA: meta.EdKey,
			Partial:    partialDownload(app),
		})
		if err != nil || latest == "" {
			if err != nil {
				ent.Note = err.Error()
			} else {
				ent.Note = "could not read remote version"
			}
			rep.Unverified = append(rep.Unverified, ent)
			continue
		}
		if !strings.HasPrefix(ent.Blocked, "report only:") {
			ent.Handoff += " · " + ent.Blocked
		}
		ent.Latest = latest
		if inst != "" && !versionOlder(inst, latest) {
			rep.Current = append(rep.Current, ent)
			continue
		}
		if inst == "" {
			ent.Note = "installed version unknown"
			rep.Unverified = append(rep.Unverified, ent)
			continue
		}
		ent.Outdated = true
		rep.Outdated = append(rep.Outdated, ent)
	}
	return rep
}

func installedVersion(appPath string) string {
	data, err := os.ReadFile(filepath.Join(appPath, "Contents", "Info.plist"))
	if err != nil {
		return ""
	}
	var info map[string]any
	if _, err := plist.Unmarshal(data, &info); err != nil {
		return ""
	}
	if v := asString(info["CFBundleShortVersionString"]); v != "" {
		return v
	}
	return asString(info["CFBundleVersion"])
}

type feedMeta struct {
	URL   string
	Owner string
	Repo  string
	EdKey bool // the app pins a Sparkle EdDSA key (SUPublicEDKey)
}

func detectFeed(appPath string) (source string, meta feedMeta) {
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if data, err := os.ReadFile(plistPath); err == nil {
		var info map[string]any
		if _, err := plist.Unmarshal(data, &info); err == nil {
			if u := asString(info["SUFeedURL"]); u != "" {
				return "sparkle", feedMeta{URL: u, EdKey: asString(info["SUPublicEDKey"]) != ""}
			}
		}
	}
	yml := filepath.Join(appPath, "Contents", "Resources", "app-update.yml")
	if b, err := os.ReadFile(yml); err == nil {
		text := string(b)
		owner := yamlField(text, "owner")
		repo := yamlField(text, "repo")
		provider := strings.ToLower(yamlField(text, "provider"))
		if owner != "" && repo != "" && (provider == "github" || provider == "") {
			return "github", feedMeta{Owner: owner, Repo: repo}
		}
		return "electron", feedMeta{URL: strings.TrimSpace(text)}
	}
	return "", meta
}

var yamlFieldRe = regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9_-]+):\s*([^\n#]+)`)

func yamlField(body, key string) string {
	for _, m := range yamlFieldRe.FindAllStringSubmatch(body, -1) {
		if len(m) == 3 && strings.EqualFold(m[1], key) {
			return strings.Trim(strings.TrimSpace(m[2]), `"'`)
		}
	}
	return ""
}

func handoffFor(_ string, source string, meta feedMeta) string {
	switch source {
	case "sparkle":
		if meta.URL != "" {
			return meta.URL
		}
	case "github":
		if meta.Owner != "" && meta.Repo != "" {
			return "https://github.com/" + meta.Owner + "/" + meta.Repo + "/releases/latest"
		}
	}
	return "use the app's Check for Updates menu"
}

// releaseInfo is what a feed says about the newest update on a channel.
type releaseInfo struct {
	Version   string
	MinOS     string
	Team      string
	Signature string // ed25519 | dsa | none | github-release
}

func release(ctx context.Context, src string, m feedMeta, channel string) (releaseInfo, error) {
	switch src {
	case "github":
		return githubRelease(ctx, m, channel)
	case "sparkle":
		b, err := httpGet(ctx, m.URL)
		if err != nil {
			return releaseInfo{}, err
		}
		return parseSparkle(b, channel)
	}
	return releaseInfo{}, fmt.Errorf("unsupported feed or channel")
}

// githubRelease reads the latest release; on the beta channel the newest
// one, prereleases included. Drafts are never offered.
func githubRelease(ctx context.Context, m feedMeta, channel string) (releaseInfo, error) {
	type rel struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	base := "https://api.github.com/repos/" + m.Owner + "/" + m.Repo + "/releases"
	if channel == "stable" {
		b, err := httpGet(ctx, base+"/latest")
		if err != nil {
			return releaseInfo{}, err
		}
		var v rel
		if err := json.Unmarshal(b, &v); err != nil {
			return releaseInfo{}, err
		}
		return releaseInfo{Version: strings.TrimPrefix(v.Tag, "v"), Signature: "github-release"}, nil
	}
	b, err := httpGet(ctx, base+"?per_page=10")
	if err != nil {
		return releaseInfo{}, err
	}
	var list []rel
	if err := json.Unmarshal(b, &list); err != nil {
		return releaseInfo{}, err
	}
	for _, v := range list {
		if !v.Draft && v.Tag != "" {
			return releaseInfo{Version: strings.TrimPrefix(v.Tag, "v"), Signature: "github-release"}, nil
		}
	}
	return releaseInfo{}, fmt.Errorf("no release for %s", channel)
}

func parseSparkle(b []byte, channel string) (releaseInfo, error) {
	var rss struct {
		Items []struct {
			Channel   string `xml:"channel"`
			Short     string `xml:"shortVersionString"`
			Version   string `xml:"version"`
			Min       string `xml:"minimumSystemVersion"`
			Team      string `xml:"teamIdentifier"`
			Enclosure struct {
				Short   string `xml:"shortVersionString,attr"`
				Version string `xml:"version,attr"`
				Ed      string `xml:"edSignature,attr"`
				DSA     string `xml:"dsaSignature,attr"`
			} `xml:"enclosure"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(b, &rss); err != nil {
		return releaseInfo{}, err
	}
	for _, it := range rss.Items {
		if it.Channel == "" {
			it.Channel = "stable"
		}
		// The beta channel also sees stable releases, as Sparkle does.
		if it.Channel != channel && !(channel == "beta" && it.Channel == "stable") {
			continue
		}
		sig := "none"
		switch {
		case it.Enclosure.Ed != "":
			sig = "ed25519"
		case it.Enclosure.DSA != "":
			sig = "dsa"
		}
		for _, v := range []string{it.Short, it.Enclosure.Short, it.Version, it.Enclosure.Version} {
			if v != "" {
				return releaseInfo{Version: v, MinOS: it.Min, Team: it.Team, Signature: sig}, nil
			}
		}
	}
	return releaseInfo{}, fmt.Errorf("no release for %s", channel)
}

// provenance says where an update would come from, without credentials or
// query strings.
func provenance(src string, m feedMeta) string {
	switch src {
	case "github":
		return "github.com/" + m.Owner + "/" + m.Repo
	case "sparkle":
		if u, err := url.Parse(m.URL); err == nil && u.Host != "" {
			return u.Scheme + "://" + u.Host
		}
	}
	return src
}

// caskIndex maps a cask token, and the app bundle a cask installs, to the
// Homebrew prefixes that claim it.
type caskIndex map[string][]string

func (c caskIndex) add(key, root string) {
	key = strings.ToLower(strings.TrimSpace(key))
	if key == "" {
		return
	}
	for _, r := range c[key] {
		if r == root {
			return
		}
	}
	c[key] = append(c[key], root)
}

func (c caskIndex) count(root string) int {
	n := 0
	for key, roots := range c {
		if strings.HasSuffix(key, ".app") {
			continue
		}
		for _, r := range roots {
			if r == root {
				n++
			}
		}
	}
	return n
}

// owners lists the prefixes whose casks install this app.
func (c caskIndex) owners(appPath string) []string {
	base := filepath.Base(appPath)
	name := strings.ToLower(strings.TrimSuffix(base, ".app"))
	seen := map[string]bool{}
	var out []string
	for _, key := range []string{strings.ToLower(base), name, strings.ReplaceAll(name, " ", "-")} {
		for _, r := range c[key] {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	sort.Strings(out)
	return out
}

var caskAppRe = regexp.MustCompile(`["']([^"'/\\]+\.app)["']`)

// brewCaskIndex reads each prefix's Caskroom without running brew: the
// token directories and the app names the installed cask files declare.
// It falls back to `brew list --cask` when no Caskroom can be read.
func brewCaskIndex(ctx context.Context) caskIndex {
	idx := caskIndex{}
	found := false
	for _, root := range brewPrefixes {
		room := filepath.Join(root, "Caskroom")
		tokens, err := os.ReadDir(room)
		if err != nil {
			continue
		}
		found = true
		for _, t := range tokens {
			if ctx.Err() != nil {
				return idx
			}
			if !t.IsDir() || strings.HasPrefix(t.Name(), ".") {
				continue
			}
			idx.add(t.Name(), root)
			// A staged cask can have a token unrelated to its app name.
			// Inspect link names without opening any application or target.
			roomPath := filepath.Join(room, t.Name())
			versions, _ := os.ReadDir(roomPath)
			for _, version := range versions {
				if !version.IsDir() || strings.HasPrefix(version.Name(), ".") {
					continue
				}
				entries, _ := os.ReadDir(filepath.Join(roomPath, version.Name()))
				for _, entry := range entries {
					if entry.Type()&os.ModeSymlink != 0 && strings.HasSuffix(strings.ToLower(entry.Name()), ".app") {
						idx.add(entry.Name(), root)
					}
				}
			}
			files, _ := filepath.Glob(filepath.Join(room, t.Name(), ".metadata", "*", "*", "Casks", "*"))
			for _, f := range files {
				b, err := readSmall(f, 1<<20)
				if err != nil {
					continue
				}
				for _, m := range caskAppRe.FindAllStringSubmatch(string(b), -1) {
					idx.add(m[1], root)
				}
			}
		}
	}
	if found {
		return idx
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for _, root := range brewPrefixes {
		b, err := execCombined(ctx, filepath.Join(root, "bin", "brew"), "list", "--cask", "-1")
		if err != nil {
			continue
		}
		for _, name := range strings.Fields(b) {
			idx.add(name, root)
		}
	}
	return idx
}

func readSmall(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, limit))
}

// brewArch tells the native prefix from the Intel one. /opt/homebrew is
// only used by Apple silicon installs; /usr/local is Intel (native on an
// Intel Mac, under Rosetta on Apple silicon).
func brewArch(root string) string {
	if root == "/opt/homebrew" || strings.HasSuffix(root, "/opt/homebrew") {
		return "arm64"
	}
	return "x86_64"
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

// ownership decides who updates an app copy. Store receipts, Homebrew
// casks (per prefix), MacPorts and installer receipts are managers; an
// in-app updater (Sparkle, Electron, GitHub) owns only apps nobody else
// manages. Two managers, two Homebrew prefixes or two copies of one bundle
// leave the choice to the user.
func ownership(ctx context.Context, a macos.App, copies []string, src string, casks caskIndex) Ownership {
	o := Ownership{Architectures: bundleArchitectures(a.Path), Bundle: a.Bundle, Path: a.Path, Owner: "unknown"}
	var managers []string
	if _, err := os.Stat(filepath.Join(a.Path, "Contents/_MASReceipt/receipt")); err == nil {
		managers = append(managers, "app-store")
	}
	brews := casks.owners(a.Path)
	for _, root := range brews {
		managers = append(managers, "homebrew")
		o.Evidence = append(o.Evidence, "homebrew:"+root+" ("+brewArch(root)+")")
	}
	portOwner := strings.HasPrefix(a.Path, "/Applications/MacPorts/")
	if _, err := os.Stat("/opt/local/bin/port"); err == nil {
		path := filepath.Join(a.Path, "Contents/Info.plist")
		if output, err := execCombined(ctx, "/opt/local/bin/port", "provides", path); err == nil && strings.Contains(output, path+" is provided by: ") {
			portOwner = true
			o.Evidence = append(o.Evidence, strings.TrimSpace(output))
		}
	}
	if portOwner {
		managers = append(managers, "macports")
	}
	receipts, err := execCombined(ctx, "pkgutil", "--file-info", filepath.Join(a.Path, "Contents/Info.plist"))
	if err == nil {
		for _, line := range strings.Split(receipts, "\n") {
			if strings.Contains(line, "pkgid:") {
				o.Evidence = append(o.Evidence, strings.TrimSpace(line))
			}
		}
	}
	hasReceipt := false
	for _, e := range o.Evidence {
		if strings.HasPrefix(e, "pkgid:") {
			hasReceipt = true
		}
	}
	if hasReceipt && len(managers) == 0 && src == "" {
		managers = append(managers, "installer-receipt")
	}
	o.Evidence = append(o.Evidence, managers...)
	if src != "" {
		o.Evidence = append(o.Evidence, src)
		o.Owner = src
	}
	switch {
	case len(copies) > 1:
		o.Owner = "choose manually"
		o.Evidence = append(o.Evidence, fmt.Sprintf("%d copies of %s", len(copies), a.Bundle))
		o.Candidates = append([]string(nil), copies...)
	case len(brews) > 1:
		o.Owner = "choose manually"
		o.Evidence = append(o.Evidence, "claimed by Intel and Apple silicon Homebrew")
		o.Candidates = brews
	case len(managers) > 1:
		o.Owner = "choose manually"
		o.Candidates = managers
	case len(managers) == 1:
		o.Owner = managers[0]
	}
	return o
}

// partialDownload reports an interrupted download of this app: a Sparkle
// cache entry or a browser download that never finished.
func partialDownload(a macos.App) bool {
	home := homeDir()
	if home == "" {
		return false
	}
	partial := func(name string) bool {
		n := strings.ToLower(name)
		for _, suffix := range []string{".download", ".part", ".partial", ".crdownload", ".tmp"} {
			if strings.HasSuffix(n, suffix) {
				return true
			}
		}
		return false
	}
	if a.Bundle != "" {
		root := filepath.Join(home, "Library", "Caches", a.Bundle, "org.sparkle-project.Sparkle")
		hit := false
		_ = filepath.WalkDir(root, func(_ string, d os.DirEntry, err error) error {
			if err != nil || hit {
				return filepath.SkipDir
			}
			if partial(d.Name()) {
				hit = true
				return filepath.SkipAll
			}
			return nil
		})
		if hit {
			return true
		}
	}
	name := strings.ToLower(strings.TrimSuffix(filepath.Base(a.Path), ".app"))
	if name == "" {
		return false
	}
	entries, _ := os.ReadDir(filepath.Join(home, "Downloads"))
	for _, e := range entries {
		n := strings.ToLower(e.Name())
		if partial(n) && (strings.HasPrefix(n, name) || strings.HasPrefix(n, strings.ReplaceAll(name, " ", "-"))) {
			return true
		}
	}
	return false
}

func teamID(sig string) string {
	for _, line := range strings.Split(sig, "\n") {
		if team, ok := strings.CutPrefix(line, "TeamIdentifier="); ok && team != "not set" {
			return team
		}
	}
	return ""
}

type blockInput struct {
	Entry
	System     string // installed macOS version
	Open       bool   // the app is running
	Unknown    bool   // running processes could not be listed
	Incomplete bool   // the feed could not be read or named no version
	Insecure   bool   // the feed is plain http
	NeedsEdDSA bool   // the app pins a Sparkle EdDSA key
	Partial    bool   // an interrupted download of the app is on disk
}

const keep = ": the installed copy is kept"

// blockReason explains why an update must wait. The first reason that
// applies wins; identity and integrity come before convenience.
func blockReason(in blockInput) string {
	e := in.Entry
	switch {
	case in.Incomplete:
		return "incomplete or unavailable metadata" + keep + "; check again later"
	case in.Insecure:
		return "update feed is not served over HTTPS" + keep + "; update from the developer's site"
	case in.RemoteTeam != "" && e.Team != "" && in.RemoteTeam != e.Team:
		return "developer identity changed (" + e.Team + " → " + in.RemoteTeam + ")" + keep + "; confirm the new developer before updating"
	case in.NeedsEdDSA && e.UpdateSignature != "ed25519":
		return "update not signed with the app's EdDSA key" + keep
	case !e.Signed || e.Team == "":
		return "installed signing identity unverified" + keep + "; reinstall from the developer if codesign fails"
	case in.Partial:
		return "incomplete download found" + keep + "; finish or delete the partial download first"
	case in.Open:
		return "application running" + keep + "; quit it before updating"
	case in.Unknown:
		return "process status unavailable" + keep + "; make sure the app is closed"
	case e.MinimumOS != "" && in.System != "" && versionOlder(in.System, e.MinimumOS):
		return "requires macOS " + e.MinimumOS + " (this Mac runs " + in.System + ")" + keep
	default:
		return "report only: verify downloaded signature and identity in the app updater"
	}
}

// Read the Mach-O headers without invoking the developer tools.
func bundleArchitectures(path string) []string {
	b, err := readSmall(filepath.Join(path, "Contents/Info.plist"), 1<<20)
	if err != nil {
		return nil
	}
	var info map[string]any
	if _, err := plist.Unmarshal(b, &info); err != nil {
		return nil
	}
	name := asString(info["CFBundleExecutable"])
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
		return nil
	}
	binary := filepath.Join(path, "Contents/MacOS", name)
	fi, err := os.Lstat(binary)
	if err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	label := func(cpu macho.Cpu) string {
		switch cpu {
		case macho.CpuArm64:
			return "arm64"
		case macho.CpuAmd64:
			return "x86_64"
		}
		return cpu.String()
	}
	if f, err := macho.OpenFat(binary); err == nil {
		defer f.Close()
		var arches []string
		for _, a := range f.Arches {
			arches = append(arches, label(a.Cpu))
		}
		sort.Strings(arches)
		return arches
	}
	if f, err := macho.Open(binary); err == nil {
		defer f.Close()
		return []string{label(f.Cpu)}
	}
	return nil
}
