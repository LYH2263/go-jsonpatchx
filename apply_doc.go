package jsonpatchx

import "encoding/json"

func (d *Document) Apply(ops []Op) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.applyLocked(ops)
}

// applyLocked applies ops to the document. The caller must hold d.mu.
// On success it mutates d.raw, d.root and d.lastOps; on any error the
// document is left unchanged.
func (d *Document) applyLocked(ops []Op) error {
	if d.closed {
		return ErrClosed
	}
	if !d.loaded {
		return ErrInvalid
	}
	cp := CloneOps(ops)
	out, err := ApplyAll(d.raw, cp)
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
