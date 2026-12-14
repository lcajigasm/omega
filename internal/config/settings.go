package config

import "reflect"

// SameSettings compares config.toml settings for a restore. The separately
// loaded organization policy is local to this machine and absent from exports.
func (c Config) SameSettings(other *Config) bool {
	if other == nil {
		return false
	}
	local := *other
	c.org, local.org = nil, nil
	return reflect.DeepEqual(c, local)
}
