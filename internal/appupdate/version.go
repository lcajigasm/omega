package appupdate

import (
	"regexp"
	"strconv"
	"strings"
)

var numericPrefix = regexp.MustCompile(`^[0-9]+`)

// versionOlder reports whether installed is strictly older than latest.
func versionOlder(installed, latest string) bool {
	return compareVersions(normalizeVer(installed), normalizeVer(latest)) < 0
}

func normalizeVer(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "+-"); i > 0 {
		v = v[:i]
	}
	return v
}

func compareVersions(a, b string) int {
	ap := strings.Split(a, ".")
	bp := strings.Split(b, ".")
	n := len(ap)
	if len(bp) > n {
		n = len(bp)
	}
	for i := 0; i < n; i++ {
		var av, bv int
		if i < len(ap) {
			av = leadingInt(ap[i])
		}
		if i < len(bp) {
			bv = leadingInt(bp[i])
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return 0
}

func leadingInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	m := numericPrefix.FindString(s)
	if m == "" {
		return 0
	}
	n, _ := strconv.Atoi(m)
	return n
}
