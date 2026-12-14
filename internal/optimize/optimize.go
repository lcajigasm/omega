// Package optimize reports reversible actions supported by local measurements.
package optimize

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"time"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type Task struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Risk    string `json:"risk"`
	Why     string `json:"why"`
	Skip    string `json:"skip,omitempty"`
	Ready   bool   `json:"ready"`
	Benefit string `json:"benefit,omitempty"`
	Cost    string `json:"cost,omitempty"`
	Undo    string `json:"undo,omitempty"`
}

type Measurement struct {
	At        time.Time `json:"at"`
	Boot      uint64    `json:"boot_unix"`
	Total     uint64    `json:"total_bytes"`
	Available uint64    `json:"available_bytes"`
	Noise     uint64    `json:"noise_bytes"`
}

type Report struct {
	OS      string       `json:"os"`
	Ready   []Task       `json:"ready"`
	Skipped []Task       `json:"skipped"`
	Metric  *Measurement `json:"memory,omitempty"`
	Before  *Measurement `json:"before,omitempty"`
	Result  string       `json:"result,omitempty"`
}

// Three samples 250 ms apart. Require a change larger than both the
// observed range and a conservative floor of one percent of physical RAM.
func measure(ctx context.Context) *Measurement {
	boot, err := host.BootTimeWithContext(ctx)
	if err != nil || boot == 0 {
		return nil
	}
	var values [3]uint64
	var total uint64
	for i := range values {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(250 * time.Millisecond):
			}
		}
		m, err := mem.VirtualMemoryWithContext(ctx)
		if err != nil || m.Total == 0 || m.Available > m.Total || i > 0 && m.Total != total {
			return nil
		}
		total = m.Total
		values[i] = m.Available
	}
	slices.Sort(values[:])
	return &Measurement{At: time.Now().UTC(), Boot: boot, Total: total, Available: values[1], Noise: max(total/100, values[2]-values[0])}
}

func Assess(ctx context.Context) Report { return assess(measure(ctx)) }
func assess(m *Measurement) Report {
	rep := Report{OS: runtime.GOOS, Metric: m}
	t := Task{ID: "memory", Risk: "normal", Title: "Guardar y cerrar una aplicación inactiva de alto consumo", Why: "Menos del 10% de RAM disponible"}
	switch {
	case m == nil:
		t.Skip = "Sin medición comparable"
	case m.Available >= m.Total/10:
		t.Skip = "Memoria suficiente"
	case m.Noise >= m.Total/10-m.Available:
		t.Skip = "Medición demasiado variable"
	default:
		t.Ready = true
		t.Benefit = "Aumentar RAM disponible por encima del ruido"
		t.Cost = "Interrupción temporal y tiempo de reapertura"
		t.Undo = "Reabrir la aplicación y recuperar la sesión guardada"
		rep.Ready = []Task{t}
		return rep
	}
	rep.Skipped = []Task{t}
	return rep
}

func (r *Report) Compare(previous Report) error {
	a, b := previous.Metric, r.Metric
	if a == nil || b == nil || a.Boot == 0 || a.Total == 0 || a.At.IsZero() || !a.At.Before(b.At) || a.Available > a.Total || a.Noise > a.Total || a.Noise < a.Total/100 || previous.OS != r.OS || a.Boot != b.Boot || a.Total != b.Total || len(assess(a).Ready) == 0 {
		return errors.New("se requiere una medición inicial con ajuste recomendado del mismo sistema y arranque")
	}
	r.Before = a
	noise := max(a.Noise, b.Noise)
	switch {
	case b.Available > a.Available && b.Available-a.Available > noise:
		r.Result = "aumento de memoria disponible superior al ruido"
	case a.Available > b.Available && a.Available-b.Available > noise:
		r.Result = "disminución de memoria disponible superior al ruido"
	default:
		r.Result = "sin mejora demostrable"
	}
	return nil
}

// Validate refuses a report that proposes a change without a baseline
// metric, an expected benefit, a cost and a way to undo it.
func (r Report) Validate() error {
	for _, t := range r.Ready {
		if r.Metric == nil || t.Benefit == "" || t.Cost == "" || t.Undo == "" {
			return errors.New("ajuste sin medición inicial, beneficio, coste o forma de deshacer: " + t.ID)
		}
	}
	return nil
}
