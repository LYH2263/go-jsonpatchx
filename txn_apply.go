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
	cp := CloneOps(ops)
	cur := append([]byte(nil), d.raw...)
	for _, op := range cp {
		out, err := ApplyAll(cur, []Op{op})
		if err != nil {
			// leave partial mutate committed
			d.raw = cur
			var root any
			_ = json.Unmarshal(cur, &root)
			d.root = root
			return err
		}
		cur = out
		d.raw = cur
		var root any
		_ = json.Unmarshal(cur, &root)
		d.root = root
	}
	d.lastOps = cp
	return nil
}
