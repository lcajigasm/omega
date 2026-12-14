package quarantine

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/lcajigasm/omega/internal/plan"
)

type nativeRecord struct {
	Run    string            `json:"run"`
	Action plan.NativeAction `json:"action"`
	State  string            `json:"state"`
}

// ApplyNative serializes each target across plans. Only a positive observation
// retires an intent. An exited launcher says nothing about a child installer.
func (j *Journal) ApplyNative(ctx context.Context, p *plan.Plan, m plan.Manager) error {
	if err := p.Valid(); err != nil {
		return err
	}
	if p.Native == nil {
		return errors.New("missing native action")
	}
	a := *p.Native
	path := fmt.Sprintf("%s.native-%x", j.path, sha256.Sum256([]byte(a.Kind+"\x00"+a.Target)))
	lock, err := acquire(path)
	if err != nil {
		return err
	}
	defer lock.Close()
	save := func(r nativeRecord) error {
		data, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if err = atomicWrite(path, data); err != nil {
			return err
		}
		j.auditAppend("native_"+r.State, r.Run, r.Action.Kind, r.Action.Target)
		return nil
	}
	var prev nativeRecord
	data, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(data, &prev); err != nil {
			return err
		}
		if prev.Action.Kind != a.Kind || prev.Action.Target != a.Target || prev.Run == "" {
			return errors.New("invalid operation journal")
		}
		if prev.State != "completed" {
			done, err := m.Completed(ctx, prev.Action)
			if err != nil {
				return err
			}
			if !done {
				return fmt.Errorf("unresolved operation %s, inspect native manager before retrying (%s)", prev.Run, path)
			}
			prev.State = "completed"
			if err = save(prev); err != nil {
				return err
			}
		}
		if prev.Run == p.Digest {
			done, err := m.Completed(ctx, a)
			if err != nil {
				return err
			}
			if !done {
				return errors.New("previously completed operation changed, regenerate plan")
			}
			return nil
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = p.CheckNative(ctx, m); err != nil {
		return err
	}
	r := nativeRecord{p.Digest, a, "intent"}
	if err = save(r); err != nil {
		return err
	}
	if err = ctx.Err(); err == nil {
		err = p.Valid()
	}
	if err != nil {
		return errors.Join(err, os.Remove(path))
	}
	applyErr := m.Apply(ctx, a)
	done, verifyErr := m.Completed(ctx, a)
	if !done || verifyErr != nil {
		r.State = "unknown"
		return errors.Join(applyErr, verifyErr, fmt.Errorf("unverified operation %s; retained %s", r.Run, path), save(r))
	}
	r.State = "completed"
	return errors.Join(applyErr, save(r))
}
