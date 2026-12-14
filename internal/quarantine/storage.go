package quarantine

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Lock a stable sibling because replacing the data file changes its inode.
// Closing the descriptor releases the lock, including on process exit.
func acquire(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = lockFile(f); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	return syncDir(dir)
}

func newID() string {
	var b [16]byte
	rand.Read(b[:])
	return fmt.Sprintf("%x", b)
}

func (j *Journal) transaction(fn func() error) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	lock, err := acquire(j.path)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = j.load(); err != nil {
		return err
	}
	if fn == nil {
		return nil
	}
	if err = fn(); err != nil {
		// Reflect the durable state even if the last write failed.
		return errors.Join(err, j.load())
	}
	return nil
}

func (j *Journal) load() error {
	data, err := os.ReadFile(j.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var entries []Entry
	if len(data) > 0 {
		if err = json.Unmarshal(data, &entries); err != nil {
			return fmt.Errorf("corrupt journal: %w", err)
		}
	}
	changed := false
	seen := map[string]bool{}
	j.entries = entries[:0]
	for _, e := range entries {
		if e.ID == "" || seen[e.ID] {
			e.ID = newID()
			changed = true
		}
		seen[e.ID] = true
		if e.Intent != "" {
			keep, err := reconcile(e)
			if err != nil {
				return fmt.Errorf("recover %s %q (trash %q): %w", e.Intent, e.Original, e.Moved, err)
			}
			changed = true
			if !keep {
				continue
			}
			e.Intent = ""
			e.SourceID = ""
		}
		j.entries = append(j.entries, e)
	}
	if changed {
		return j.save()
	}
	return nil
}

// Recovery only updates metadata. Never replay a destructive operation.
func reconcile(e Entry) (bool, error) {
	trashInfo, err := os.Lstat(e.Moved)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	inTrash := err == nil
	switch e.Intent {
	case "delete":
		return inTrash, nil
	case "restore", "move":
		originalInfo, err := os.Lstat(e.Original)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
		if !inTrash && err != nil {
			return false, errors.New("both paths missing")
		}
		if e.Intent == "move" && e.SourceID != "" {
			// A different file may have appeared at either path during downtime.
			if inTrash && moveIdentity(trashInfo) == e.SourceID {
				return true, nil
			}
			if err == nil && moveIdentity(originalInfo) == e.SourceID {
				return false, nil
			}
			return false, errors.New("neither path matches the recorded source")
		}
		if e.Intent == "move" && inTrash && err == nil {
			return false, errors.New("both paths occupied; inspect copies before retrying")
		}
		return inTrash, nil
	default:
		return false, fmt.Errorf("unknown intent %q", e.Intent)
	}
}

func (j *Journal) save() error {
	data, err := json.Marshal(j.entries)
	if err != nil {
		return err
	}
	return j.write(j.path, data)
}
