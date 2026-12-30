package guiapp

import (
	"testing"
)

func TestReviewExcludesSessionsAndCanStop(t *testing.T) {
	a := New(false)
	ctx, end, err := a.beginReview()
	if err != nil {
		t.Fatal(err)
	}
	defer end()
	if !a.Busy() {
		t.Fatal("review not marked busy")
	}
	if _, err := a.Start("analyze", "", false); err == nil {
		t.Fatal("session during review")
	}
	if _, err := a.ApplyReviewed("unknown"); err == nil {
		t.Fatal("apply during review")
	}
	a.Stop()
	if ctx.Err() == nil {
		t.Fatal("review not cancelled")
	}
}
