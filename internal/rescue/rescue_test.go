package rescue

import "testing"

func TestInspectFirstFailure(t *testing.T) {
	text := "" +
		"[run_step:brew-outdated exit=0 1s]\n" +
		"[run_step:brew exit=1 2s]\n" +
		"[run_step:npm exit=1 1s]\n" +
		"== tools: 1 succeeded, 2 failed: run_step:brew (exit 1), run_step:npm (exit 1)\n" +
		"## update (ended with an error: its summary may be incomplete)\n"
	got := Inspect(text)
	if got.Step != "brew" {
		t.Fatalf("step = %q", got.Step)
	}
	if len(got.Later) != 1 || got.Later[0] != "npm" {
		t.Fatalf("later = %#v", got.Later)
	}
	if got.Stage != "update" {
		t.Fatalf("stage = %q", got.Stage)
	}
}

func TestInspectEmpty(t *testing.T) {
	if !Inspect("== tools: 2 succeeded, 0 failed\n").Empty() {
		t.Fatal("a clean transcript looked broken")
	}
}
