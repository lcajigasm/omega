package plan

import (
	"context"
	"errors"
	"time"
)

// NativeAction contains observations only. Managers construct their own argv.
type NativeAction struct {
	Kind     string `json:"kind"`
	Target   string `json:"target"`
	Current  string `json:"current"`
	Version  string `json:"version"`
	Origin   string `json:"origin"`
	Policy   string `json:"policy"`
	Recovery string `json:"recovery"`
}

type Manager interface {
	Inspect(context.Context, string, string) (NativeAction, error)
	Apply(context.Context, NativeAction) error
	// Completed must reject ambiguous, partial and still running transactions.
	Completed(context.Context, NativeAction) (bool, error)
}

func NewNative(ctx context.Context, m Manager, kind, target string) (*Plan, error) {
	a, err := m.Inspect(ctx, kind, target)
	if err != nil {
		return nil, err
	}
	if a.Kind != kind || a.Target != target || target == "" || a.Origin == "" || a.Policy == "" || a.Recovery == "" || a.Version == "" || a.Current == a.Version {
		return nil, errors.New("incomplete or unchanged action")
	}
	now := time.Now()
	exp := now.Add(DefaultApplyTTL)
	p := &Plan{Version: 2, WrittenAt: now, ExpiresAt: &exp, Native: &a}
	p.Digest = digest(p)
	return p, ctx.Err()
}

func (p *Plan) CheckNative(ctx context.Context, m Manager) error {
	if err := p.Valid(); err != nil {
		return err
	}
	if p.Native == nil {
		return errors.New("missing native action")
	}
	a := *p.Native
	fresh, err := NewNative(ctx, m, a.Kind, a.Target)
	if err != nil {
		return err
	}
	if *fresh.Native != a {
		return errors.New("target, version, origin or policy changed, regenerate plan")
	}
	return p.Valid()
}
