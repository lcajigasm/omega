package macos

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/i18n"
)

type Preflight struct {
	OS                         string
	APFSFree                   int64
	AC, Unmanaged, VolumeOwner bool
}
type Update struct {
	Label, Kind, Deferred string
	Reasons               []string
	EstimatedBytes        int64
}
type UpdateReview struct {
	Preflight
	Listing     string
	SpaceAdvice string
	Updates     []Update
}

var versionField = regexp.MustCompile(`(?i)versi[oó]n:\s*([0-9]+)`)
var labelField = regexp.MustCompile(`(?im)^\s*[*+-]?\s*(?:label|etiqueta):[ \t]*`)
var sizeField = regexp.MustCompile(`(?i)(?:size|tamaño):\s*([0-9]+)\s*(KiB|K|MiB|M|GiB|G|B)\b`)

func classifyUpdates(list string, p Preflight) []Update {
	out := []Update{}
	major, _ := strconv.Atoi(strings.Split(p.OS, ".")[0])
	for _, part := range labelField.Split(list, -1)[1:] {
		label, details, _ := strings.Cut(part, "\n")
		u := Update{Label: strings.TrimSpace(label), Kind: "unknown", Reasons: []string{}}
		if m := sizeField.FindStringSubmatch(details); len(m) > 0 {
			n, err := strconv.ParseInt(m[1], 10, 64)
			if err == nil && n < 1<<33 {
				u.EstimatedBytes = n << map[byte]uint{'K': 10, 'M': 20, 'G': 30}[strings.ToUpper(m[2])[0]]
			}
		}
		add := func(code string) {
			u.Reasons = append(u.Reasons, code)
			if u.Deferred == "" {
				u.Deferred = i18n.T("review." + code)
			}
		}
		lower := strings.ToLower(strings.Join(strings.Fields(u.Label), " "))
		switch {
		case strings.Contains(lower, "command line tools"), strings.Contains(lower, "xcode"):
			u.Kind = "developer"
		case strings.HasPrefix(lower, "macos "):
			v := versionField.FindStringSubmatch(details)
			if len(v) < 2 || major == 0 {
				add("version")
			} else if m, err := strconv.Atoi(v[1]); err != nil || m < major {
				add("version")
			} else if m > major {
				u.Kind = "major"
				add("major")
			} else {
				u.Kind = "patch"
			}
		default:
			add("unknown")
		}
		d := strings.ToLower(details)
		if strings.Contains(d, "restart") || strings.Contains(d, "reinici") {
			add("restart")
		}
		if !p.Unmanaged {
			add("mdm")
		}
		if !p.VolumeOwner {
			add("owner")
		}
		if !p.AC {
			add("ac")
		}
		if p.APFSFree < 10<<30 || p.APFSFree < u.EstimatedBytes {
			add("space")
		}
		out = append(out, u)
	}
	return out
}
func noUpdates(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		switch strings.TrimSuffix(strings.TrimSpace(line), ".") {
		case "no new software available", "no hay actualizaciones", "no hay actualizaciones disponibles", "no hay software nuevo", "no hay software nuevo disponible":
			return true
		}
	}
	return false
}

func ReviewUpdates(ctx context.Context) UpdateReview {
	read := func(name string, args ...string) string { return probe(ctx, name, args...) }
	p := Preflight{OS: read("sw_vers", "-productVersion"), AC: strings.Contains(read("pmset", "-g", "batt"), "AC Power")}
	enrollment := read("profiles", "status", "-type", "enrollment")
	p.Unmanaged = strings.Contains(enrollment, "MDM enrollment: No") && strings.Contains(enrollment, "Enrolled via DEP: No")
	info := decodePlist([]byte(read("diskutil", "info", "-plist", "/System/Volumes/Data")))
	if strings.EqualFold(asString(info["FilesystemType"]), "apfs") {
		p.APFSFree = int64(asInt(info["APFSContainerFree"]))
	}
	uuid := strings.Fields(read("dscl", ".", "-read", "/Users/"+read("id", "-un"), "GeneratedUID"))
	if len(uuid) == 2 && uuid[0] == "GeneratedUID:" {
		for _, block := range strings.Split(read("diskutil", "apfs", "listUsers", "/"), "+--") {
			if strings.HasPrefix(strings.TrimSpace(block), uuid[1]) && strings.Contains(block, "Volume Owner: Yes") {
				p.VolumeOwner = true
			}
		}
	}
	list := read("softwareupdate", "--list")
	updates := classifyUpdates(list, p)
	l := strings.ToLower(list)
	if len(updates) == 0 && list != "unknown" && !noUpdates(l) {
		source(ctx, "softwareupdate.parse", "unexpected_output")
	}
	if p.OS != "unknown" && !strings.Contains(p.OS, ".") {
		source(ctx, "sw_vers.parse", "unexpected_output")
	}
	if info == nil || info["APFSContainerFree"] == nil {
		source(ctx, "apfs.free", "unexpected_output")
	}
	return UpdateReview{p, list, i18n.T("review.threshold"), updates}
}

type Asset struct {
	Path, Kind string
	Category   string `json:"category,omitempty"`
	Owners     []string
	Protected  bool
}

func addGroups(groups map[string][]string, bundle string, ent map[string]any) {
	ids, _ := ent["com.apple.security.application-groups"].([]any)
	for _, id := range ids {
		if s := asString(id); s != "" {
			groups[s] = append(groups[s], bundle)
		}
	}
}
func ReviewAssets(ctx context.Context) []Asset { return reviewAssets(ctx, Home, AppCopiesContext(ctx)) }
func reviewAssets(ctx context.Context, home string, copies []App) []Asset {
	out := []Asset{}
	groups := map[string][]string{}
	apps := map[string]bool{}
	if ctx.Err() != nil {
		return out
	}

	for _, a := range copies {
		if ctx.Err() != nil {
			return sortedAssets(out)
		}
		for _, dir := range []string{"PlugIns", "Extensions"} {
			root := filepath.Join(a.Path, "Contents", dir)
			entries, err := os.ReadDir(root)
			if err != nil && !os.IsNotExist(err) {
				source(ctx, root, "failed")
			}
			for _, entry := range entries {
				if ctx.Err() != nil {
					return sortedAssets(out)
				}
				if !strings.HasSuffix(entry.Name(), ".appex") {
					continue
				}
				p := filepath.Join(root, entry.Name())
				if id := asString(readPlist(filepath.Join(p, "Contents", "Info.plist"))["CFBundleIdentifier"]); id != "" {
					copies = append(copies, App{Path: p, Bundle: id})
				} else {
					source(ctx, p, "unexpected_output")
				}
			}
		}
	}
	for _, a := range copies {
		if ctx.Err() != nil {
			break
		}
		apps[a.Bundle] = true
		ent := probe(ctx, "codesign", "-d", "--entitlements", ":-", a.Path)
		metadata := decodePlist([]byte(ent))
		if ent != "" && ent != "unknown" && metadata == nil {
			source(ctx, a.Path, "unexpected_output")
		}
		addGroups(groups, a.Bundle, metadata)
	}
	for _, dir := range []string{"Containers", "Group Containers", "Developer/Xcode/DerivedData", "Developer/Xcode/Archives", "Developer/Xcode/iOS DeviceSupport", "Keychains"} {
		root := filepath.Join(home, "Library", dir)
		if ctx.Err() != nil {
			return sortedAssets(out)
		}
		entries, err := os.ReadDir(root)
		switch {
		case os.IsNotExist(err):
			source(ctx, dir, "absent")
		case os.IsPermission(err):
			source(ctx, dir, "permission_denied")
		case err != nil:
			source(ctx, dir, "failed")
		default:
			source(ctx, dir, "ok")
		}
		for _, e := range entries {
			if ctx.Err() != nil {
				return sortedAssets(out)
			}
			path := filepath.Join(root, e.Name())
			asset := Asset{Path: path, Kind: dir, Protected: true}
			switch dir {
			case "Containers":
				if apps[e.Name()] {
					asset.Owners = []string{e.Name()}
				}
			case "Group Containers":
				asset.Owners = groups[e.Name()]
			case "Developer/Xcode/DerivedData":
				if e.IsDir() {
					if project := asString(readPlist(filepath.Join(path, "info.plist"))["WorkspacePath"]); project != "" {
						asset.Owners = []string{project}
					}
				}
			}
			out = append(out, asset)
		}
	}
	var sim struct {
		Devices  map[string][]struct{ Name, State, UDID, DataPath string }
		Runtimes []struct{ Identifier, BundlePath string }
	}
	if json.Unmarshal([]byte(probe(ctx, "xcrun", "simctl", "list", "--json")), &sim) != nil || sim.Devices == nil {
		source(ctx, "simctl.parse", "unexpected_output")
		return sortedAssets(append(out, Asset{Kind: "simulator inventory unavailable", Protected: true}))
	}
	for runtime, devices := range sim.Devices {
		for _, d := range devices {
			out = append(out, Asset{Path: d.DataPath, Kind: d.Name + " (" + d.State + ")", Category: "simulator", Owners: []string{runtime, d.UDID}, Protected: true})
		}
	}
	for _, r := range sim.Runtimes {
		out = append(out, Asset{Path: r.BundlePath, Kind: "runtime", Category: "runtime", Owners: []string{r.Identifier}, Protected: true})
	}
	return sortedAssets(out)
}

func Health(ctx context.Context, inv *Inventory) map[string]any {
	type startup struct {
		Item       Item
		Review     string
		Domain, ID string
	}
	items := []startup{}
	unmanaged := false
	if len(inv.Items) > 0 && !inv.NoBTM {
		enrollment := probe(ctx, "profiles", "status", "-type", "enrollment")
		unmanaged = strings.Contains(enrollment, "MDM enrollment: No") && strings.Contains(enrollment, "Enrolled via DEP: No")
	}
	for _, it := range inv.Items {
		if !it.AtLogin() && !it.KeepAlive && !it.Running {
			continue
		}
		action := i18n.T("review.login")
		domain := "gui/" + strconv.Itoa(os.Getuid())
		if it.System {
			domain = "system"
		}
		ownAgent := filepath.Dir(it.Plist) == filepath.Join(Home, "Library", "LaunchAgents")
		if unmanaged && it.Verdict != Keep && !it.System && ownAgent && !it.ManualOnly() && it.Enabled && it.DisableChange().Undo != "" {
			action = "omega mac background"
			if !it.Background() {
				action = "omega mac login"
			}
			action += " · " + i18n.T("review.undo")
		}
		items = append(items, startup{it, action, domain, domain + "/" + it.ID()})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	if inv.NoBTM {
		source(ctx, "login", "partial")
	}
	battery := probe(ctx, "pmset", "-g", "batt")
	backup, status := probeStatus(ctx, "tmutil", "latestbackup")
	memory := probe(ctx, "memory_pressure", "-Q")
	var advice []string
	if strings.Contains(battery, "Battery Power") {
		advice = append(advice, i18n.T("review.ac"))
	}
	age := backupAge(backup, time.Now())
	if status == "ok" && age < 0 {
		source(ctx, "tmutil.parse", "unexpected_output")
		status = "unexpected_output"
	}
	if status != "ok" || age > 86400 {
		advice = append(advice, i18n.T("review.backup"))
	}
	return map[string]any{"startup": items, "login_inventory_partial": inv.NoBTM, "battery": battery, "battery_present": strings.Contains(battery, "InternalBattery"), "last_backup": backup, "backup_source": "tmutil latestbackup", "backup_status": status, "backup_age_seconds": age, "memory": memory, "guidance": strings.Join(advice, " ")}
}

var backupDate = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}-[0-9]{6}`)

func backupAge(path string, now time.Time) int64 {
	stamp := backupDate.FindString(filepath.Base(path))
	d, err := time.ParseInLocation("2006-01-02-150405", stamp, now.Location())
	if err != nil || d.After(now) {
		return -1
	}
	return int64(now.Sub(d) / time.Second)
}
