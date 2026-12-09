package steps

import (
	"os"
	"testing"

	"github.com/lcajigasm/omega/internal/safety"
)

// No catalogue step may be a command the safety policy refuses outright,
// and ids must be unique within a system: the agent runs steps by id.
// Test from both the repository directory and $HOME, because users most often
// run omega from their home directory.
func TestStepsAreRunnable(t *testing.T) {
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dirs := []string{origWD}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != origWD {
		dirs = append(dirs, home)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	for _, dir := range dirs {
		if err := os.Chdir(dir); err != nil {
			t.Fatalf("chdir %s: %v", dir, err)
		}
		for _, goos := range []string{"darwin", "linux", "windows"} {
			seen := map[string]bool{}
			for _, s := range For(goos) {
				if seen[s.ID] {
					t.Errorf("%s: duplicate step id %s", goos, s.ID)
				}
				seen[s.ID] = true
				if safety.Classify(s.Command) == safety.Blocked {
					t.Errorf("cwd=%s %s/%s: the safety policy blocks %q", dir, goos, s.ID, s.Command)
				}
			}
		}
	}
}
