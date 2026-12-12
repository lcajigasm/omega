package deepclean

import "testing"

func TestReportTotalsAndFind(t *testing.T) {
	r := Report{Findings: []Finding{
		{ID: "a", Verdict: Safe, Size: 10},
		{ID: "b", Verdict: Review, Size: 20},
		{ID: "c", Verdict: Keep, Size: 40},
		{ID: "d", Verdict: Review, Size: 5},
	}}
	safe, review, keep := r.Totals()
	if safe != 10 || review != 25 || keep != 40 {
		t.Fatalf("Totals() = %d %d %d, want 10 25 40", safe, review, keep)
	}
	if f, ok := r.Find("b"); !ok || f.Size != 20 {
		t.Fatalf("Find(b) = %+v, %v", f, ok)
	}
	if _, ok := r.Find("missing"); ok {
		t.Fatal("Find should miss unknown ids")
	}
}
