package llm

import (
	"regexp"

	"github.com/lcajigasm/omega/internal/secrets"
)

// Also match JSON-escaped Windows separators. Keep report delimiters intact.
var homePrefix = regexp.MustCompile(`(?i)(?:/(?:users|home)/|[a-z]:[\\/]+users[\\/]+)[^. /\\\s"<>][^/\\\s"<>]*`)
var jsonCredential = regexp.MustCompile(`(?i)("(?:[a-z0-9_]*_)?(?:token|password|api[_-]?key|secret)"\s*:\s*")(?:\\.|[^"\\])*`)

// ExportText masks credentials and personal home prefixes before disclosure.
func ExportText(s string) string {
	s = jsonCredential.ReplaceAllString(s, "${1}[redacted]")
	return homePrefix.ReplaceAllString(secrets.Scrub(s), "~")
}
