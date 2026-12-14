// Package quarantine provides a quarantine journal that records moves to
// Trash, plus an append-only, hash-chained audit log for mutation tracking.
//
// The audit log makes tampering detectable: altering or inserting a past
// entry changes its SHA-256 digest and invalidates every subsequent entry.
package quarantine

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AuditEntry records one mutation in the hash-chained audit log.
type AuditEntry struct {
	Seq      int64  `json:"seq"`      // monotonically increasing
	Time     string `json:"time"`     // RFC 3339
	Digest   string `json:"digest"`   // SHA-256 of previous entry (hex)
	PrevSeq  int64  `json:"prev_seq"` // sequence of the previous entry (0 = first)
	Action   string `json:"action"`   // e.g. "quarantine_move", "quarantine_restore", "quarantine_delete"
	Target   string `json:"target"`   // original path or identifier
	Category string `json:"category,omitempty"`
	Details  string `json:"details,omitempty"` // extra context
}

// AuditLog is the append-only, hash-chained audit log.
type AuditLog struct {
	mu      sync.Mutex
	path    string
	entries []AuditEntry // in-memory cache; seq 0 is a sentinel with prev_seq=0 and empty digest
	seq     int64        // next sequence number to assign
}

// OpenAuditLog reads an existing audit log at path, or creates one.
func OpenAuditLog(path string) (*AuditLog, error) {
	lock, err := acquire(path)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	return readAudit(path)
}

func readAudit(path string) (*AuditLog, error) {
	l := &AuditLog{path: path, entries: make([]AuditEntry, 1)} // sentinel at index 0
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return l, l.save()
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	// Buffer up to 16 MB for very large logs.
	scanner.Buffer(make([]byte, 1<<20), 16<<20)
	var lineNum int
	entries := make([]AuditEntry, 0, 8)
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if line == "" {
			continue
		}
		var e AuditEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, fmt.Errorf("parse audit log line %d: %w", lineNum, err)
		}
		if e.Seq < 0 {
			return nil, fmt.Errorf("negative sequence number at line %d", lineNum)
		}
		if e.Seq != 0 && e.PrevSeq < 0 {
			return nil, fmt.Errorf("negative prev_seq at line %d", lineNum)
		}
		entries = append(entries, e)
		l.seq = e.Seq
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read audit log: %w", err)
	}
	if len(entries) == 0 {
		return nil, errors.New("empty audit log: missing sentinel")
	}
	l.entries = entries
	// Verify chain integrity on load so a corrupt log fails closed.
	if err := l.verifyChain(); err != nil {
		return nil, fmt.Errorf("audit log integrity check failed: %w", err)
	}
	return l, nil
}

// Path returns the path of the audit log file.
func (l *AuditLog) Path() string { return l.path }

// Append adds a new entry. The sequence number is assigned automatically.
// The digest is the SHA-256 hex of the previous entry's full JSON.
func (l *AuditLog) Append(action, target, category, details string) (*AuditEntry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	lock, err := acquire(l.path)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := auditWritable(l.path); err != nil {
		return nil, err
	}
	current, err := readAudit(l.path)
	if err != nil {
		return nil, err
	}
	prev := current.lastEntry()
	current.seq++
	now := time.Now().UTC().Format(time.RFC3339)
	tmp := AuditEntry{
		Seq:      current.seq,
		Time:     now,
		PrevSeq:  prev.Seq,
		Action:   action,
		Target:   target,
		Category: category,
		Details:  details,
	}
	prevJSON, err := json.Marshal(prev)
	if err != nil {
		return nil, fmt.Errorf("marshal prev entry: %w", err)
	}
	h := sha256.New()
	h.Write(prevJSON)
	tmp.Digest = hex.EncodeToString(h.Sum(nil))
	current.entries = append(current.entries, tmp)
	if err := current.save(); err != nil {
		return nil, fmt.Errorf("write audit log: %w", err)
	}
	l.entries, l.seq = current.entries, current.seq
	return &tmp, nil
}

// Entries returns all entries sorted by sequence ascending.
func (l *AuditLog) Entries() []AuditEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]AuditEntry, len(l.entries)-1) // skip sentinel
	copy(out, l.entries[1:])
	return out
}

// LastSeq returns the sequence number of the last entry (0 if empty).
func (l *AuditLog) LastSeq() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.seq
}

// Verify checks that every entry's digest matches the SHA-256 of the previous
// entry's canonical JSON. Returns nil if the chain is valid.
func (l *AuditLog) Verify() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.verifyChain()
}

// DefaultMaxAgeAudit returns 90 days — the default retention for audit entries.
func DefaultMaxAgeAudit() time.Duration { return 90 * 24 * time.Hour }

// DefaultAuditPath returns the default path for the audit log file.
func DefaultAuditPath() string {
	base := xdgStateHome()
	return filepath.Join(base, "omega", "audit.log")
}

// --- helpers ---

func (l *AuditLog) lastEntry() AuditEntry {
	if len(l.entries) == 0 {
		return AuditEntry{}
	}
	return l.entries[len(l.entries)-1]
}

func (l *AuditLog) verifyChain() error {
	if len(l.entries) == 0 || l.entries[0] != (AuditEntry{}) {
		return errors.New("invalid audit sentinel")
	}
	for i := 1; i < len(l.entries); i++ {
		cur := l.entries[i]
		if cur.Seq != int64(i) {
			return fmt.Errorf("invalid audit sequence %d at index %d", cur.Seq, i)
		}
		prev := l.entries[i-1]
		prevJSON, err := json.Marshal(prev)
		if err != nil {
			return fmt.Errorf("marshal entry %d: %w", cur.Seq, err)
		}
		h := sha256.New()
		h.Write(prevJSON)
		want := hex.EncodeToString(h.Sum(nil))
		if cur.Digest != want {
			return fmt.Errorf("seq %d: digest mismatch (expected %s, got %s)", cur.Seq, want, cur.Digest)
		}
		if cur.PrevSeq != prev.Seq {
			return fmt.Errorf("seq %d: prev_seq mismatch (expected %d, got %d)", cur.Seq, prev.Seq, cur.PrevSeq)
		}
	}
	return nil
}

func (l *AuditLog) save() error {
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	for _, e := range l.entries {
		if err := enc.Encode(e); err != nil {
			return err
		}
	}
	return atomicWrite(l.path, data.Bytes())
}

func auditWritable(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	return f.Close()
}

// CheckAudit checks chain integrity and whether a replacement can be written.
func CheckAudit(path string) error {
	lock, err := acquire(path)
	if err != nil {
		return err
	}
	defer lock.Close()
	if _, err := readAudit(path); err != nil {
		return err
	}
	if err := auditWritable(path); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".audit-check-*")
	if err != nil {
		return err
	}
	return errors.Join(f.Close(), os.Remove(f.Name()))
}

func xdgStateHome() string {
	if e := os.Getenv("XDG_STATE_HOME"); e != "" {
		return e
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state")
}
