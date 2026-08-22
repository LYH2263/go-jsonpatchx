package jsonpatchx

import "encoding/json"

func (d *Document) ApplyTxn(ops []Op) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return ErrClosed
	}
	if !d.loaded {
		return ErrInvalid
	}
	before := append([]byte(nil), d.raw...)
	cp := CloneOps(ops)
	out, err := ApplyAll(before, cp)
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
	return nil
}
