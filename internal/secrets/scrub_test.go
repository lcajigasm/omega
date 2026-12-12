package secrets

import (
	"strings"
	"testing"
)

func TestScrubAPIKeysAndPrivateKey(t *testing.T) {
	in := `key=sk-ant-api03-ABCDEFGHIJKLMNOPQRSTUVWX and sk-proj-abcdefghijklmnopqrst and ghp_abcdefghijklmnopqrstuv and -----BEGIN RSA PRIVATE KEY-----\nMIIE\n-----END RSA PRIVATE KEY-----`
	out := Scrub(in)
	for _, bad := range []string{"sk-ant-api03", "sk-proj-", "ghp_", "BEGIN RSA"} {
		if strings.Contains(out, bad) {
			t.Fatalf("still contains %q: %s", bad, out)
		}
	}
	if !strings.Contains(out, "[redacted]") {
		t.Fatalf("expected redaction: %s", out)
	}
}
