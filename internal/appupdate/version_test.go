package appupdate

import "testing"

func TestVersionOlder(t *testing.T) {
	for _, tc := range []struct {
		inst, latest string
		want         bool
	}{
		{"1.0.0", "1.0.1", true},
		{"1.0.1", "1.0.0", false},
		{"v2.0", "2.0.1", true},
		{"10.0", "9.9", false},
	} {
		if got := versionOlder(tc.inst, tc.latest); got != tc.want {
			t.Errorf("versionOlder(%q,%q)=%v want %v", tc.inst, tc.latest, got, tc.want)
		}
	}
}
