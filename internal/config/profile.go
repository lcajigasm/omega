package config

// Profile names. Empty means unset: ApplyProfile leaves SkipSteps and
// command_timeout alone.
const (
	ProfileServer = "server"
	ProfileLaptop = "laptop"
	ProfileDesk   = "desk"
	ProfileCI     = "ci"
	ProfileDev    = "dev"
)

// defaultTimeout is the command limit when no profile shortens it.
const defaultTimeout = "45m"

// laptopTimeout is the shorter limit the laptop profile writes when
// command_timeout is still the default. Any other value is left as the
// user set it, so the preset does not overwrite a custom limit and the
// default for an unset profile stays 45m.
const laptopTimeout = "15m"

// profileStepIDs are the catalogue steps a profile may add or clear.
// They already exist: heavy Docker prunes, unavailable simulators, and
// the Trash / Recycle Bin steps a scheduled run already skips.
var profileStepIDs = []string{"docker-images-all", "docker", "simulators", "trash", "recycle-bin"}

// ValidProfile reports whether name is empty or a supported profile.
func ValidProfile(name string) bool {
	switch name {
	case "", ProfileLaptop, ProfileDesk, ProfileCI, ProfileDev, ProfileServer:
		return true
	}
	return false
}

// ApplyProfile adjusts cfg to the preset named by cfg.Profile.
//
// laptop skips the heavy prune steps docker-images-all, docker and
// simulators, and shortens command_timeout from the default 45m to 15m.
// desk is the current default: it clears those profile-owned skips and
// does not change a custom timeout.
// ci skips trash and recycle-bin through skip_steps when this process is
// not already a scheduled run (a scheduled run skips them on its own).
// dev keeps update steps and does not skip brew: brew is removed from
// skip_steps if it was there.
//
// Other skip_steps the user set (macos, brew-greedy, …) stay. An unknown
// profile name is left untouched so Validate can report it.
func ApplyProfile(cfg *Config) {
	if cfg == nil || !ValidProfile(cfg.Profile) {
		return
	}
	if cfg.Profile != "" {
		cfg.SkipSteps = withoutIDs(cfg.SkipSteps, profileStepIDs...)
	}
	switch cfg.Profile {
	case ProfileLaptop:
		addSkip(cfg, "docker-images-all", "docker", "simulators")
		if cfg.Timeout == "" || cfg.Timeout == defaultTimeout {
			cfg.Timeout = laptopTimeout
		}
	case ProfileServer:
		addSkip(cfg, "trash", "recycle-bin", "docker-images-all")
	case ProfileCI:
		if !Scheduled() {
			addSkip(cfg, "trash", "recycle-bin")
		}
	case ProfileDev:
		cfg.SkipSteps = withoutIDs(cfg.SkipSteps, "brew")
	case ProfileDesk, "":
		// Desk matches an unset profile: no extra skips, timeout unchanged.
	}
}

func addSkip(cfg *Config, ids ...string) {
	have := map[string]bool{}
	for _, id := range cfg.SkipSteps {
		have[id] = true
	}
	for _, id := range ids {
		if id == "" || have[id] {
			continue
		}
		cfg.SkipSteps = append(cfg.SkipSteps, id)
		have[id] = true
	}
}

func withoutIDs(ids []string, drop ...string) []string {
	gone := map[string]bool{}
	for _, id := range drop {
		gone[id] = true
	}
	var out []string
	for _, id := range ids {
		if !gone[id] {
			out = append(out, id)
		}
	}
	return out
}
