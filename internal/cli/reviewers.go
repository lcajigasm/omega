package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/llm"
	"github.com/lcajigasm/omega/internal/models"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/secrets"
	"github.com/lcajigasm/omega/internal/steps"
)

type reviewer struct {
	name string
	chat llm.Chat
}

var reviewerSpec = regexp.MustCompile(`^([a-z0-9]+):(~fast|~smart|[a-zA-Z0-9_./:+-]+)(?:@([A-Z0-9_]+))?$`)

func newPanel(cfg *config.Config, specs []string) ([]reviewer, error) {
	if len(specs) > 4 {
		return nil, errors.New("at most four reviewers")
	}
	var panel []reviewer
	var catalog *models.Store
	providers := map[string]llm.Provider{}
	seen := map[string]bool{}
	for _, spec := range specs {
		m := reviewerSpec.FindStringSubmatch(spec)
		if m == nil {
			return nil, errors.New("expected provider:model[@KEY_SLOT]")
		}
		info, ok := llm.Lookup(m[1])
		if !ok {
			return nil, errors.New("unknown reviewer provider")
		}
		model := m[2]
		if strings.HasPrefix(model, "~") {
			// Reviews use a single local snapshot, without fetching a catalogue.
			var picks models.Picks
			if cfg.Catalog != config.CatalogOff {
				if catalog == nil {
					catalog = models.Load(modelStorePath())
				}
				picks = catalog.Picks[info.Name]
			}
			fast, smart := tiersWithPicks(cfg, info, picks)
			model = fast
			if m[2] == "~smart" {
				model = smart
			}
			if model == "" {
				return nil, fmt.Errorf("no model configured for %s", spec)
			}
		}
		identity := info.Name + ":" + model
		if seen[identity] {
			return nil, fmt.Errorf("duplicate reviewer %s: choose distinct models", identity)
		}
		seen[identity] = true
		credential := info.Name + "@" + m[3]
		p := providers[credential]
		if p == nil {
			var err error
			if m[3] == "" {
				p, err = newProvider(cfg, info, cfg.Effort)
			} else {
				env := "OMEGA_" + strings.ToUpper(info.Name) + "_API_KEY_" + m[3]
				key := strings.TrimSpace(os.Getenv(env))
				if key == "" {
					return nil, fmt.Errorf("missing %s", env)
				}
				runner.Redact(key)
				p, err = llm.New(info.Name, llm.Options{APIKey: key, BaseURL: cfg.BaseURLFor(info.Name), Effort: cfg.Effort})
			}
			if errors.Is(err, secrets.ErrNotFound) {
				return nil, err
			}
			if err != nil {
				return nil, fmt.Errorf("cannot initialize reviewer %s", info.Name)
			}
			providers[credential] = p
		}
		name := identity
		if m[3] != "" {
			name += "@" + m[3]
		}
		panel = append(panel, reviewer{name, p.NewChat(model, "Select the most useful actions supported by current evidence. Return only a JSON array of zero-based candidate indices, no duplicates. Omit low-value actions. Never invent candidates.", nil)})
	}
	return panel, nil
}

type finding struct {
	checkID string
	Ticket  string   `json:"ticket,omitempty"`
	Command string   `json:"command,omitempty"`
	Action  string   `json:"action"`
	Votes   []string `json:"votes"`
}
type ReviewResult struct {
	Requested int       `json:"requested"`
	Failed    []string  `json:"failed,omitempty"`
	Findings  []finding `json:"findings"`
}

func findings(r *DeterministicReport) []finding {
	a := []finding{}
	for _, s := range r.StepsRun {
		if !steps.Builtin(s.ID) {
			continue
		}
		if !s.Success {
			a = append(a, finding{Action: i18n.T("gui.review.check", s.ID)})
			continue
		}
		if strings.Contains(s.ID, "outdated") {
			if n, ok := parseOutdated(s.ID, s.Output); !ok {
				a = append(a, finding{Action: i18n.T("gui.review.inventory", s.ID)})
			} else if n > 0 {
				a = append(a, finding{checkID: s.ID, Action: i18n.T("gui.review.updates", n, s.ID)})
			}
		}
	}
	if n := len(r.AppUpdates); n > 0 {
		a = append(a, finding{Action: i18n.T("gui.review.apps", n)})
	}
	return a
}
func reviewFindings(ctx context.Context, panel []reviewer, candidates []finding, history string) (*ReviewResult, error) {
	r := &ReviewResult{Requested: len(panel), Findings: []finding{}}
	actions := make([]string, 0, len(candidates))
	for _, f := range candidates {
		actions = append(actions, f.Action)
		r.Findings = append(r.Findings, finding{Action: f.Action, checkID: f.checkID, Votes: []string{}})
	}
	if len(actions) == 0 {
		return r, nil
	}
	data, _ := json.Marshal(actions)
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	ballots := make([][]int, len(panel))
	var wg sync.WaitGroup
	for i, p := range panel {
		wg.Go(func() {
			reply, err := p.chat.Send(ctx, string(data)+history, nil)
			if err != nil || reply == nil || reply.Truncated || reply.Refused || len(reply.Calls) > 0 {
				return
			}
			var ids []*int
			if json.Unmarshal([]byte(reply.Text), &ids) != nil {
				return
			}
			seen := map[int]bool{}
			valid := []int{}
			for _, v := range ids {
				if v == nil {
					return
				}
				id := *v
				if id < 0 || id >= len(actions) || seen[id] {
					return
				}
				seen[id] = true
				valid = append(valid, id)
			}
			if ids != nil {
				ballots[i] = valid
			}
		})
	}
	wg.Wait()
	for i, ids := range ballots {
		if ids == nil {
			r.Failed = append(r.Failed, panel[i].name)
			continue
		}
		for _, id := range ids {
			f := &r.Findings[id]
			f.Votes = append(f.Votes, panel[i].name)
		}
	}
	sort.SliceStable(r.Findings, func(i, j int) bool { return len(r.Findings[i].Votes) > len(r.Findings[j].Votes) })
	if parent.Err() != nil {
		return r, parent.Err()
	}
	if len(r.Failed) == len(panel) {
		return r, errors.New("no valid model reviews")
	}
	return r, nil
}
func (r *ReviewResult) print(w io.Writer) {
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No eligible findings. No model requests sent.")
		return
	}
	for _, name := range r.Failed {
		fmt.Fprintln(w, "Review unavailable ·", name)
	}
	for _, f := range r.Findings {
		fmt.Fprintf(w, "%d/%d · %s  %s\n", len(f.Votes), r.Requested, f.Action, strings.Join(f.Votes, ", "))
	}
}
