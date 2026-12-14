package scheduler

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/lcajigasm/omega/internal/config"
)

// Run is written only after a scheduled command returns.
type Run struct {
	Deferred   string    `json:"deferred,omitempty"`
	Task       string    `json:"task"`
	Started    time.Time `json:"started"`
	DurationMS int64     `json:"duration_ms"`
	Exit       int       `json:"exit"`
}

type Installation struct {
	Task         string
	Interval     string
	Hour, Minute int
	InstalledAt  time.Time
}

func saveState(name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	dir := config.StateDir()
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+name+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

func (r Run) Save() error { return saveState("schedule-run.json", r) }

func LastRun() (Run, error) {
	var r Run
	b, err := os.ReadFile(filepath.Join(config.StateDir(), "schedule-run.json"))
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	return r, err
}

func InstalledSchedule() (Installation, error) {
	var i Installation
	b, err := os.ReadFile(filepath.Join(config.StateDir(), "schedule-install.json"))
	if err == nil {
		err = json.Unmarshal(b, &i)
	}
	return i, err
}

func clearInstallation() error {
	err := os.Remove(filepath.Join(config.StateDir(), "schedule-install.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
