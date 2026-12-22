package scheduler

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"howett.net/plist"

	"github.com/lcajigasm/omega/internal/runner"
)

func TestMacAgentRecovery(t *testing.T) {
	for _, mode := range []string{"double rejection", "verification", "bootout denied", "domain unavailable", "inactive", "uninstall"} {
		t.Run(mode, func(t *testing.T) {
			loaded, fail := false, false
			attempts := 0
			fake(t, "darwin", func(cmd string) runner.Result {
				switch {
				case strings.HasPrefix(cmd, "launchctl print"):
					if fail && mode == "domain unavailable" {
						return runner.Result{ExitCode: 125}
					}
					if fail && mode == "verification" && attempts == 1 && loaded {
						return runner.Result{ExitCode: 125}
					}
					if !loaded {
						return runner.Result{ExitCode: 113}
					}
				case strings.HasPrefix(cmd, "launchctl bootout"):
					if fail && (mode == "bootout denied" || mode == "uninstall") {
						return runner.Result{ExitCode: 1}
					}
					loaded = false
				case strings.HasPrefix(cmd, "launchctl bootstrap"):
					if fail {
						attempts++
						if (mode == "double rejection" || mode == "inactive") && attempts <= 2 {
							return runner.Result{ExitCode: 5}
						}
					}
					loaded = true
				}
				return runner.Result{}
			})
			if err := Install("weekly", "quick", 3, 0); err != nil {
				t.Fatal(err)
			}
			previous, err := os.ReadFile(macPlistPath())
			if err != nil {
				t.Fatal(err)
			}
			fail = true
			if mode == "inactive" {
				loaded = false
			}
			if mode == "uninstall" {
				err = Uninstall()
			} else {
				err = Install("daily", "health", 4, 15)
			}
			if err == nil {
				t.Fatal("failure hidden")
			}
			restored, err := os.ReadFile(macPlistPath())
			if err != nil || !bytes.Equal(previous, restored) || loaded != (mode != "inactive") {
				t.Fatalf("restore failed: %v loaded=%v", err, loaded)
			}
			s, err := InstalledSchedule()
			if err != nil || s.Interval != "weekly" || s.Hour != 3 {
				t.Fatalf("metadata %+v, %v", s, err)
			}
			if mode == "double rejection" && attempts != 3 {
				t.Fatalf("expected two rejections and a restore, got %d", attempts)
			}
			fail = false
			if err := Uninstall(); err != nil || loaded {
				t.Fatalf("retry: %v", err)
			}
			if err := Uninstall(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMacScheduleUpgrade(t *testing.T) {
	for _, prefix := range []string{"opt/homebrew", "usr/local"} {
		t.Run(prefix, func(t *testing.T) {
			if runtime.GOOS != "darwin" {
				t.Skip("macOS symlinks")
			}
			loaded := false
			fake(t, "darwin", func(cmd string) runner.Result {
				if strings.HasPrefix(cmd, "launchctl bootstrap") {
					loaded = true
				}
				if strings.HasPrefix(cmd, "launchctl print") && !loaded {
					return runner.Result{ExitCode: 113}
				}
				return runner.Result{}
			})
			root := filepath.Join(t.TempDir(), prefix)
			link := filepath.Join(root, "bin/omega")
			if err := os.MkdirAll(filepath.Dir(link), 0700); err != nil {
				t.Fatal(err)
			}
			install := func(version string) string {
				path := filepath.Join(root, "Cellar/omega", version, "bin/omega")
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(version), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path, link); err != nil {
					t.Fatal(err)
				}
				return path
			}
			old := install("1")
			executable = func() (string, error) { return old, nil }
			if err := Install("daily", "quick", 3, 5); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(link); err != nil {
				t.Fatal(err)
			}
			install("2")
			if err := os.Remove(old); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(macPlistPath())
			if err != nil {
				t.Fatal(err)
			}
			var job struct {
				ProgramArguments      []string
				StartCalendarInterval struct{ Hour, Minute int }
			}
			if _, err := plist.Unmarshal(b, &job); err != nil {
				t.Fatal(err)
			}
			v, err := os.ReadFile(job.ProgramArguments[0])
			if err != nil || string(v) != "2" || job.StartCalendarInterval.Hour != 3 || job.StartCalendarInterval.Minute != 5 {
				t.Fatal(job, err)
			}
		})
	}
}
