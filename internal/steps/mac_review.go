package steps

// MacReviewCommand keeps unattended maintenance read-only for system
// upgrades and project data. Installation stays in System Settings.
func MacReviewCommand(id string) string {
	switch id {
	case "macos":
		return "omega mac review updates"
	case "xcode-derived", "simulators", "ios-device-support":
		return "omega mac review assets"
	default:
		panic("unknown macOS review step: " + id)
	}
}
