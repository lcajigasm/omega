package secrets

import (
	"regexp"
)

// Patterns that must never leave the machine via GUI/JSON/--format paths.
var scrubbers = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(sk-ant-[a-zA-Z0-9_\-]{20,})\b`),
	regexp.MustCompile(`(?i)\b(sk-[a-zA-Z0-9_\-]{20,})\b`),
	regexp.MustCompile(`(?i)\b(ghp_[a-zA-Z0-9]{20,})\b`),
	regexp.MustCompile(`(?i)\b(gho_[a-zA-Z0-9]{20,})\b`),
	regexp.MustCompile(`(?i)\b(xox[baprs]-[a-zA-Z0-9-]{10,})\b`),
	regexp.MustCompile(`(?i)\b(AKIA[0-9A-Z]{16})\b`),
	regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----[\s\S]*?-----END (?:RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----`),
}

// Scrub replaces API keys and private key blocks in s with [redacted].
func Scrub(s string) string {
	for _, re := range scrubbers {
		s = re.ReplaceAllString(s, "[redacted]")
	}
	return s
}
