package cleaner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lcajigasm/omega/internal/macpath"
)

// versionSource says where a project pins the toolchain it builds with.
// Each source has its own reader: a package.json "version" is the package's
// own release, not the Node.js it needs.
type versionSource struct {
	file string
	read func([]byte) string
}

func firstMatch(re *regexp.Regexp) func([]byte) string {
	return func(b []byte) string {
		if m := re.FindSubmatch(b); len(m) > 1 {
			return string(m[1])
		}
		return ""
	}
}

func plain(b []byte) string {
	v := strings.TrimSpace(string(b))
	if len(v) < 64 && !strings.ContainsAny(v, "\r\n\x1b") {
		return v
	}
	return ""
}

var versionSources = []versionSource{
	{".nvmrc", plain},
	{".node-version", plain},
	{".python-version", plain},
	{".go-version", plain},
	{"rust-toolchain", plain},
	{".java-version", plain},
	{".tool-versions", firstMatch(regexp.MustCompile(`(?m)^(?:nodejs|python|golang|rust|java|dotnet)\s+(\S+)`))},
	{"go.mod", firstMatch(regexp.MustCompile(`(?m)^go\s+([0-9][0-9A-Za-z.]*)\s*$`))},
	{"rust-toolchain.toml", firstMatch(regexp.MustCompile(`(?m)^\s*channel\s*=\s*"([^"]+)"`))},
	{"Cargo.toml", firstMatch(regexp.MustCompile(`(?m)^\s*rust-version\s*=\s*"([^"]+)"`))},
	{"pyproject.toml", firstMatch(regexp.MustCompile(`(?m)^\s*requires-python\s*=\s*["']([^"']+)["']`))},
	{"Pipfile", firstMatch(regexp.MustCompile(`(?m)^\s*python_version\s*=\s*"([^"]+)"`))},
	{"package.json", func(b []byte) string {
		var p struct {
			Engines struct {
				Node string `json:"node"`
			} `json:"engines"`
		}
		if json.Unmarshal(b, &p) != nil {
			return ""
		}
		return p.Engines.Node
	}},
	{"global.json", func(b []byte) string {
		var g struct {
			SDK struct {
				Version string `json:"version"`
			} `json:"sdk"`
		}
		if json.Unmarshal(b, &g) != nil {
			return ""
		}
		return g.SDK.Version
	}},
	{"pom.xml", firstMatch(regexp.MustCompile(`<(?:java\.version|maven\.compiler\.release|maven\.compiler\.source)>\s*([0-9.]+)\s*<`))},
	{"build.gradle", gradleVersion},
	{"build.gradle.kts", gradleVersion},
	{"*.csproj", firstMatch(regexp.MustCompile(`<TargetFrameworks?>\s*([^<;\s]+)`))},
	{"*.fsproj", firstMatch(regexp.MustCompile(`<TargetFrameworks?>\s*([^<;\s]+)`))},
}

var gradleVersion = firstMatch(regexp.MustCompile(`(?:sourceCompatibility\s*=\s*(?:JavaVersion\.VERSION_)?['"]?|JavaLanguageVersion\.of\(\s*)([0-9][0-9._]*)`))

// projectVersion reads the toolchain a project pins, locally and without
// running any project script.
func projectVersion(root string) string {
	for _, src := range versionSources {
		path := filepath.Join(root, src.file)
		if strings.Contains(src.file, "*") {
			matches, _ := filepath.Glob(path)
			if len(matches) == 0 {
				continue
			}
			path = matches[0]
		}
		if i, e := os.Lstat(path); e != nil || !i.Mode().IsRegular() || macpath.Local(path, i) != nil {
			continue
		}
		f, e := macpath.OpenLocal(path)
		if e != nil {
			continue
		}
		b, e := io.ReadAll(io.LimitReader(f, 65536))
		f.Close()
		if e != nil {
			continue
		}
		if v := strings.TrimSpace(src.read(b)); v != "" && len(v) < 64 && !strings.ContainsAny(v, "\r\n\x1b") {
			return strings.ReplaceAll(v, "_", ".")
		}
	}
	return ""
}

func protectedArtifact(path string) bool {
	if macpath.Mutable(path) != nil {
		return true
	}
	switch filepath.Base(path) {
	case "node_modules", ".venv", "venv":
		return true
	}
	return false
}
func checkArtifact(path string) error {
	if protectedArtifact(path) {
		return fmt.Errorf("local environment or dependencies preserved")
	}
	i, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !i.IsDir() || tracked(path) {
		return fmt.Errorf("artifact changed or tracked")
	}
	return CheckIdle(context.Background(), path, true)
}
