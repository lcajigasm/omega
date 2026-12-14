package deepclean

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LocalEngine resolves the effective Docker endpoint before contacting a daemon.
func LocalEngine(ctx context.Context) (string, error) {
	name, host := os.Getenv("DOCKER_CONTEXT"), os.Getenv("DOCKER_HOST")
	if e := ctx.Err(); e != nil {
		return "", e
	}
	dir := os.Getenv("DOCKER_CONFIG")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".docker")
	}
	if name == "" && host == "" {
		b, e := os.ReadFile(filepath.Join(dir, "config.json"))
		if e == nil {
			var cfg struct{ CurrentContext string }
			if e = json.Unmarshal(b, &cfg); e != nil {
				return "", e
			}
			name = cfg.CurrentContext
		} else if !os.IsNotExist(e) {
			return "", e
		}
	}
	if name != "" && name != "default" {
		key := fmt.Sprintf("%x", sha256.Sum256([]byte(name)))
		raw, e := os.ReadFile(filepath.Join(dir, "contexts", "meta", key, "meta.json"))
		if e != nil {
			return "", e
		}
		var meta struct {
			Name      string
			Endpoints struct{ Docker struct{ Host string } }
		}
		if e = json.Unmarshal(raw, &meta); e != nil || meta.Name != name {
			return "", fmt.Errorf("unknown Docker context")
		}
		host = meta.Endpoints.Docker.Host
		if host == "" {
			return "", fmt.Errorf("unknown Docker endpoint")
		}
	}
	if host != "" && !strings.HasPrefix(host, "unix:///") && !strings.HasPrefix(host, "npipe:////./pipe/") {
		return "", fmt.Errorf("remote container endpoint excluded")
	}
	hint := strings.ToLower(name + " " + host)
	if strings.Contains(hint, "orbstack") {
		return "OrbStack", nil
	}
	if strings.Contains(hint, "podman") {
		return "Podman", nil
	}
	return "Docker", nil
}
