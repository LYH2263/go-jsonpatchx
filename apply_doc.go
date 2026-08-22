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
	// deep copy so caller may reuse the Op.Value backing buffer for the
	// next batch without dirtying lastOps / exported history (CloneOps
	// also copies each json.RawMessage Value byte slice).
	d.lastOps = CloneOps(ops)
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
