package jsonpatchx

import "encoding/json"

func (d *Document) Apply(ops []Op) error {
	d.mu.Lock()
	defer d.mu.Unlock()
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
