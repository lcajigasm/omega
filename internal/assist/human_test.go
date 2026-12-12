package assist

import "testing"

func TestHuman(t *testing.T) {
	for b, want := range map[int64]string{
		0:          "0 B",
		512:        "512 B",
		2048:       "2 KB",
		5 << 20:    "5 MB",
		1536 << 20: "1.5 GB",
	} {
		if got := Human(b); got != want {
			t.Errorf("Human(%d) = %q, want %q", b, got, want)
		}
	}
}
