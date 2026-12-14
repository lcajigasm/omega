package agentdisk

import (
	"context"
	"fmt"
	"github.com/lcajigasm/omega/internal/cleaner"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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
		out = append(out, AgentDB{Tool: e.tool, Path: p, Bytes: fi.Size(), Open: databaseIdle(context.Background(), p) != nil})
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
	path, e := filepath.Abs(path)
	if e != nil {
		return 0, e
	}
	original, e := os.Lstat(path)
	if e != nil {
		return 0, e
	}
	before := fiSize(path)
	if before == 0 {
		return 0, fmt.Errorf("database not found: %s", path)
	}
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return 0, err
	}

	if err := databaseIdle(ctx, path); err != nil {
		return 0, err
	}
	sqlite, err := exec.LookPath("sqlite3")
	if err != nil {
		return 0, err
	}
	dir, err := os.MkdirTemp(backupDir, "omega-db-*")
	if err != nil {
		return 0, err
	}
	backup := filepath.Join(dir, filepath.Base(path)+".bak")
	run := func(db, sql string) error { return sqliteOK(ctx, sqlite, db, sql) }
	if err = run(path, "PRAGMA integrity_check; VACUUM INTO '"+strings.ReplaceAll(backup, "'", "''")+"';"); err != nil {
		return 0, err
	}
	if err = run(backup, "PRAGMA integrity_check;"); err != nil {
		return 0, err
	}
	if err = databaseIdle(ctx, path); err != nil {
		return 0, err
	}
	current, e := os.Lstat(path)
	if e != nil || !os.SameFile(original, current) || !current.ModTime().Equal(original.ModTime()) || current.Size() != before {
		return 0, fmt.Errorf("database changed while backing up")
	}
	if err = run(path, "VACUUM; PRAGMA integrity_check;"); err != nil {
		return 0, err
	}
	return max(0, before-fiSize(path)), nil
}
func databaseIdle(ctx context.Context, path string) error {
	i, e := os.Lstat(path)
	if e != nil || !i.Mode().IsRegular() {
		return fmt.Errorf("unsafe database path: %s", path)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, e := os.Lstat(path + suffix); !os.IsNotExist(e) {
			return fmt.Errorf("database has sidecar %s", suffix)
		}
	}
	return cleaner.CheckIdle(ctx, path, false)
}
