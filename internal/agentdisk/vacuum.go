package agentdisk

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// AgentDB is a bloated SQLite database a coding editor keeps.
type AgentDB struct {
	Tool  string `json:"tool"`
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	Open  bool   `json:"open,omitempty"`
}

func appSupport(home, name string) string {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", name)
	case "windows":
		if d := os.Getenv("APPDATA"); d != "" {
			return filepath.Join(d, name)
		}
		return filepath.Join(home, "AppData", "Roaming", name)
	default:
		return filepath.Join(home, ".config", name)
	}
}

// ListAgentDBs finds state.vscdb-style stores for agents/editors omega knows.
func ListAgentDBs() []AgentDB {
	home, _ := os.UserHomeDir()
	var out []AgentDB
	for _, e := range []struct {
		tool, app string
	}{
		{"Cursor", "Cursor"},
		{"VS Code", "Code"},
	} {
		p := filepath.Join(appSupport(home, e.app), "User", "globalStorage", "state.vscdb")
		fi, err := os.Stat(p)
		if err != nil || fi.IsDir() {
			continue
		}
		out = append(out, AgentDB{Tool: e.tool, Path: p, Bytes: fi.Size()})
	}
	return out
}

func fiSize(p string) int64 {
	fi, err := os.Stat(p)
	if err != nil {
		return 0
	}
	return fi.Size()
}

// VacuumDB copies path into backupDir then runs sqlite3 VACUUM. Returns bytes
// freed (size before minus after).
func VacuumDB(ctx context.Context, path, backupDir string) (int64, error) {
	before := fiSize(path)
	if before == 0 {
		return 0, fmt.Errorf("database not found: %s", path)
	}
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return 0, err
	}
	backup := filepath.Join(backupDir, filepath.Base(path)+"."+time.Now().Format("20060102-150405")+".bak")
	if err := copyFile(path, backup); err != nil {
		return 0, fmt.Errorf("backup: %w", err)
	}
	sqlite, err := exec.LookPath("sqlite3")
	if err != nil {
		return 0, fmt.Errorf("sqlite3 not installed")
	}
	cmd := exec.CommandContext(ctx, sqlite, path, "VACUUM;")
	if out, err := cmd.CombinedOutput(); err != nil {
		return 0, fmt.Errorf("VACUUM: %w: %s", err, out)
	}
	after := fiSize(path)
	freed := before - after
	if freed < 0 {
		freed = 0
	}
	return freed, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
