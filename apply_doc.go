package jsonpatchx

import (
	"context"
	"encoding/json"
)

func (d *Document) Apply(ops []Op) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.applyLocked(context.Background(), ops)
}

// applyLocked runs the op bundle against the document, honoring ctx between
// ops. Caller must hold d.mu.
func (d *Document) applyLocked(ctx context.Context, ops []Op) error {
	if d.closed {
		return ErrClosed
	}
	if !d.loaded {
		return ErrInvalid
	}
	cp := CloneOps(ops)
	out, err := ApplyAllContext(d.raw, ctx, cp)
	if err != nil {
		return err
	}
	var root any
	if err := json.Unmarshal(out, &root); err != nil {
		return err
	}
	d.raw = out
	d.root = root
	d.lastOps = cp
	if d.audit != nil {
		_ = d.audit.Log("apply", "")
	}
	return nil
}
