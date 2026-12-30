package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/agent"
	"github.com/lcajigasm/omega/internal/config"
	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macrun"
	"github.com/lcajigasm/omega/internal/runner"
	"github.com/lcajigasm/omega/internal/safety"
	"github.com/lcajigasm/omega/internal/steps"
)

// ReviewedUpdate stays in the backend. The window can only return its ticket.
type ReviewedUpdate struct {
	step      steps.Step
	inventory [32]byte
	profile   string
	expires   time.Time
}

func desktopRun(task string) (*detRun, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if err = cfg.Validate(); err != nil {
		return nil, err
	}
	return &detRun{cfg: cfg, exec: macrun.New(), out: io.Discard, report: &DeterministicReport{Task: task, Timestamp: time.Now()}, sudo: func(cmd string) error {
		if sudoWord.MatchString(cmd) {
			return errors.New("terminal required")
		}
		return nil
	}}, nil
}

func (d *detRun) saveDesktopRun(err error) {
	obs := &observations{}
	obs.capture(d.report)
	recordLocalHistory(d.report.Task, d.report.Timestamp, err, obs)
}

func CompareDesktop(ctx context.Context, specs []string, dry bool) (result *ReviewResult, pending map[string]ReviewedUpdate, err error) {
	if len(specs) < 2 || len(specs) > 4 {
		return nil, nil, errors.New(i18n.T("gui.review.hint"))
	}
	d, err := desktopRun(agent.TaskAnalyze)
	if err != nil {
		return nil, nil, err
	}
	panel, err := newPanel(d.cfg, specs)
	if err != nil {
		return nil, nil, err
	}
	defer func() { d.saveDesktopRun(err) }()
	d.analyze(ctx)
	if err = ctx.Err(); err != nil {
		return nil, nil, err
	}
	result, err = reviewFindings(ctx, panel, findings(d.report), recentEvidence(d.cfg.Profile))
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if err != nil {
		return result, nil, nil // Local findings remain useful when all reviewers failed.
	}
	if !dry {
		pending = d.offerUpdates(result)
	}
	return result, pending, nil
}

func (d *detRun) offerUpdates(r *ReviewResult) map[string]ReviewedUpdate {
	pending := map[string]ReviewedUpdate{}
	for _, rec := range d.report.StepsRun {
		id := strings.TrimSuffix(rec.ID, "-outdated")
		switch id {
		case "brew", "winget", "scoop":
		default:
			continue
		}
		n, ok := parseOutdated(rec.ID, rec.Output)
		if !rec.Success || !ok || n <= 0 {
			continue
		}
		step, ok := steps.Find(id)
		if !ok || !d.eligible(step) {
			continue
		}
		for i := range r.Findings {
			f := &r.Findings[i]
			if f.checkID != rec.ID || len(f.Votes) == 0 {
				continue
			}
			f.Ticket = rand.Text()
			f.Command = step.Command
			pending[f.Ticket] = ReviewedUpdate{step: step, inventory: inventoryHash(rec.Output), profile: d.cfg.Profile, expires: time.Now().Add(10 * time.Minute)}
		}
	}
	return pending
}

func inventoryHash(output string) [32]byte { return sha256.Sum256([]byte(strings.TrimSpace(output))) }

func (d *detRun) eligible(s steps.Step) bool {
	return s.Category == steps.Update && s.Available() && !d.cfg.Skipped(s.ID) &&
		!d.cfg.CommandDenied(s.Command) && s.Risk < safety.Blocked && safety.Classify(s.Command) != safety.Blocked &&
		!s.AlwaysConfirm && !safety.AlwaysConfirm(s.Command) && !sudoWord.MatchString(s.Command)
}

func (u ReviewedUpdate) Apply(ctx context.Context) (msg string, err error) {
	d, err := desktopRun(agent.TaskUpdate)
	if err != nil {
		return "", err
	}
	defer func() { d.saveDesktopRun(err) }()
	d.acts = openActions()
	if d.acts == nil {
		return "", errors.New("action journal unavailable")
	}
	return d.applyReviewed(ctx, u)
}

func (d *detRun) applyReviewed(ctx context.Context, u ReviewedUpdate) (string, error) {
	stale := errors.New(i18n.T("gui.review.stale"))
	s, ok := steps.Find(u.step.ID)
	if !ok || s.Command != u.step.Command || d.cfg.Profile != u.profile || time.Now().After(u.expires) || !d.eligible(s) {
		return "", stale
	}
	check, ok := d.companion(s)
	if !ok || ctx.Err() != nil {
		return "", stale
	}
	res := d.exec(ctx, check.Command, 30*time.Second, nil)
	n, known := parseOutdated(check.ID, res.Output)
	if !known || n <= 0 || res.ExitCode != 0 || res.TimedOut || ctx.Err() != nil || inventoryHash(res.Output) != u.inventory || time.Now().After(u.expires) {
		return "", stale
	}
	// Approval applies only to this exact operation. Keep tty false so a
	// separate reconciliation prompt can never be answered automatically.
	d.f.yes = true
	d.change(ctx, s, d.timeout(30*time.Minute))
	if len(d.report.StepsRun) == 0 {
		if len(d.report.Settled) > 0 {
			return d.report.Settled[0].Reason, nil
		}
		if len(d.report.Skipped) > 0 {
			return "", errors.New(d.report.Skipped[0].Reason)
		}
		return "", stale
	}
	rec := d.report.StepsRun[0]
	if !rec.Success || rec.Status == runner.StatusPartial || rec.Status == runner.StatusUnknown {
		return "", fmt.Errorf("%s · %s", rec.Status, rec.StatusReason)
	}
	if !rec.Verified {
		return i18n.T("gui.review.unverified") + " · " + string(rec.Status), nil
	}
	return string(rec.Status) + " · " + rec.StatusReason, nil
}
