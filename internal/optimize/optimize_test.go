package optimize

import (
	"testing"
	"time"
)

func TestEvidenceRequired(t *testing.T) {
	for _, m := range []*Measurement{nil, {Total: 1000, Available: 200}, {Total: 1000, Available: 95, Noise: 10}} {
		r := assess(m)
		if len(r.Ready) != 0 || len(r.Skipped) != 1 || r.Skipped[0].Skip == "" {
			t.Fatal(r)
		}
	}
}

func TestComparison(t *testing.T) {
	a := Measurement{At: time.Now(), Boot: 1, Total: 1000, Available: 50, Noise: 10}
	before := assess(&a)
	task := before.Ready[0]
	if task.Cost == "" || task.Undo == "" || task.Benefit == "" {
		t.Fatal(task)
	}
	for _, test := range []struct {
		available uint64
		want      string
	}{{70, "sin mejora demostrable"}, {71, "aumento de memoria disponible superior al ruido"}, {29, "disminución de memoria disponible superior al ruido"}} {
		b := a
		b.At = b.At.Add(time.Minute)
		b.Available = test.available
		b.Noise = 20
		after := assess(&b)
		if err := after.Compare(before); err != nil || after.Result != test.want {
			t.Fatal(err, after)
		}
		b.Boot++
		if err := after.Compare(before); err == nil {
			t.Fatal("different boot")
		}
	}
}

func TestReadyNeedsEvidence(t *testing.T) {
	m := Measurement{At: time.Now(), Boot: 1, Total: 1000, Available: 50, Noise: 10}
	r := assess(&m)
	if err := r.Validate(); err != nil || len(r.Ready) != 1 {
		t.Fatal(err, r)
	}
	r.Metric = nil
	if r.Validate() == nil {
		t.Fatal("ready task without baseline")
	}
	r = assess(&m)
	r.Ready[0].Undo = ""
	if r.Validate() == nil {
		t.Fatal("ready task without undo")
	}
}
