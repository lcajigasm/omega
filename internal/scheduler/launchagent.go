package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/runner"
	"howett.net/plist"
)

// launchctl distinguishes a missing service (113) from a missing GUI domain.
func launchState() (bool, error) {
	r := run(context.Background(), "launchctl print "+runner.ShellQuote(launchdJob())+" 2>&1", 5*time.Second)
	switch r.ExitCode {
	case 0:
		return true, nil
	case 113:
		return false, nil
	default:
		return false, fmt.Errorf("cannot inspect %s (launchctl %d): %s", launchdJob(), r.ExitCode, strings.TrimSpace(r.Output))
	}
}

func unloadAgent() error {
	r := run(context.Background(), "launchctl bootout "+runner.ShellQuote(launchdJob())+" 2>&1", 10*time.Second)
	loaded, err := launchState()
	if err != nil {
		return err
	}
	if loaded {
		return fmt.Errorf("%s still loaded after bootout (%d): %s", launchdJob(), r.ExitCode, strings.TrimSpace(r.Output))
	}
	return nil
}

func loadAgent(retry bool) error {
	cmd := "launchctl bootstrap " + runner.ShellQuote(launchdDomain()) + " " + runner.ShellQuote(macPlistPath()) + " 2>&1"
	r := run(context.Background(), cmd, 10*time.Second)
	if r.ExitCode != 0 && retry {
		time.Sleep(settle)
		r = run(context.Background(), cmd, 10*time.Second)
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("launchd did not accept the job (%d): %s", r.ExitCode, strings.TrimSpace(r.Output))
	}
	loaded, err := launchState()
	if err != nil {
		return err
	}
	if !loaded {
		return errors.New("launchd did not list the job after loading it")
	}
	return nil
}

func stageAgent(data []byte, mode os.FileMode) (string, error) {
	path := macPlistPath()
	f, err := os.CreateTemp(filepath.Dir(path), ".omega-agent-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err == nil {
		var b []byte
		b, err = os.ReadFile(name)
		if err == nil {
			var job struct {
				Label            string
				ProgramArguments []string
			}
			_, err = plist.Unmarshal(b, &job)
			if err == nil && (job.Label != macLaunchAgentLabel || len(job.ProgramArguments) == 0) {
				err = errors.New("unexpected LaunchAgent definition")
			}
		}
	}
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

func replaceAgent(content string) error {
	path := macPlistPath()
	next, err := stageAgent([]byte(content), 0600)
	if err != nil {
		return err
	}
	defer os.Remove(next)
	active, err := launchState()
	if err != nil {
		return err
	}
	var backup string
	fi, err := os.Lstat(path)
	if err == nil {
		if !fi.Mode().IsRegular() {
			return fmt.Errorf("unexpected LaunchAgent file %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		backup, err = stageAgent(data, fi.Mode().Perm())
		if err != nil {
			return fmt.Errorf("cannot preserve previous LaunchAgent: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) || active {
		return fmt.Errorf("cannot recover previous LaunchAgent: %w", err)
	}
	if active {
		if err := unloadAgent(); err != nil {
			_ = os.Remove(backup)
			return err
		}
	}
	if err := os.Rename(next, path); err != nil {
		if backup != "" {
			_ = os.Remove(backup)
		}
		if active {
			return errors.Join(err, loadAgent(true))
		}
		return err
	}
	if err := loadAgent(active); err != nil {
		// A bootstrap may have succeeded even if verification failed.
		loaded, check := launchState()
		if check != nil || loaded {
			check = unloadAgent()
		}
		if backup != "" {
			if restore := os.Rename(backup, path); restore != nil {
				return errors.Join(err, check, fmt.Errorf("previous job saved at %s: %w", backup, restore))
			}
			if active && check == nil {
				check = loadAgent(true)
			}
		} else if check == nil {
			check = os.Remove(path)
		}
		if check != nil {
			return errors.Join(err, fmt.Errorf("check launchd and %s before retrying: %w", path, check))
		}
		return err
	}
	if backup != "" {
		return os.Remove(backup)
	}
	return nil
}
