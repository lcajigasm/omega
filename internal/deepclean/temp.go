package deepclean

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	tempStaleAge      = 7 * 24 * time.Hour
	crashStaleAge     = 14 * 24 * time.Hour
	logStaleAge       = 14 * 24 * time.Hour
	installerStaleAge = 30 * 24 * time.Hour

	minTempReportBytes      = 1 << 20   // 1 MB
	minCrashReportBytes     = 512 << 10 // 512 KB
	minOldLogFileBytes      = 10 << 20  // 10 MB per log file
	minInstallerReportBytes = 5 << 20   // 5 MB
)

// tempSkipPrefixes are directories/files in /tmp and $TMPDIR that belong to
// the OS, active daemons, SSH/tmux sessions, or omega itself and are never
// touched.
var tempSkipPrefixes = []string{
	".", "com.apple.", "ssh-", "tmux-", "launch-", "TemporaryItems",
	"omega-", "claude-", "antigravity-", "go-build", "ks-script",
}

// tempHome is the user's home directory; tests replace it.
var tempHome = func() string { h, _ := os.UserHomeDir(); return h }

// tempDirs returns the temp directories to scan; tests replace it.
var tempDirs = func() []string {
	var dirs []string
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" {
			return
		}
		p = realPath(p)
		if !seen[p] {
			seen[p] = true
			dirs = append(dirs, p)
		}
	}
	add(os.TempDir())
	if runtime.GOOS != "windows" {
		add("/tmp")
	}
	return dirs
}

type tempEntry struct {
	path    string
	name    string
	size    int64
	modTime time.Time
}

// scanTempFiles finds genuinely useless, stale temporary files: old user-owned
// temp files in $TMPDIR and /tmp, old macOS crash/diagnostic reports, oversized
// old app logs, and old installer archives (.dmg/.pkg) left in ~/Downloads.
func scanTempFiles(ctx context.Context, now time.Time) []Finding {
	var found []Finding
	home := tempHome()

	// 1. Stale user-owned entries in $TMPDIR and /tmp (> 7 days old).
	for _, dir := range tempDirs() {
		if ctx.Err() != nil {
			return found
		}
		entries := collectTempEntries(dir, "tmp-stale", now)
		if f, ok := buildTempFinding(dir, "tmp-stale",
			fmt.Sprintf("Stale temporary files in %s", shortHome(dir, home)),
			entries, minTempReportBytes, Safe,
			"user-owned temporary files older than 7 days", now); ok {
			found = append(found, f)
		}
	}

	if home == "" || ctx.Err() != nil {
		return found
	}

	// 2. macOS Diagnostic / Crash Reports (> 14 days old).
	if runtime.GOOS == "darwin" {
		diagDir := filepath.Join(home, "Library", "Logs", "DiagnosticReports")
		entries := collectTempEntries(diagDir, "crash-reports", now)
		if f, ok := buildTempFinding(diagDir, "crash-reports",
			"Old crash and diagnostic reports",
			entries, minCrashReportBytes, Safe,
			"macOS crash logs (.ips/.crash/.diag) older than 14 days", now); ok {
			found = append(found, f)
		}

		// 3. Large old application log files (> 10 MB, > 14 days old).
		logsDir := filepath.Join(home, "Library", "Logs")
		entries = collectTempEntries(logsDir, "old-logs", now)
		if f, ok := buildTempFinding(logsDir, "old-logs",
			"Large old application logs",
			entries, minOldLogFileBytes, Safe,
			"application log files over 10 MB untouched for 14+ days", now); ok {
			found = append(found, f)
		}
	}

	// 4. Old macOS installer archives (.dmg/.pkg) in ~/Downloads (> 30 days old).
	if runtime.GOOS == "darwin" {
		dlDir := filepath.Join(home, "Downloads")
		entries := collectTempEntries(dlDir, "old-installers", now)
		if f, ok := buildTempFinding(dlDir, "old-installers",
			"Old installer archives in Downloads (.dmg/.pkg)",
			entries, minInstallerReportBytes, Review,
			"disk images and installer packages in ~/Downloads untouched for 30+ days", now); ok {
			found = append(found, f)
		}
	}

	return found
}

func buildTempFinding(dir, ref, title string, entries []tempEntry, minBytes int64, verdict Verdict, why string, now time.Time) (Finding, bool) {
	if len(entries) == 0 {
		return Finding{}, false
	}
	var total int64
	var newest time.Time
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		total += e.size
		if e.modTime.After(newest) {
			newest = e.modTime
		}
		names = append(names, e.name)
	}
	if total < minBytes {
		return Finding{}, false
	}
	sort.Strings(names)
	return Finding{
		ID:       id(KindTempFiles, ref+"@"+dir),
		Category: CatTemp,
		Kind:     KindTempFiles,
		Title:    fmt.Sprintf("%s (%d items)", title, len(entries)),
		Path:     dir,
		Ref:      ref,
		Size:     total,
		Verdict:  verdict,
		LastUsed: newest,
		Reasons: []string{
			why,
			"examples: " + list(names, 5),
			"newest " + ago(now.Sub(newest)),
		},
		Action: fmt.Sprintf("move %d stale items (%s) to the Trash", len(entries), humanBytes(total)),
	}, true
}

// collectTempEntries gathers the stale entries in dir matching ref's rules.
// It is used both during Scan and re-run during Verify/Apply so nothing
// created or modified since Scan is ever removed.
func collectTempEntries(dir, ref string, now time.Time) []tempEntry {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []tempEntry
	for _, de := range dirEntries {
		name := de.Name()
		full := filepath.Join(dir, name)
		fi, err := os.Lstat(full)
		if err != nil || fi.Mode()&os.ModeSymlink != 0 {
			continue // never follow or delete symlinks
		}
		age := now.Sub(fi.ModTime())
		switch ref {
		case "tmp-stale":
			if skipTempName(name) || !ownedByCurrentUser(fi) || age < tempStaleAge {
				continue
			}
			mode := fi.Mode()
			if !mode.IsRegular() && !mode.IsDir() {
				continue // skip sockets, pipes, devices
			}
			sz := fi.Size()
			if mode.IsDir() {
				sz = sizeOf(full)
			}
			out = append(out, tempEntry{path: full, name: name, size: sz, modTime: fi.ModTime()})
		case "crash-reports":
			if !fi.Mode().IsRegular() || age < crashStaleAge || !isCrashReport(name) {
				continue
			}
			out = append(out, tempEntry{path: full, name: name, size: fi.Size(), modTime: fi.ModTime()})
		case "old-logs":
			if fi.Mode().IsRegular() {
				if age >= logStaleAge && fi.Size() >= minOldLogFileBytes && isLogFile(name) {
					out = append(out, tempEntry{path: full, name: name, size: fi.Size(), modTime: fi.ModTime()})
				}
			} else if fi.Mode().IsDir() && name != "DiagnosticReports" {
				// One level deep inside ~/Library/Logs/<App>/
				subEntries, serr := os.ReadDir(full)
				if serr != nil {
					continue
				}
				for _, sub := range subEntries {
					sp := filepath.Join(full, sub.Name())
					sfi, sErr := os.Lstat(sp)
					if sErr != nil || !sfi.Mode().IsRegular() {
						continue
					}
					if now.Sub(sfi.ModTime()) >= logStaleAge && sfi.Size() >= minOldLogFileBytes && isLogFile(sub.Name()) {
						out = append(out, tempEntry{
							path: sp, name: filepath.Join(name, sub.Name()),
							size: sfi.Size(), modTime: sfi.ModTime(),
						})
					}
				}
			}
		case "old-installers":
			if !fi.Mode().IsRegular() || age < installerStaleAge || !isInstallerArchive(name) {
				continue
			}
			out = append(out, tempEntry{path: full, name: name, size: fi.Size(), modTime: fi.ModTime()})
		}
	}
	return out
}

func skipTempName(name string) bool {
	for _, p := range tempSkipPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func isCrashReport(name string) bool {
	l := strings.ToLower(name)
	for _, ext := range []string{".ips", ".crash", ".diag", ".spin", ".hang", ".synced"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

func isLogFile(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".log") || strings.HasSuffix(l, ".log.gz") || strings.HasSuffix(l, ".log.old")
}

func isInstallerArchive(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".dmg") || strings.HasSuffix(l, ".pkg")
}

func shortHome(p, home string) string {
	if home != "" && strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
