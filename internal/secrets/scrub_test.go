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

func TestScrubReportCredentials(t *testing.T) {
	for in, want := range map[string]string{
		`https://user:dummy@proxy.invalid/?access_token=dummy&ok=yes`: `https://***@proxy.invalid/?access_token=[redacted]&ok=yes`,
		`Authorization: Bearer dummy`:                                 `Authorization: Bearer [redacted]`,
		`{"line":"API_KEY=\"dummy\""}`:                                `{"line":"API_KEY=\"[redacted]\""}`,
		`/tmp/password.txt https://proxy.invalid/a@b`:                 `/tmp/password.txt https://proxy.invalid/a@b`,
	} {
		if got := Scrub(in); got != want {
			t.Errorf("Scrub(%q) = %q, want %q", in, got, want)
		}
	}
}
