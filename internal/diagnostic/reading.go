// Package diagnostic describes read-only observations and their follow-up.
package diagnostic

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Statuses. "unavailable" means the sensor or source gave nothing (absent,
// unsupported or not asked for); it is never shown as a normal value.
const (
	Unavailable = "unavailable"
	Observed    = "observed"
	Alerted     = "alert"
)

type Reading struct {
	Topic    string    `json:"topic"`
	Source   string    `json:"source"`
	At       time.Time `json:"at"`
	Status   string    `json:"status"`
	Evidence string    `json:"evidence"`
	// Active marks an observation that changes how other readings are read
	// (a tunnel or proxy in use), without being a problem itself.
	Active bool   `json:"active,omitempty"`
	Impact string `json:"impact,omitempty"`
	Action string `json:"action,omitempty"`
	Verify string `json:"verify,omitempty"`
	// Related lists other topics, alerted or active at the same time, that
	// may share a cause with this alert.
	Related []string `json:"related,omitempty"`
}

func New(topic, source string) Reading {
	return Reading{Topic: topic, Source: source, At: time.Now().UTC(), Status: Unavailable, Evidence: "Sin datos"}
}
func (r *Reading) Observe(value string) {
	r.Status = Observed
	r.Evidence = value
}
func (r *Reading) Alert(impact, action, verify string) {
	r.Status = Alerted
	r.Impact, r.Action, r.Verify = impact, action, verify
}

// Validate checks a reading is actionable: dated, sourced, with evidence,
// and, when it alerts, with impact, a minimal intervention and a test to
// run afterwards. An unavailable reading must not suggest anything.
func (r Reading) Validate() error {
	var errs []error
	if r.Topic == "" || r.Source == "" || r.At.IsZero() || r.Evidence == "" {
		errs = append(errs, errors.New("topic, source, date and evidence are required"))
	}
	switch r.Status {
	case Alerted:
		if r.Impact == "" || r.Action == "" || r.Verify == "" {
			errs = append(errs, errors.New("an alert needs impact, action and verification"))
		}
	case Unavailable, Observed:
		if r.Impact != "" || r.Action != "" {
			errs = append(errs, errors.New("only an alert suggests an action"))
		}
	default:
		errs = append(errs, fmt.Errorf("unknown status %q", r.Status))
	}
	if e := errors.Join(errs...); e != nil {
		return fmt.Errorf("%s: %w", r.Topic, e)
	}
	return nil
}

// related says which topics can share a cause.
var related = map[string][]string{
	"disk":         {"memory", "backup"},
	"memory":       {"disk", "temperature"},
	"temperature":  {"memory", "battery"},
	"battery":      {"temperature"},
	"backup":       {"disk"},
	"dns":          {"vpn", "proxy"},
	"certificates": {"proxy", "vpn", "dns"},
	"proxy":        {"dns", "certificates"},
}

// Correlate fills Related on every alert with the topics, alerted or
// active, that may share its cause. Readings keep their order.
func Correlate(rs []Reading) []Reading {
	notable := map[string]bool{}
	for _, r := range rs {
		if r.Status == Alerted || r.Active {
			notable[r.Topic] = true
		}
	}
	out := slices.Clone(rs)
	for i := range out {
		if out[i].Status != Alerted {
			continue
		}
		out[i].Related = nil
		for _, t := range related[out[i].Topic] {
			if notable[t] {
				out[i].Related = append(out[i].Related, t)
			}
		}
	}
	return out
}
