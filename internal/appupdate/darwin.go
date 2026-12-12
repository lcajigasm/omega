//go:build darwin

package appupdate

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"howett.net/plist"

	"github.com/lcajigasm/omega/internal/macos"
)

var (
	listApps     = macos.InstalledApps
	httpGet      = defaultHTTPGet
	brewCasks    = brewCaskNames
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
	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}

func scanPlatform(ctx context.Context, opt Options, rep Report) Report {
	skip := brewCasks(ctx)
	checks := 0
	for _, app := range listApps() {
		if checks >= opt.MaxChecks {
			break
		}
		base := strings.TrimSuffix(filepath.Base(app.Path), ".app")
		if skip[base] || skip[strings.ToLower(base)] {
			continue
		}
		if strings.HasPrefix(app.Path, "/System/Applications/") {
			continue
		}
		rep.Scanned++
		inst := installedVersion(app.Path)
		src, meta := detectFeed(app.Path)
		if src == "" {
			continue
		}
		rep.Feeds++
		checks++
		ent := Entry{
			Name: app.Name, Path: app.Path, Installed: inst, Source: src,
			Handoff: handoffFor(app.Path, src, meta),
		}
		latest, err := fetchLatest(ctx, src, meta)
		if err != nil || latest == "" {
			if err != nil {
				ent.Note = err.Error()
			} else {
				ent.Note = "could not read remote version"
			}
			rep.Unverified = append(rep.Unverified, ent)
			continue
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
}

func detectFeed(appPath string) (source string, meta feedMeta) {
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if data, err := os.ReadFile(plistPath); err == nil {
		var info map[string]any
		if _, err := plist.Unmarshal(data, &info); err == nil {
			if u := asString(info["SUFeedURL"]); u != "" {
				return "sparkle", feedMeta{URL: u}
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

func fetchLatest(ctx context.Context, source string, meta feedMeta) (string, error) {
	switch source {
	case "sparkle":
		if meta.URL == "" {
			return "", nil
		}
		body, err := httpGet(ctx, meta.URL)
		if err != nil {
			return "", err
		}
		return sparkleLatest(body), nil
	case "github":
		if meta.Owner == "" || meta.Repo == "" {
			return "", nil
		}
		url := "https://api.github.com/repos/" + meta.Owner + "/" + meta.Repo + "/releases/latest"
		body, err := httpGet(ctx, url)
		if err != nil {
			return "", err
		}
		return githubReleaseTag(body), nil
	default:
		return "", nil
	}
}

var sparkleVerRe = regexp.MustCompile(`sparkle:shortVersionString="([^"]+)"|sparkle:version="([^"]+)"`)

func sparkleLatest(body []byte) string {
	if v := firstMatch(sparkleVerRe, body); v != "" {
		return v
	}
	type rss struct {
		Channel struct {
			Items []struct {
				Title string `xml:"title"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	var r rss
	if xml.Unmarshal(body, &r) == nil && len(r.Channel.Items) > 0 {
		t := strings.TrimSpace(r.Channel.Items[0].Title)
		if t != "" {
			return t
		}
	}
	return ""
}

func firstMatch(re *regexp.Regexp, body []byte) string {
	m := re.FindSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	for i := 1; i < len(m); i++ {
		if len(m[i]) > 0 {
			return string(m[i])
		}
	}
	return ""
}

var ghTagRe = regexp.MustCompile(`"tag_name"\s*:\s*"([^"]+)"`)

func githubReleaseTag(body []byte) string {
	if m := ghTagRe.FindSubmatch(body); len(m) > 1 {
		return strings.TrimPrefix(string(m[1]), "v")
	}
	return ""
}

func brewCaskNames(ctx context.Context) map[string]bool {
	out := map[string]bool{}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	b, err := execCombined(ctx, "brew", "list", "--cask", "-1")
	if err != nil {
		return out
	}
	for _, line := range strings.Split(b, "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			out[name] = true
		}
	}
	return out
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}
