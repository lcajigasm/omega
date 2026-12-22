// Package quarantine provides a trash-first, undo-capable deletion system.
// Every mutation goes through the Journal, which records the original path,
// where it was moved, and an optional TTL. omega restore reverts entries.
// MCP tools only ever work with quarantine — no permanent deletions.
package quarantine

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/lcajigasm/omega/internal/macpath"
)

// Entry records one item that was moved away from its original location.
type Entry struct {
	Revision string `json:"revision,omitempty"`
	ObjectID string `json:"object_id,omitempty"`
	ParentID string `json:"parent_id,omitempty"`
	RunID    string `json:"run_id,omitempty"`
	// Original is the path the item had before being moved.
	Original string `json:"original"`
	// Moved is where it currently lives (Trash or a quarantine dir).
	Moved string `json:"moved"`
	// Size is the size in bytes of the moved item.
	Size int64 `json:"size"`
	// SizeIncomplete is true when Size could not include every path under the tree.
	SizeIncomplete bool `json:"size_incomplete,omitempty"`
	// MovedAt is when it was moved away.
	MovedAt time.Time `json:"moved_at"`
	// TTL is how long it should stay in quarantine before auto-purge,
	// or zero for the default maximum age.
	TTL time.Duration `json:"ttl,omitempty"`
	// Category is a high-level label (clean, disk, uninstall, deepclean).
	Category string `json:"category,omitempty"`
	// ID is a stable identifier for this entry across scans.
	ID string `json:"id,omitempty"`
	// Intent and SourceID exist only while a filesystem operation is in flight.
	Intent   string `json:"intent,omitempty"`
	SourceID string `json:"source_id,omitempty"`
}

// Journal stores all entries in a single JSON file.
type Journal struct {
	mu       sync.Mutex
	entries  []Entry
	path     string
	write    func(string, []byte) error
	auditMu  sync.Mutex
	auditErr string
	audit    *AuditLog // optional; when set, Move/Restore/Delete append here
}

var errNotFound = errors.New("entry not found in journal")

// Open reads an existing journal at path, or creates one.
func Open(path string) (*Journal, error) {
	j := &Journal{path: path, write: atomicWrite}
	if err := j.transaction(nil); err != nil {
		return nil, err
	}
	return j, nil
}

// OpenDefault opens the journal at DefaultPath and attaches the default
// audit log when it can be opened. A corrupt audit log is left detached
// so quarantine still works; Verify on that file reports the problem.
func OpenDefault() (*Journal, error) {
	j, err := Open(DefaultPath())
	if err != nil {
		return nil, err
	}
	if a, err := OpenAuditLog(DefaultAuditPath()); err == nil {
		j.audit = a
	} else {
		j.warnAudit(err)
	}
	return j, nil
}

// SetAudit attaches an audit log. Tests use this; OpenDefault sets the default.
func (j *Journal) SetAudit(a *AuditLog) {
	j.auditMu.Lock()
	defer j.auditMu.Unlock()
	j.audit = a
}

func (j *Journal) Audit() *AuditLog {
	j.auditMu.Lock()
	defer j.auditMu.Unlock()
	return j.audit
}

func (j *Journal) Path() string { return j.path }

// AuditError returns a warning for structured reports, independently of mutation success.
func (j *Journal) AuditError() string {
	j.auditMu.Lock()
	defer j.auditMu.Unlock()
	return j.auditErr
}

func (j *Journal) warnAudit(err error) {
	j.auditMu.Lock()
	defer j.auditMu.Unlock()
	j.auditErr = err.Error()
	fmt.Fprintln(os.Stderr, "omega: incomplete audit:", err)
}
func (j *Journal) auditAppend(action, target, category, details string) {
	if a := j.Audit(); a != nil {
		if _, err := a.Append(action, target, category, details); err != nil {
			j.warnAudit(err)
		}
	}
}

// Add preserves previous generations of the same original path.
func (j *Journal) Add(e Entry) error {
	return j.transaction(func() error {
		if e.Intent != "" {
			return errors.New("cannot add an unfinished operation")
		}
		if e.ID == "" {
			e.ID = newID()
		}
		if j.index(e.ID, true) >= 0 {
			return fmt.Errorf("duplicate journal ID %s", e.ID)
		}
		e.ParentID = parentID(e.Original)
		j.entries = append(j.entries, e)
		return j.save()
	})
}

func (j *Journal) index(key string, byID bool) int {
	best := -1
	for i, e := range j.entries {
		if byID {
			if e.ID == key {
				return i
			}
			continue
		}
		if e.Original == key && (best < 0 || !e.MovedAt.Before(j.entries[best].MovedAt)) {
			best = i
		}
	}
	return best
}
func (j *Journal) drop(i int) { j.entries = append(j.entries[:i], j.entries[i+1:]...) }

// Remove forgets the newest generation without deleting its file.
func (j *Journal) Remove(original string) error {
	return j.transaction(func() error {
		i := j.index(original, false)
		if i < 0 {
			return errNotFound
		}
		j.drop(i)
		return j.save()
	})
}

// Find selects the newest generation for a path.
func (j *Journal) Find(original string) (Entry, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	i := j.index(original, false)
	if i < 0 {
		return Entry{}, false
	}
	return j.entries[i], true
}

// FindByID returns the entry for a given stable ID.
func (j *Journal) FindByID(id string) (Entry, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, e := range j.entries {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// Entries returns a copy of all entries, sorted by MovedAt descending.
func (j *Journal) Entries() []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Entry, len(j.entries))
	copy(out, j.entries)
	sort.Slice(out, func(i, k int) bool {
		return out[i].MovedAt.After(out[k].MovedAt)
	})
	return out
}

// ExpiresAt uses the default age only when no explicit TTL is set.
func (e Entry) ExpiresAt() time.Time {
	ttl := e.TTL
	if ttl <= 0 {
		ttl = defaultMaxAge
	}
	return e.MovedAt.Add(ttl)
}
func (e Entry) ExpiredAt(now time.Time) bool { return !now.Before(e.ExpiresAt()) }
func (j *Journal) Expired() []Entry          { return j.byExpiry(true) }
func (j *Journal) Pending() []Entry          { return j.byExpiry(false) }
func (j *Journal) byExpiry(expired bool) []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	now := time.Now()
	return j.filter(func(e Entry) bool { return e.ExpiredAt(now) == expired })
}

func (j *Journal) filter(fn func(Entry) bool) []Entry {
	var out []Entry
	for _, e := range j.entries {
		if fn(e) {
			out = append(out, e)
		}
	}
	return out
}

// TotalSize adds up the sizes of all entries.
func (j *Journal) TotalSize() int64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	var total int64
	for _, e := range j.entries {
		total += e.Size
	}
	return total
}

// Clear removes all entries from the journal.
func (j *Journal) Clear() error {
	return j.transaction(func() error { j.entries = nil; return j.save() })
}

// defaultMaxAge is how long entries survive without an explicit TTL.
const defaultMaxAge = 30 * 24 * time.Hour // 30 days

// DefaultMaxAge returns the default maximum age for quarantine entries.
func DefaultMaxAge() time.Duration {
	return defaultMaxAge
}

// DefaultPath returns the default journal location under XDG / macOS dirs.
func DefaultPath() string {
	home, _ := os.UserHomeDir()
	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		stateDir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(stateDir, "omega", "journal.json")
}

// DefaultTTL is the TTL applied when the caller does not specify one.
const DefaultTTL = 7 * 24 * time.Hour // 7 days

// ErrNoRestoreAvailable is returned on platforms where trash is not
// accessible from Go (Windows Recycle Bin).
var ErrNoRestoreAvailable = errors.New("restore not available on this platform; use the system recycle bin")

// Move moves a file or directory to the system Trash and records the move.
// On Windows, returns ErrNoRestoreAvailable.
func Move(journal *Journal, original, category string) (Entry, error) {
	return MoveTTL(journal, original, category, DefaultTTL)
}

// MoveTTL is like Move but with an explicit TTL.
func MoveTTL(journal *Journal, original, category string, ttl time.Duration) (Entry, error) {
	return moveForRun(journal, original, category, ttl, "")
}
func parentID(path string) string {
	fi, err := os.Stat(filepath.Dir(path))
	if err != nil {
		return ""
	}
	return moveIdentity(fi)
}
func moveForRun(journal *Journal, original, category string, ttl time.Duration, run string) (Entry, error) {
	trash := trashDir()
	if trash == "" {
		return Entry{}, ErrNoRestoreAvailable
	}
	// Linux CI and fresh accounts often have no Trash yet; create the
	// FreeDesktop files/ dir (and macOS ~/.Trash when missing) before moving.
	if err := os.MkdirAll(trash, 0o700); err != nil {
		return Entry{}, err
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		_ = os.MkdirAll(filepath.Join(filepath.Dir(trash), "info"), 0o700)
	}
	if err := macpath.CheckTree(original); err != nil {
		return Entry{}, err
	}
	size, incomplete := dirSize(original)
	e := Entry{ParentID: parentID(original), RunID: run, Original: original, Size: size, SizeIncomplete: incomplete, MovedAt: time.Now(), TTL: ttl, Category: category, ID: newID()}
	err := journal.transaction(func() error {
		return uniqueDestination(original, trash, func(dest string) error {
			e.Moved = dest
			return journal.perform(e, len(journal.entries), "move", func() error { return renameExclusive(original, dest) })
		})
	})
	return e, err
}

// MoveMany moves multiple files/directories to the Trash, recording each
// in the journal. Returns the entries created (skipping failures).
func MoveMany(journal *Journal, paths []string, category string) []Entry {
	var entries []Entry
	for _, p := range paths {
		e, err := MoveTTL(journal, p, category, DefaultTTL)
		if err != nil {
			continue
		}
		entries = append(entries, e)
	}
	return entries
}

// perform persists intent before touching either path. A failed operation
// leaves its prior journal entry intact. A failed commit leaves recoverable intent.
func (j *Journal) perform(e Entry, i int, op string, run func() error) error {
	action := "quarantine_" + op
	detail := func(s string) string {
		if e.RunID != "" {
			return "run=" + e.RunID + " " + s
		}
		return s
	}
	j.auditAppend(action+"_attempt", e.Original, e.Category, detail(e.Moved))
	err := j.commitOperation(e, i, op, run)
	if err != nil {
		j.auditAppend(action+"_failed", e.Original, e.Category, detail(err.Error()))
		return fmt.Errorf("%s %s %q (trash %q): %w", op, e.ID, e.Original, e.Moved, err)
	}
	j.auditAppend(action, e.Original, e.Category, detail(e.Moved))
	return nil
}

func (j *Journal) commitOperation(e Entry, i int, op string, run func() error) error {
	if op == "move" {
		info, err := os.Lstat(e.Original)
		if err != nil {
			return err
		}
		e.SourceID = moveIdentity(info)
		e.ObjectID = e.SourceID
		j.entries = append(j.entries, e)
	}
	j.entries[i].Intent = op
	if err := j.save(); err != nil {
		return fmt.Errorf("record intent: %w", err)
	}
	err := run()
	keep := op == "move" && err == nil || op != "move" && err != nil
	if keep {
		if op == "move" && runtime.GOOS == "darwin" {
			fi, statErr := os.Lstat(e.Moved)
			if statErr != nil {
				return fmt.Errorf("move completed, unable to verify metadata: %w", statErr)
			}
			j.entries[i].Revision = macpath.Revision(fi)
		}
		j.entries[i].Intent = ""
		j.entries[i].SourceID = ""
	} else {
		j.drop(i)
	}
	if saveErr := j.save(); saveErr != nil {
		if err == nil {
			return fmt.Errorf("filesystem operation completed, reopen journal to reconcile: %w", saveErr)
		}
		return errors.Join(err, saveErr)
	}
	return err
}

func Restore(j *Journal, original string) error { return j.consume(original, false, false) }
func RestoreID(j *Journal, id string) error     { return j.consume(id, true, false) }
func Delete(j *Journal, original string) error  { return j.consume(original, false, true) }
func DeleteID(j *Journal, id string) error      { return j.consume(id, true, true) }
func (j *Journal) consume(key string, byID, remove bool) error {
	return j.transaction(func() error {
		i := j.index(key, byID)
		if i < 0 {
			return fmt.Errorf("%s: %w", key, errNotFound)
		}
		e := j.entries[i]
		if e.Moved == "" {
			return fmt.Errorf("%s: no moved path recorded", key)
		}
		fi, err := os.Lstat(e.Moved)
		if err != nil {
			return err
		}
		if e.ObjectID != "" && moveIdentity(fi) != e.ObjectID {
			return fmt.Errorf("quarantined item replaced: %q", e.Moved)
		}
		if e.Revision != "" && macpath.Revision(fi) != e.Revision {
			return fmt.Errorf("quarantined item or metadata changed (permissions, ACL or extended attributes), keeping %q for inspection", e.Moved)
		}
		if remove {
			if err := macpath.CheckTree(e.Moved); err != nil {
				return err
			}
			return j.perform(e, i, "delete", func() error { return os.RemoveAll(e.Moved) })
		}
		if e.ExpiredAt(time.Now()) {
			return fmt.Errorf("%s: entry expired", key)
		}
		return j.perform(e, i, "restore", func() error {
			if e.ParentID != "" && parentID(e.Original) != e.ParentID {
				return errors.New("original directory unavailable or replaced")
			}
			if err := os.MkdirAll(filepath.Dir(e.Original), 0755); err != nil {
				return err
			}
			return renameExclusive(e.Moved, e.Original)
		})
	})
}

func RestoreAll(j *Journal) error    { return batch(j, j.Pending(), RestoreID) }
func DeleteExpired(j *Journal) error { return batch(j, j.Expired(), DeleteID) }
func batch(j *Journal, entries []Entry, fn func(*Journal, string) error) error {
	var failures []error
	for _, e := range entries {
		if err := fn(j, e.ID); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// MoveRecord adds a journal entry without actually moving the file.
// Useful for tests and for plan-based workflows.
func MoveRecord(journal *Journal, original, moved string, category string, ttl time.Duration) (Entry, error) {
	info, err := os.Lstat(moved)
	if err != nil {
		return Entry{}, err
	}
	e := Entry{
		Original: original,
		Moved:    moved,
		Size:     info.Size(),
		MovedAt:  time.Now(),
		TTL:      ttl,
		Category: category,
		ID:       newID(),
	}
	if err := journal.Add(e); err != nil {
		return e, err
	}
	return e, nil
}

// MoveRecordSingle is like MoveRecord for single files.
func MoveRecordSingle(journal *Journal, original, moved string, size int64, category string, ttl time.Duration) (Entry, error) {
	e := Entry{
		Original: original,
		Moved:    moved,
		Size:     size,
		MovedAt:  time.Now(),
		TTL:      ttl,
		Category: category,
		ID:       newID(),
	}
	if err := journal.Add(e); err != nil {
		return e, err
	}
	return e, nil
}

// ---- Platform-specific helpers (copied from cleaner package) ----

func trashDir() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, ".Trash")
	case "windows":
		return ""
	}
	// The trash of the desktop, where its specification puts it.
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "Trash", "files")
}

// uniqueDestination retries collisions, including names taken after Lstat.
func uniqueDestination(path, dir string, move func(string) error) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	base := filepath.Base(path)
	stem, ext := base, ""
	// The number goes before the extension of a file and of an app bundle;
	// other folders have dots in their names that are not extensions.
	if !fi.IsDir() {
		ext = filepath.Ext(base)
		stem = base[:len(base)-len(ext)]
		if stem == "" {
			stem, ext = base, ""
		}
	}
	for n := 1; n < 100000; n++ {
		dest := filepath.Join(dir, base)
		if n > 1 {
			dest = filepath.Join(dir, fmt.Sprintf("%s %d%s", stem, n, ext))
		}
		if _, err := os.Lstat(dest); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		err := move(dest)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		return err
	}
	return fmt.Errorf("no free name for %s in %s", base, dir)
}

// dirSize sums regular file sizes. incomplete is true when the walk hit an
// error or could not read a path; Size then understates the tree.
func dirSize(path string) (total int64, incomplete bool) {
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			incomplete = true
			return nil
		}
		if info != nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	if err != nil {
		incomplete = true
	}
	return total, incomplete
}

// ReadableBytes converts bytes to a human-readable string.
func ReadableBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	if n < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	if n < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB", float64(n)/(1024*1024*1024))
}
