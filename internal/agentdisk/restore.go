package agentdisk

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// RestoreDB puts a backup made by VacuumDB back at path. The backup must
// pass PRAGMA integrity_check and path must be idle. The database being
// replaced is not dropped: it is kept beside the backup as
// <name>.pre-restore-<time>, so no history is lost whichever copy was newer.
// It returns where that copy went ("" when path did not exist).
func RestoreDB(ctx context.Context, backup, path string) (string, error) {
	backup, e := filepath.Abs(backup)
	if e != nil {
		return "", e
	}
	path, e = filepath.Abs(path)
	if e != nil {
		return "", e
	}
	if i, e := os.Lstat(backup); e != nil || !i.Mode().IsRegular() {
		return "", fmt.Errorf("unsafe backup path: %s", backup)
	}
	sqlite, e := exec.LookPath("sqlite3")
	if e != nil {
		return "", e
	}
	if e = sqliteOK(ctx, sqlite, backup, "PRAGMA integrity_check;"); e != nil {
		return "", e
	}
	mode := os.FileMode(0o600)
	var current os.FileInfo
	if current, e = os.Lstat(path); e == nil {
		if e = databaseIdle(ctx, path); e != nil {
			return "", e
		}
		mode = current.Mode().Perm()
	} else if !os.IsNotExist(e) {
		return "", e
	}
	staged, e := os.CreateTemp(filepath.Dir(path), ".omega-restore-*")
	if e != nil {
		return "", e
	}
	defer os.Remove(staged.Name())
	if e = copyInto(staged, backup); e != nil {
		return "", e
	}
	if e = os.Chmod(staged.Name(), mode); e != nil {
		return "", e
	}
	if e = sqliteOK(ctx, sqlite, staged.Name(), "PRAGMA integrity_check;"); e != nil {
		return "", e
	}
	kept := ""
	if current != nil {
		if e = databaseIdle(ctx, path); e != nil {
			return "", e
		}
		now, e := os.Lstat(path)
		if e != nil || !os.SameFile(now, current) || !now.ModTime().Equal(current.ModTime()) || now.Size() != current.Size() {
			return "", fmt.Errorf("database changed while restoring")
		}
		kept = filepath.Join(filepath.Dir(backup), filepath.Base(path)+".pre-restore-"+time.Now().UTC().Format("20060102T150405.000000000"))
		if e = os.Link(path, kept); e != nil {
			// Another volume or no hard links: copy instead.
			f, e := os.OpenFile(kept, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if e != nil {
				return "", e
			}
			if e = copyInto(f, path); e != nil {
				os.Remove(kept)
				return "", e
			}
		}
	}
	if e = os.Rename(staged.Name(), path); e != nil {
		return kept, e
	}
	return kept, nil
}

func copyInto(dst *os.File, src string) error {
	in, e := os.Open(src)
	if e != nil {
		dst.Close()
		return e
	}
	defer in.Close()
	if _, e = io.Copy(dst, in); e == nil {
		e = dst.Sync()
	}
	if c := dst.Close(); e == nil {
		e = c
	}
	return e
}

func sqliteOK(ctx context.Context, sqlite, db, sql string) error {
	out, e := exec.CommandContext(ctx, sqlite, "-batch", "-bail", "-init", os.DevNull, db, sql).CombinedOutput()
	if e != nil {
		return fmt.Errorf("sqlite: %w: %s", e, out)
	}
	if strings.TrimSpace(string(out)) != "ok" {
		return fmt.Errorf("sqlite integrity: %s", out)
	}
	return nil
}
