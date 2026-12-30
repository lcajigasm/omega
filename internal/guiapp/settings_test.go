package guiapp

import "testing"

func TestSettingsSmartCostRatio(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := New(false)
	check := func(want float64) {
		t.Helper()
		s, err := app.Settings()
		if err != nil || s.SmartCostRatio != want {
			t.Fatalf("ratio %v, want %v, err %v", s.SmartCostRatio, want, err)
		}
	}
	check(2)
	if err := app.SetSetting("smart_cost_ratio", "1.5"); err != nil {
		t.Fatal(err)
	}
	check(1.5)
	if err := app.SetSetting("smart_cost_ratio", "-1"); err == nil {
		t.Fatal("negative ratio accepted")
	}
	check(1.5)
	if err := app.SetSetting("smart_cost_ratio", "0"); err != nil {
		t.Fatal(err)
	}
	check(0)
}
