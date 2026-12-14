package macos

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func probe(ctx context.Context, name string, args ...string) string {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	b, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(b))
}

type Preflight struct {
	OS                         string
	APFSFree                   int64
	AC, Unmanaged, VolumeOwner bool
}
type Update struct{ Label, Kind, Deferred string }
type UpdateReview struct {
	Preflight
	Listing string
	Updates []Update
}

var versionField = regexp.MustCompile(`Version:\s*([0-9]+)`)

func classifyUpdates(list string, p Preflight) []Update {
	var out []Update
	major, _ := strconv.Atoi(strings.Split(p.OS, ".")[0])
	for _, part := range strings.Split(list, "Label: ")[1:] {
		label, details, _ := strings.Cut(part, "\n")
		u := Update{Label: strings.TrimSpace(label), Kind: "patch"}
		lower := strings.ToLower(label)
		switch {
		case strings.Contains(lower, "command line tools") || strings.Contains(lower, "xcode"):
			u.Kind = "developer"
		case strings.HasPrefix(lower, "macos"):
			v := versionField.FindStringSubmatch(details)
			if len(v) < 2 || major == 0 {
				u.Deferred = "unknown OS version"
			} else if m, _ := strconv.Atoi(v[1]); m > major {
				u.Kind = "major"
				u.Deferred = "choose upgrade manually"
			}
		}
		if u.Deferred == "" {
			switch {
			case strings.Contains(strings.ToLower(details), "restart"):
				u.Deferred = "restart required"
			case !p.Unmanaged:
				u.Deferred = "MDM or unknown enrollment"
			case !p.VolumeOwner:
				u.Deferred = "volume owner authorization required"
			case !p.AC:
				u.Deferred = "connect AC power"
			case p.APFSFree < 10<<30:
				u.Deferred = "APFS free space below 10 GiB or unknown"
			}
		}
		out = append(out, u)
	}
	return out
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
	return UpdateReview{p, list, classifyUpdates(list, p)}
}

type Asset struct {
	Path, Kind string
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
func ReviewAssets(ctx context.Context) []Asset {
	var out []Asset
	groups := map[string][]string{}
	apps := map[string]bool{}
	for _, a := range AppCopies() {
		if ctx.Err() != nil {
			break
		}
		apps[a.Bundle] = true
		ent := probe(ctx, "codesign", "-d", "--entitlements", ":-", a.Path)
		addGroups(groups, a.Bundle, decodePlist([]byte(ent)))
	}
	for _, dir := range []string{"Containers", "Group Containers", "Developer/Xcode/DerivedData", "Developer/Xcode/Archives", "Developer/Xcode/iOS DeviceSupport", "Keychains"} {
		root := filepath.Join(Home, "Library", dir)
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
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
	if json.Unmarshal([]byte(probe(ctx, "xcrun", "simctl", "list", "--json")), &sim) != nil {
		return append(out, Asset{Kind: "simulator inventory unavailable", Protected: true})
	}
	for runtime, devices := range sim.Devices {
		for _, d := range devices {
			out = append(out, Asset{d.DataPath, d.Name + " (" + d.State + ")", []string{runtime, d.UDID}, true})
		}
	}
	for _, r := range sim.Runtimes {
		out = append(out, Asset{r.BundlePath, "runtime", []string{r.Identifier}, true})
	}
	return out
}

func Health(ctx context.Context, inv *Inventory) map[string]any {
	type startup struct {
		Item   Item
		Review string
	}
	var items []startup
	for _, it := range inv.Items {
		if !it.AtLogin() && !it.KeepAlive && !it.Running {
			continue
		}
		action := "System Settings > Login Items"
		if !it.ManualOnly() && it.Enabled && it.DisableChange().Undo != "" {
			action = "omega mac background"
			if !it.Background() {
				action = "omega mac login"
			}
			action += " (reverse with omega mac undo)"
		}
		items = append(items, startup{it, action})
	}
	return map[string]any{"startup": items, "login_inventory_partial": inv.NoBTM, "battery": probe(ctx, "pmset", "-g", "batt"), "last_backup": probe(ctx, "tmutil", "latestbackup"), "memory": probe(ctx, "memory_pressure", "-Q"), "guidance": "Connect power, check Time Machine and quit unused apps before maintenance. Reopen apps after memory pressure falls."}
}
