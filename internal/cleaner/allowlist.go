package cleaner

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// AllowedTrashRoot reports whether path may be moved to Trash from interactive
// disk tools. Only ordinary folders under $HOME are allowed (disk-janitor
// allowlist): the home root itself, system trees, and credential stores are
// always denied.
func AllowedTrashRoot(path string) bool {
	abs, err := filepath.Abs(path)
	if err != nil || abs == "" || abs == "." {
		return false
	}
	abs = filepath.Clean(abs)
	home, _ := os.UserHomeDir()
	if home == "" {
		return false
	}
	home = filepath.Clean(home)
	sep := string(filepath.Separator)
	if abs == home || !strings.HasPrefix(abs, home+sep) {
		return false
	}
	for _, prefix := range secretPrefixes(home) {
		if abs == prefix || strings.HasPrefix(abs, prefix+sep) {
			return false
		}
	}
	return true
}

func secretPrefixes(home string) []string {
	if home == "" {
		return nil
	}
	out := []string{
		filepath.Join(home, ".ssh"),
		filepath.Join(home, ".gnupg"),
		filepath.Join(home, ".aws"),
		filepath.Join(home, ".config", "gcloud"),
	}
	if runtime.GOOS == "darwin" {
		out = append(out,
			filepath.Join(home, "Library", "Keychains"),
			filepath.Join(home, "Library", "Cookies"),
		)
	}
	return out
}
