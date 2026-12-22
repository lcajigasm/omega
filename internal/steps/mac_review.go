package steps

// MacReviewCommand keeps unattended maintenance read-only for system
// upgrades and project data. Installation stays in System Settings.
func MacReviewCommand(id string) string {
	switch id {
	case "macos":
		return "omega mac review updates"
	case "xcode-derived", "simulators", "ios-device-support":
		return "omega mac review assets --asset " + id
	default:
		panic("unknown macOS review step: " + id)
	}
}

// MacUpgradeManager only recognizes the built-in upgrade scripts. Custom shell
// commands are not rewritten. Preserve disk admission for formula-only runs.
func MacUpgradeManager(command string) (manager, fallback string) {
	switch command {
	case brewUpgrade:
		return "homebrew", withSpace("Homebrew", "brew update && brew upgrade --formula")
	case brewGreedy:
		return "homebrew", ""
	case masUpgrade:
		return "app-store", ""
	}
	return "", ""
}
