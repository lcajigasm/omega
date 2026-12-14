package policy

import "strings"

// TrashStep requires a separate local decision even for a reviewed plan.
func TrashStep(id string) bool {
	return id == "trash" || id == "recycle-bin"
}

// TrashCommand rejects direct shell equivalents and nested omega invocations.
// This is a conservative filter, not a sandbox for arbitrary shell programs.
func TrashCommand(command string) bool {
	c := strings.ToLower(strings.NewReplacer("'", "", "\"", "", "`", "", "\\", "").Replace(command))
	return strings.Contains(c, "trash") || strings.Contains(c, "recyclebin") || strings.Contains(c, "recycle-bin") || strings.Contains(c, "recycle.bin")
}
