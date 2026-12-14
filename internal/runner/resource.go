package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// The catalogue registers the final, platform-specific command. This keeps
// the lock below the CLI, agent and scheduler, without parsing shell text.
var mutationResources sync.Map

func RegisterMutation(command, resource string) {
	if command != "" && resource != "" {
		mutationResources.Store(command, resource)
	}
}

func reserve(command string) (*os.File, error) {
	value, ok := mutationResources.Load(command)
	if !ok {
		return nil, nil
	}
	resource := value.(string)
	if !filepath.IsLocal(resource) || filepath.Base(resource) != resource {
		return nil, fmt.Errorf("invalid resource %q", resource)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".local", "state", "omega", "locks")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.OpenFile(resource+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	// Leave the inode in place so competing processes always lock the same file.
	if err = tryResourceLock(f); err != nil {
		f.Close()
		return nil, fmt.Errorf("cannot reserve %s: %w", resource, err)
	}
	return f, nil
}
