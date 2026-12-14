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

// Keep delimiters intact when scrubbing a serialized JSON report.
var userinfo = regexp.MustCompile(`(://)[^/\s"?#]+@`)
var credentialPattern = regexp.MustCompile(`(?i)(\bbearer[ \t]+|\b(?:[a-z0-9_]*_)?(?:token|password|api[_-]?key|secret)[ \t]*=[ \t]*(?:\\?"|')?)[^\s"'&,;\\]+`)

// Scrub masks credentials, API keys and private key blocks in reports.
func Scrub(s string) string {
	for _, re := range scrubbers {
		s = re.ReplaceAllString(s, "[redacted]")
	}
	s = userinfo.ReplaceAllString(s, "${1}***@")
	return credentialPattern.ReplaceAllString(s, "${1}[redacted]")
}

// ScrubError keeps errors.Is and errors.As working for diagnostic failures
// whose message includes a sensitive path or URL.
func ScrubError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if safe := Scrub(msg); safe != msg {
		return reportError{err, safe}
	}
	return err
}

type reportError struct {
	cause   error
	message string
}

func (e reportError) Error() string { return e.message }
func (e reportError) Unwrap() error { return e.cause }
