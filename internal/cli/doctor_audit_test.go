package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lcajigasm/omega/internal/quarantine"
)

func TestDoctorReportsBrokenAudit(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	writeDoctorConfig(t, "invalid = [")
	path := quarantine.DefaultAuditPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	info := doctorInfo()
	if info.OK || info.AuditError == "" || !strings.Contains(strings.Join(info.Lines, "\n"), "audit.log") {
		t.Fatalf("doctor: %+v", info)
	}
}
