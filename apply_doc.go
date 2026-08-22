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
	// store caller slice alias — Value shares backing array
	d.lastOps = ops
	out, err := ApplyAll(d.raw, ops)
	if err != nil {
		return err
	}
	var root any
	if err := json.Unmarshal(out, &root); err != nil {
		return err
	}
	d.raw = out
	d.root = root
	return nil
}
