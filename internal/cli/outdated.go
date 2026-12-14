package cli

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

// Reliable outdated counts (CLI-05).
//
// Each "what is outdated" check has its own parser. A parser reads the
// manager's structured output where it has one (Homebrew JSON, Chocolatey's
// pipe rows) and otherwise its rows by shape, not by the words around them,
// so a translated header or a long name does not change the count. It
// answers ok=false for anything it does not recognise: a line that is
// neither a row nor the manager's known noise, a summary whose total does
// not match the rows (a truncated listing), an error line from a source
// that could not be read, or a check with no parser at all. An unknown
// format is never a zero.

type outdatedParser func(lines []string) (int, bool)

var outdatedParsers = map[string]outdatedParser{
	"brew-outdated":   parseBrewOutdated,
	"apt-outdated":    parseAptOutdated,
	"dnf-outdated":    parseDnfOutdated,
	"pacman-outdated": parsePacmanOutdated,
	"pamac-outdated":  parsePamacOutdated,
	"zypper-outdated": parseZypperOutdated,
	"snap-outdated":   parseSnapOutdated,
	"apk-outdated":    parseApkOutdated,
	"emerge-outdated": parseEmergeOutdated,
	"xbps-outdated":   parseXbpsOutdated,
	"choco-outdated":  parseChocoOutdated,
	"winget-outdated": parseWingetOutdated,
	"scoop-outdated":  parseScoopOutdated,
}

// parseOutdated returns how many packages a check lists and whether its
// output was understood. Lines are trimmed and empty or spinner-only lines
// dropped before the parser sees them.
func parseOutdated(id, output string) (int, bool) {
	p, ok := outdatedParsers[id]
	if !ok {
		return 0, false
	}
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r", ""), "\n") {
		if strings.Trim(line, "-\\|/ \t") == "" && !isRule(line) {
			continue
		}
		lines = append(lines, strings.TrimRight(line, " \t"))
	}
	return p(lines)
}

// isRule is a table's rule: dashes (and the spaces between columns).
func isRule(line string) bool {
	l := strings.TrimSpace(line)
	return len(l) >= 3 && strings.Trim(l, "-+ ") == "" && strings.Contains(l, "--")
}

func hasPrefixFold(l string, prefixes ...string) bool {
	lower := strings.ToLower(strings.TrimSpace(l))
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

var (
	brewRow      = regexp.MustCompile(`^\S+ \(.+\) (<|!=) \S+( \[.+\])?$`)
	brewBare     = regexp.MustCompile(`^[A-Za-z0-9@+._-]+(/[A-Za-z0-9@+._-]+/[A-Za-z0-9@+._-]+)?$`)
	aptRow       = regexp.MustCompile(`^[^\s/]+/\S+ \S+ \S+ \[.+\]$`)
	progressLine = regexp.MustCompile(`^\S.*\.\.\.(\s*\S+)?$`) // "Listing... Done", "Listando... Hecho"
	elapsed      = regexp.MustCompile(`\b\d+:\d\d:\d\d\b`)     // dnf's metadata age, in any language
	arrowRow     = regexp.MustCompile(`^[a-z0-9@_+][a-z0-9@._+-]* \S+ -> \S+( \[ignored\])?$`)
	countHead    = regexp.MustCompile(`^(\d+) available updates?:$`)
	apkRow       = regexp.MustCompile(`^\((\d+)/(\d+)\) (\S+) `)
	emergeRow    = regexp.MustCompile(`^\[(ebuild|binary)([^\]]*)\]`)
	emergeSum    = regexp.MustCompile(`^Total: (\d+) packages?(?: \(([^)]*)\))?`)
	emergeUp     = regexp.MustCompile(`(\d+) upgrades?`)
	chocoSum     = regexp.MustCompile(`has determined (\d+) package\(s\) (are|is) outdated`)
	leadCount    = regexp.MustCompile(`^(\d+) \S`)
)

// brew outdated --verbose: "git (2.44.0) < 2.45.0", "firefox (124) != 125",
// a bare name without --verbose, or the --json document.
func parseBrewOutdated(lines []string) (int, bool) {
	all := strings.TrimSpace(strings.Join(lines, "\n"))
	if strings.HasPrefix(all, "{") {
		var doc struct {
			Formulae *[]json.RawMessage `json:"formulae"`
			Casks    *[]json.RawMessage `json:"casks"`
		}
		if json.Unmarshal([]byte(all), &doc) != nil || doc.Formulae == nil {
			return 0, false
		}
		n := len(*doc.Formulae)
		if doc.Casks != nil {
			n += len(*doc.Casks)
		}
		return n, true
	}
	n := 0
	for _, l := range lines {
		switch {
		case hasPrefixFold(l, "warning:", "==>"):
		case brewRow.MatchString(l), brewBare.MatchString(l):
			n++
		default:
			return 0, false // "Error: ..." included: a tap that failed
		}
	}
	return n, true
}

// apt list --upgradable: "git/stable 1:2.45 amd64 [upgradable from: 1:2.44]"
// in any language, after a "Listing..." line in any language.
func parseAptOutdated(lines []string) (int, bool) {
	n := 0
	for _, l := range lines {
		switch {
		case aptRow.MatchString(l):
			n++
		case hasPrefixFold(l, "warning:", "w:", "n:"), n == 0 && progressLine.MatchString(l):
		default:
			return 0, false // "E: ..." included
		}
	}
	return n, true
}

// dnf check-update / check-upgrade: "git.x86_64  2.45.0-1.fc40  updates". A
// long name is printed alone with the rest on the next line. The obsoletes
// section after the list repeats packages already counted.
func parseDnfOutdated(lines []string) (int, bool) {
	n, pending, obsoletes := 0, false, false
	row := func(f []string) bool {
		return len(f) == 3 && strings.Contains(f[0], ".") && strings.ContainsAny(f[1], "0123456789")
	}
	for _, l := range lines {
		f := strings.Fields(l)
		indented := l != strings.TrimLeft(l, " \t")
		switch {
		case hasPrefixFold(l, "updates available (dnf exit 100)", "security:"):
			// omega's own note on stderr, and dnf's security notices
		case obsoletes:
			if !row(f) && !(indented && len(f) == 3) {
				return 0, false
			}
		case pending:
			if len(f) != 2 || !indented {
				return 0, false
			}
			pending = false
			n++
		case row(f):
			n++
		case len(f) == 1 && strings.Contains(f[0], ".") && !strings.HasSuffix(f[0], ":"):
			pending = true
		case n == 0 && (elapsed.MatchString(l) || strings.HasSuffix(l, ":") || strings.Contains(l, "%") ||
			progressLine.MatchString(l) || strings.HasSuffix(l, ".")):
			// metadata age, repository loading and progress before the list
		case n > 0 && !indented && len(f) <= 3:
			obsoletes = true // "Obsoleting Packages", in any language
		default:
			return 0, false
		}
	}
	return n, !pending
}

// pacman -Qu: "git 2.44.0-1 -> 2.45.0-1"; an ignored package is not counted.
func parsePacmanOutdated(lines []string) (int, bool) {
	n := 0
	for _, l := range lines {
		switch {
		case arrowRow.MatchString(l):
			if !strings.HasSuffix(l, "[ignored]") {
				n++
			}
		case hasPrefixFold(l, "warning:"):
		default:
			return 0, false
		}
	}
	return n, true
}

// pamac checkupdates -a: a counted header, then "name old -> new repo".
func parsePamacOutdated(lines []string) (int, bool) {
	n, want, none := 0, -1, false
	for _, l := range lines {
		f := strings.Fields(l)
		switch {
		case hasPrefixFold(l, "your system is up to date", "your system is up-to-date"):
			none = true
		case countHead.MatchString(l):
			want, _ = strconv.Atoi(countHead.FindStringSubmatch(l)[1])
		case len(f) == 5 && f[2] == "->":
			n++
		default:
			return 0, false
		}
	}
	if none {
		return 0, n == 0 && want < 0
	}
	return n, want == n
}

// zypper list-updates: a table whose rows start with the status "v".
// Outside the table only progress lines and the English "No updates found."
func parseZypperOutdated(lines []string) (int, bool) {
	n, table := 0, false
	for _, l := range lines {
		t := strings.TrimSpace(l)
		switch {
		case strings.Count(t, "|") >= 4:
			table = true
			cell := strings.TrimSpace(strings.SplitN(t, "|", 2)[0])
			if cell == "v" {
				n++
			}
		case isRule(t):
		case progressLine.MatchString(t), hasPrefixFold(t, "warning:"):
		case !table && hasPrefixFold(t, "no updates found"):
		default:
			return 0, false
		}
	}
	return n, true
}

// snap refresh --list: a header and rows of at least five columns, or the
// English "All snaps up to date."
func parseSnapOutdated(lines []string) (int, bool) {
	if len(lines) == 1 && hasPrefixFold(lines[0], "all snaps up to date") {
		return 0, true
	}
	if len(lines) == 0 {
		return 0, true
	}
	// snap prints its header only above rows; a lone line is a message.
	if len(lines) < 2 || len(strings.Fields(lines[0])) < 5 || strings.Contains(lines[0], ":") {
		return 0, false
	}
	for _, l := range lines[1:] {
		if len(strings.Fields(l)) < 5 {
			return 0, false
		}
	}
	return len(lines) - 1, true
}

// apk --simulate upgrade: "(1/3) Upgrading busybox (… -> …)" numbered up to
// the total, then "OK: …". A gap in the numbering is a truncated list.
func parseApkOutdated(lines []string) (int, bool) {
	n, seen, total := 0, 0, 0
	for _, l := range lines {
		switch m := apkRow.FindStringSubmatch(l); {
		case m != nil:
			i, _ := strconv.Atoi(m[1])
			t, _ := strconv.Atoi(m[2])
			seen++
			if i != seen || (total != 0 && t != total) {
				return 0, false
			}
			total = t
			if m[3] == "Upgrading" {
				n++
			}
		case hasPrefixFold(l, "ok:", "warning:", "executing "):
		default:
			return 0, false
		}
	}
	return n, seen == total
}

// emerge -puDN @world: "[ebuild     U  ] cat/pkg-2::repo [1::repo]" rows
// with U are upgrades; the "Total:" line must agree with them.
func parseEmergeOutdated(lines []string) (int, bool) {
	n, rows, total, upgrades := 0, 0, -1, -1
	for _, l := range lines {
		if m := emergeRow.FindStringSubmatch(l); m != nil {
			rows++
			if strings.Contains(m[2], "U") {
				n++
			}
			continue
		}
		if m := emergeSum.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			total, _ = strconv.Atoi(m[1])
			upgrades = 0
			if u := emergeUp.FindStringSubmatch(m[2]); u != nil {
				upgrades, _ = strconv.Atoi(u[1])
			}
		}
		// emerge is chatty (news, USE notes, "Calculating dependencies"):
		// the Total line is what vouches for the rows.
	}
	if total < 0 || total != rows || upgrades != n {
		return 0, false
	}
	return n, true
}

// xbps-install -un: "pkg-1.2_1 update x86_64 <repo> …".
func parseXbpsOutdated(lines []string) (int, bool) {
	n := 0
	for _, l := range lines {
		f := strings.Fields(l)
		if len(f) < 4 {
			return 0, false
		}
		switch f[1] {
		case "update":
			n++
		case "install", "remove", "reinstall", "configure", "hold", "download":
		default:
			return 0, false
		}
	}
	return n, true
}

// choco outdated: "git|2.44.0|2.45.0|false" rows; the closing sentence
// states the total.
func parseChocoOutdated(lines []string) (int, bool) {
	n, want := 0, -1
	for _, l := range lines {
		t := strings.TrimSpace(l)
		switch {
		case strings.Count(t, "|") == 3 && !strings.Contains(t, " | "):
			n++
		case chocoSum.MatchString(t):
			want, _ = strconv.Atoi(chocoSum.FindStringSubmatch(t)[1])
		case hasPrefixFold(t, "chocolatey v", "outdated packages", "output is package", "warning"):
		default:
			return 0, false
		}
	}
	return n, want == n
}

// winget upgrade: header, rule, rows, then "N upgrades available." in any
// language. A second table (explicit targeting) counts too, each checked
// against its own total when one follows.
func parseWingetOutdated(lines []string) (int, bool) {
	n, rows, inTable, tables := 0, 0, false, 0
	for i, l := range lines {
		t := strings.TrimSpace(l)
		switch {
		case isRule(t):
			if i == 0 {
				return 0, false
			}
			inTable, rows = true, 0
			tables++
		case strings.ContainsAny(t, "█▒"):
			// a download progress bar
		case i+1 < len(lines) && isRule(lines[i+1]):
			inTable = false // the header of the next table
		case inTable && leadCount.MatchString(t) && strings.HasSuffix(t, "."):
			want, _ := strconv.Atoi(leadCount.FindStringSubmatch(t)[1])
			if want != rows {
				return 0, false
			}
			inTable = false
		case inTable && len(strings.Fields(t)) >= 4:
			rows++
			n++
		case inTable:
			return 0, false
		case hasPrefixFold(t, "rebootrequired"):
		case !inTable && leadCount.MatchString(t) && strings.HasSuffix(t, "."):
			// "2 packages have version numbers that cannot be determined."
		case tables > 0 && strings.HasSuffix(t, ":"):
			// introduces the explicit-targeting table
		case tables == 0 && hasPrefixFold(t, "no installed package found", "no available upgrade found", "no applicable upgrade found"):
		default:
			return 0, false
		}
	}
	return n, true
}

// scoop status: a table under a dashed rule, or "Everything is ok!".
func parseScoopOutdated(lines []string) (int, bool) {
	n, inTable := 0, false
	for i, l := range lines {
		t := strings.TrimSpace(l)
		switch {
		case isRule(t):
			inTable = true
		case inTable && len(strings.Fields(t)) >= 2:
			n++
		case !inTable && i+1 < len(lines) && isRule(lines[i+1]):
		case hasPrefixFold(t, "scoop is up to date", "scoop out of date", "everything is ok", "warn"):
		default:
			return 0, false
		}
	}
	return n, true
}
