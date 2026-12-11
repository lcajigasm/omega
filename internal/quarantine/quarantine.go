// Package quarantine provides a trash-first, undo-capable deletion system.
// Every mutation goes through the Journal, which records the original path,
// where it was moved, and an optional TTL. omega restore reverts entries.
// MCP tools only ever work with quarantine — no permanent deletions.
package quarantine

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"
)

// Entry records one item that was moved away from its original location.
type Entry struct {
	// Original is the path the item had before being moved.
	Original string `json:"original"`
	// Moved is where it currently lives (Trash or a quarantine dir).
	Moved string `json:"moved"`
	// Size is the size in bytes of the moved item.
	Size int64 `json:"size"`
	// MovedAt is when it was moved away.
	MovedAt time.Time `json:"moved_at"`
	// TTL is how long it should stay in quarantine before auto-purge,
	// or zero for no expiry (manual delete only).
	TTL time.Duration `json:"ttl,omitempty"`
	// Category is a high-level label (clean, disk, uninstall, deepclean).
	Category string `json:"category,omitempty"`
	// ID is a stable identifier for this entry across scans.
	ID string `json:"id,omitempty"`
}

// Journal stores all entries in a single JSON file.
type Journal struct {
	mu      sync.Mutex
	entries []Entry
	path    string
	audit   *AuditLog // optional; when set, Move/Restore/Delete append here
}

var errNotFound = errors.New("entry not found in journal")

// Open reads an existing journal at path, or creates one.
func Open(path string) (*Journal, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	j := &Journal{path: path}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &j.entries); err != nil {
			return nil, fmt.Errorf("corrupt journal: %w", err)
		}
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
	}
	return j, nil
}

// SetAudit attaches an audit log. Tests use this; OpenDefault sets the default.
func (j *Journal) SetAudit(a *AuditLog) { j.audit = a }

// Audit returns the attached audit log, or nil.
func (j *Journal) Audit() *AuditLog { return j.audit }

// Path returns the journal file path.
func (j *Journal) Path() string { return j.path }

func (j *Journal) auditAppend(action, target, category, details string) {
	if j == nil || j.audit == nil {
		return
	}
	_, _ = j.audit.Append(action, target, category, details)
}

// Save writes the journal to disk. Callers must hold j.mu.
func (j *Journal) save() error {
	data, err := json.Marshal(j.entries)
	if err != nil {
		return err
	}
	dir := filepath.Dir(j.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(j.path, data, 0o600)
}

// Add records an entry. If the entry already exists (same Original), it is
// updated with the new Moved location.
func (j *Journal) Add(e Entry) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	for i, existing := range j.entries {
		if existing.Original == e.Original {
			j.entries[i] = e
			return j.save()
		}
	}
	j.entries = append(j.entries, e)
	return j.save()
}

// Remove deletes an entry from the journal (does not delete the file).
func (j *Journal) Remove(original string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	for i, e := range j.entries {
		if e.Original == original {
			j.entries = append(j.entries[:i], j.entries[i+1:]...)
			return j.save()
		}
	}
	return errNotFound
}

// Find returns the entry for a given original path.
func (j *Journal) Find(original string) (Entry, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, e := range j.entries {
		if e.Original == original {
			return e, true
		}
	}
	return Entry{}, false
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

// Expired returns entries whose TTL has elapsed, or whose TTL is zero and
// were moved more than defaultMaxAge ago.
func (j *Journal) Expired() []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.filter(func(e Entry) bool {
		if e.TTL > 0 && time.Now().After(e.MovedAt.Add(e.TTL)) {
			return true
		}
		return time.Now().After(e.MovedAt.Add(defaultMaxAge))
	})
}

// Pending returns entries not yet expired (for restore UI).
func (j *Journal) Pending() []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.filter(func(e Entry) bool {
		if e.TTL > 0 {
			return time.Now().Before(e.MovedAt.Add(e.TTL))
		}
		return time.Now().Before(e.MovedAt.Add(defaultMaxAge))
	})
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
	j.mu.Lock()
	defer j.mu.Unlock()
	j.entries = nil
	return j.save()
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
	moved, err := moveUnique(original, trash)
	if err != nil {
		return Entry{}, err
	}
	e := Entry{
		Original: original,
		Moved:    moved,
		Size:     dirSize(moved),
		MovedAt:  time.Now(),
		TTL:      ttl,
		Category: category,
		ID:       digestID(original),
	}
	if err := journal.Add(e); err != nil {
		return e, err
	}
	journal.auditAppend("quarantine_move", original, category, e.Moved)
	return e, nil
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

// Restore moves an item back from where the journal says it went.
func Restore(journal *Journal, original string) error {
	e, ok := journal.Find(original)
	if !ok {
		return errNotFound
	}
	if e.Moved == "" {
		return errors.New("no moved path recorded")
	}
	dest := e.Original
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := os.Rename(e.Moved, dest); err != nil {
		return err
	}
	if err := journal.Remove(original); err != nil {
		return err
	}
	journal.auditAppend("quarantine_restore", original, e.Category, e.Moved)
	return nil
}

// RestoreAll restores every pending entry from the journal.
func RestoreAll(journal *Journal) error {
	for _, e := range journal.Pending() {
		if err := Restore(journal, e.Original); err != nil {
			continue // Continue with others.
		}
	}
	return nil
}

// Delete removes an entry permanently from the quarantine and the journal.
func Delete(journal *Journal, original string) error {
	e, ok := journal.Find(original)
	if !ok {
		return errNotFound
	}
	os.RemoveAll(e.Moved)
	if err := journal.Remove(original); err != nil {
		return err
	}
	journal.auditAppend("quarantine_delete", original, e.Category, e.Moved)
	return nil
}

// DeleteExpired removes all expired entries from the journal and deletes
// their moved files.
func DeleteExpired(journal *Journal) error {
	for _, e := range journal.Expired() {
		if err := Delete(journal, e.Original); err != nil {
			// Continue.
		}
	}
	return nil
}

// MoveRecord adds a journal entry without actually moving the file.
// Useful for tests and for plan-based workflows.
func MoveRecord(journal *Journal, original, moved string, category string, ttl time.Duration) (Entry, error) {
	info, _ := os.Lstat(moved)
	e := Entry{
		Original: original,
		Moved:    moved,
		Size:     info.Size(),
		MovedAt:  time.Now(),
		TTL:      ttl,
		Category: category,
		ID:       digestID(original),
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
		ID:       digestID(original),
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

// moveUnique moves path into dir under a name nothing there has: its own,
// or with " 2", " 3"… added. It never replaces what is in dir.
func moveUnique(path, dir string) (string, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	base := filepath.Base(path)
	stem, ext := base, ""
	// The number goes before the extension of a file and of an app bundle;
	// other folders have dots in their names that are not extensions.
	if !fi.IsDir() || filepath.Ext(base) != "" && !fi.IsDir() {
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
		if fi.IsDir() {
			if _, err := os.Lstat(dest); err == nil {
				continue
			}
			err := os.Rename(path, dest)
			if err == nil {
				return dest, nil
			}
			if _, statErr := os.Lstat(path); statErr != nil {
				return "", err
			}
			if _, statErr := os.Lstat(dest); statErr == nil {
				continue // taken in the meantime
			}
			return "", err
		}
		// A file: hold the name with an empty file made by this call, which
		// fails when the name is taken, and move over that.
		hold, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		hold.Close()
		if err := os.Rename(path, dest); err != nil {
			os.Remove(dest)
			return "", err
		}
		return dest, nil
	}
	return "", fmt.Errorf("no free name for %s in %s", base, dir)
}

func dirSize(path string) int64 {
	var total int64
	_ = filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func digestID(original string) string {
	h := sha256.Sum256([]byte(original))
	return fmt.Sprintf("%x", h[:8]) // 8-byte hex = 16 chars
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
