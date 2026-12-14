// Package telemetry writes an opt-in local log of anonymous events.
// Nothing is sent anywhere. A line holds an allowlisted name, the OS,
// the architecture, the omega version and the time. Prompts, paths,
// hostnames and panic text are refused.
package telemetry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/secrets"
)

const (
	// Off is the default: Record writes nothing.
	Off = "off"
	// On is the only value that records.
	On = "on"
)

// allowed is the whole vocabulary. A new name is a code change, reviewed,
// so a caller cannot invent "prompt" or a path and have it stored.
var allowed = map[string]bool{
	"crash":            true,
	"cli.telemetry":    true,
	"cli.export_diff":  true,
	"cli.agents_watch": true,
	"cli.rescue":       true,
	"cli.steps_verify": true,
}

// nameOK is a second gate in front of the allowlist: slashes, spaces and
// home shortcuts never match, even if a name were added by mistake.
var nameOK = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

var versionOK = regexp.MustCompile(`^v?[0-9]+(?:\.[0-9]+){0,2}(?:-(?:alpha|beta|rc)[.0-9]*)?$`)

// Event is one line of telemetry.jsonl.
type Event struct {
	Name    string `json:"name"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
	Version string `json:"version"`
	Time    string `json:"time"`
}

// Enabled reports whether the config value is the explicit opt-in.
// Empty and "off" are the same.
func Enabled(v string) bool {
	return strings.EqualFold(strings.TrimSpace(v), On)
}

// Path is the local file. It is not written into the file itself.
func Path() string {
	return filepath.Join(config.StateDir(), "telemetry.jsonl")
}

// MaxBytes bounds local retention. Start a fresh log at the limit.
const MaxBytes = 1 << 20

// Erase verifies that the local event log is absent.
func Erase() error {
	if err := os.Remove(Path()); err != nil && !os.IsNotExist(err) {
		return secrets.ScrubError(err)
	}
	if _, err := os.Lstat(Path()); !os.IsNotExist(err) {
		return fmt.Errorf("could not verify telemetry deletion")
	}
	return nil
}

// Record appends one event when consent is on. With consent off it
// returns nil and writes nothing, including for a name it would reject.
func Record(consent, name, version string) error {
	if !Enabled(consent) {
		return nil
	}
	name = strings.TrimSpace(name)
	if !nameOK.MatchString(name) || strings.ContainsAny(name, "/\\~ ") || !allowed[name] {
		return fmt.Errorf("telemetry: event is not recorded")
	}
	if !versionOK.MatchString(version) {
		version = "dev"
	}
	line, err := json.Marshal(Event{
		Name:    name,
		OS:      runtime.GOOS,
		Arch:    runtime.GOARCH,
		Version: version,
		Time:    time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return secrets.ScrubError(err)
	}
	if err := os.MkdirAll(config.StateDir(), 0o700); err != nil {
		return secrets.ScrubError(err)
	}
	if info, err := os.Lstat(Path()); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("telemetry log must be a regular file")
		}
		if info.Size()+int64(len(line))+1 > MaxBytes {
			if err := Erase(); err != nil {
				return err
			}
		}
	}
	f, err := os.OpenFile(Path(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return secrets.ScrubError(err)
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return secrets.ScrubError(err)
}
