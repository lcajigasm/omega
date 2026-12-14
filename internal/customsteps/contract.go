package customsteps

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/stepsign"
)

var stepID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

func (d CustomStepDef) ValidateContract() error {
	if !stepID.MatchString(d.ID) || strings.TrimSpace(d.Command) == "" {
		return errors.New("invalid step id or empty command")
	}
	if !slices.Contains([]string{"", "linux", "darwin", "windows"}, d.OS) {
		return errors.New("invalid step OS")
	}
	switch d.Version {
	case 0:
		if len(d.Capabilities)+len(d.Permissions) > 0 {
			return errors.New("capabilities and permissions require version 2")
		}
	case 2:
		if !slices.Contains(d.Capabilities, "run") || !slices.Contains(d.Permissions, "shell") {
			return errors.New("version 2 requires run and shell")
		}
		for _, v := range d.Capabilities {
			if !slices.Contains([]string{"run", "detect"}, v) {
				return errors.New("unsupported capability")
			}
		}
		if slices.Contains(d.Capabilities, "detect") != (d.Requires != "") {
			return errors.New("detect and requires must be declared together")
		}
		for _, v := range d.Permissions {
			if !slices.Contains([]string{"shell", "network", "write", "admin"}, v) {
				return errors.New("unsupported permission")
			}
		}
	default:
		return errors.New("unsupported step version")
	}
	return nil
}

// v2 uses a domain separate from legacy IDs and signs all parsed fields.
func (d CustomStepDef) payload() (string, string) {
	if d.Version == 0 {
		return d.ID, d.Command
	}
	d.Signature = ""
	data, _ := json.Marshal(d)
	return "\x00omega-step-v2", string(data)
}

func (d CustomStepDef) Sign(key []byte) string {
	id, body := d.payload()
	return stepsign.Sign(key, id, body)
}

func (d CustomStepDef) Verify(key []byte) error {
	if err := d.ValidateContract(); err != nil {
		return err
	}
	id, body := d.payload()
	if len(key) == 0 || !stepsign.Verify(key, id, body, d.Signature) {
		return errors.New("invalid signature")
	}
	path := filepath.Join(config.Dir(), "steps.revoked")
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cannot read revocations: %w", err)
	}
	if slices.Contains(strings.Fields(string(b)), strings.TrimSpace(d.Signature)) {
		return errors.New("revoked signature")
	}
	return nil
}
