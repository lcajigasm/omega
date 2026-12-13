// Package plan provides content-addressed plans with SHA-256 digests.
// A plan is a JSON document listing mutations; apply refuses to run if
// the document has changed since plan was written (guarding against the
// world changing between plan and apply).
//
// Schema: plan → digest → apply (same digest) → done.
// If the digest doesn't match, apply refuses with a clear message.
package plan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Mutation records one planned mutation.
type Mutation struct {
	// ID is a stable identifier for this mutation (used by quarantine).
	ID string `json:"id"`
	// Action is what to do:
	//   "quarantine" / "delete" — move Original to Trash and journal it
	//   "restore" — move Moved back to Original
	//   "purge" — permanently remove a quarantined item
	//   "keep" — no-op
	Action string `json:"action"`
	// Original is the path the item had before quarantine.
	Original string `json:"original,omitempty"`
	// Moved is where the item currently lives (quarantine path).
	Moved string `json:"moved,omitempty"`
	// Category is the source (clean, disk, uninstall, deepclean).
	Category string `json:"category,omitempty"`
	// Size is the size in bytes (used to detect the world changing).
	Size int64 `json:"size,omitempty"`
	// Reason explains why this action was recommended.
	Reason string `json:"reason,omitempty"`
	// Evidence is what supported the recommendation: a dry-run command, or
	// "size N, age, ownership" from the file's size and modification time.
	// omitempty keeps plans written before this field readable.
	Evidence string `json:"evidence,omitempty"`
	// TTL is the time-to-live for quarantine entries.
	TTL string `json:"ttl,omitempty"`
}

// DefaultApplyTTL is how long a freshly written plan stays valid for apply.
const DefaultApplyTTL = time.Hour

// Plan is a content-addressed list of mutations with a digest.
type Plan struct {
	// Version of the plan schema.
	Version int `json:"version"`
	// WrittenAt is when the plan was generated.
	WrittenAt time.Time `json:"written_at"`
	// ExpiresAt is when the plan expires (nil = no expiry).
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Digest is the SHA-256 of the plan body (excluding Digest itself).
	Digest string `json:"digest"`
	// Mutations lists the planned actions.
	Mutations []Mutation `json:"mutations"`
}

// Generate creates a new plan from mutations and computes its digest.
func Generate(mutations []Mutation, ttl time.Duration) (*Plan, error) {
	now := time.Now()
	plan := &Plan{
		Version:   1,
		WrittenAt: now,
		Mutations: mutations,
	}
	if ttl > 0 {
		exp := now.Add(ttl)
		plan.ExpiresAt = &exp
	}
	plan.Digest = digest(plan)
	return plan, nil
}

// Load reads a plan from a JSON file.
func Load(path string) (*Plan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Plan
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("invalid plan: %w", err)
	}
	return &p, nil
}

// Save writes the plan to a JSON file.
func (p *Plan) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// Valid checks whether the plan's digest matches and whether it has expired.
func (p *Plan) Valid() error {
	if p.Digest == "" {
		return errors.New("plan has no digest")
	}
	if expected := digest(p); p.Digest != expected {
		return fmt.Errorf("plan digest mismatch: file=%s, expected=%s (content changed since plan)", p.Digest, expected)
	}
	if p.ExpiresAt != nil && time.Now().After(*p.ExpiresAt) {
		return fmt.Errorf("plan expired at %s", p.ExpiresAt.Format(time.RFC3339))
	}
	return nil
}

// TotalSize adds up the sizes of all mutations.
func (p *Plan) TotalSize() int64 {
	var total int64
	for _, m := range p.Mutations {
		total += m.Size
	}
	return total
}

// MutationsByCategory groups mutations by their category.
func (p *Plan) MutationsByCategory() map[string][]Mutation {
	m := make(map[string][]Mutation)
	for _, mut := range p.Mutations {
		if mut.Category != "" {
			m[mut.Category] = append(m[mut.Category], mut)
		}
	}
	return m
}

// digest computes the SHA-256 of the plan body (everything except Digest).
func digest(p *Plan) string {
	// Create a copy without Digest to compute hash.
	clone := *p
	clone.Digest = ""
	data, _ := json.Marshal(clone)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// DefaultPath returns the default plan file path.
func DefaultPath() string {
	home, _ := os.UserHomeDir()
	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		stateDir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(stateDir, "omega", "latest-plan.json")
}

// WriteTemporary creates a plan in a temporary file and returns its path.
// The caller should move it to the final path after verifying.
func WriteTemporary(plan *Plan) (string, error) {
	dir, err := os.MkdirTemp("", "omega-plan-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "plan.json")
	if err := plan.Save(path); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return path, nil
}

// MutationsForAction returns mutations matching an action.
func (p *Plan) MutationsForAction(action string) []Mutation {
	var out []Mutation
	for _, m := range p.Mutations {
		if m.Action == action {
			out = append(out, m)
		}
	}
	return out
}

// FileExists reports whether every mutation that needs a path on disk still
// finds it. Prefer Precondition, which also checks sizes.
func (p *Plan) FileExists() bool {
	return p.worldOK() == nil
}

func (p *Plan) worldOK() error {
	for _, m := range p.Mutations {
		switch m.Action {
		case "keep", "":
			continue
		case "restore", "purge":
			path := m.Moved
			if path == "" {
				path = m.Original
			}
			if path == "" {
				return fmt.Errorf("mutation %s (%s) has no path", m.ID, m.Action)
			}
			if _, err := os.Lstat(path); err != nil {
				return fmt.Errorf("planned %s target missing (%s): the world changed since the plan", m.Action, path)
			}
		case "quarantine", "delete":
			if m.Original == "" {
				return fmt.Errorf("mutation %s has no original path", m.ID)
			}
			fi, err := os.Lstat(m.Original)
			if err != nil {
				return fmt.Errorf("planned path missing (%s): the world changed since the plan", m.Original)
			}
			if m.Size > 0 {
				got := fi.Size()
				if fi.IsDir() {
					got = dirSize(m.Original)
				}
				if got != m.Size {
					return fmt.Errorf("planned path size changed (%s): was %d, now %d", m.Original, m.Size, got)
				}
			}
		default:
			return fmt.Errorf("unknown plan action %q", m.Action)
		}
	}
	return nil
}

// Precondition checks that the plan digest is intact, it has not expired,
// and the paths it names still match what was planned.
func (p *Plan) Precondition() error {
	if err := p.Valid(); err != nil {
		return err
	}
	return p.worldOK()
}

// FromPaths builds a quarantine plan for the given absolute paths.
func FromPaths(paths []string, category, reason string) (*Plan, error) {
	var muts []Mutation
	for _, p := range paths {
		fi, err := os.Lstat(p)
		if err != nil {
			return nil, err
		}
		size := fi.Size()
		if fi.IsDir() {
			size = dirSize(p)
		}
		h := sha256.Sum256([]byte(p))
		muts = append(muts, Mutation{
			ID:       hex.EncodeToString(h[:8]),
			Action:   "quarantine",
			Original: p,
			Category: category,
			Size:     size,
			Reason:   reason,
			Evidence: fileEvidence(fi, size),
		})
	}
	return Generate(muts, DefaultApplyTTL)
}

// fileEvidence describes one path from the stat already in hand: size and
// modification time, plus ownership. It does not walk the disk.
func fileEvidence(fi os.FileInfo, size int64) string {
	return fmt.Sprintf("size %d, age %s, ownership %s", size, ageOf(fi.ModTime()), ownership(fi))
}

func ageOf(mod time.Time) string {
	d := time.Since(mod)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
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

// SizeBytes returns the JSON size of the plan on disk.
func (p *Plan) SizeBytes() int {
	data, _ := json.Marshal(p)
	return len(data)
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
