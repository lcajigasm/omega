package macos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// SharedReview accepts the typed review reports. Their keys are schema fields.
// Pseudonyms are scoped to one export. Do not retain free text from tools,
// even if a future version places it in a new field.
func SharedReview(value any) any {
	b, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var report any
	if d.Decode(&report) != nil {
		return nil
	}
	names := map[string]string{}
	var visit func(string, any) any
	visit = func(key string, v any) any {
		switch x := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				x[k] = visit(k, x[k])
			}
		case []any:
			for i, e := range x {
				x[i] = visit(key, e)
			}
		case string:
			if x == "" {
				return x
			}
			switch key {
			case "category", "status", "backup_status", "section", "Reasons", "channel", "Kind":
				switch x {
				case "simulator", "version", "restart", "mdm", "owner", "ac", "space", "ok", "partial", "absent", "no_destination", "missing_tool", "timeout", "cancelled", "permission_denied", "unexpected_output", "failed", "unverified", "updates", "assets", "health", "beta", "stable", "patch", "major", "developer", "unknown", "runtime", "Developer/Xcode/DerivedData", "Developer/Xcode/iOS DeviceSupport", "Containers", "Group Containers", "Keychains", "Developer/Xcode/Archives", "recent", "stale":
					return x
				}
			}
			if _, ok := names[x]; !ok {
				names[x] = fmt.Sprintf("ref-%04d", len(names)+1)
			}
			return names[x]
		}
		return v
	}
	return visit("", report)
}

func FilterAssets(assets []Asset, id string) []Asset {
	out := []Asset{}
	for _, asset := range assets {
		match := false
		switch id {
		case "ios-device-support":
			match = asset.Kind == "Developer/Xcode/iOS DeviceSupport"
		case "xcode-derived":
			match = asset.Kind == "Developer/Xcode/DerivedData"
		case "simulators":
			match = asset.Kind == "runtime" || asset.Kind == "simulator inventory unavailable" || asset.Category == "simulator"
		}
		if match {
			out = append(out, asset)
		}
	}
	return out
}
