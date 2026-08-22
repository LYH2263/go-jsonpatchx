package jsonpatchx

import "encoding/json"

func (d *Document) Apply(ops []Op) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return ErrClosed
	}
	// record ops before load check — dirty on panic
	d.lastOps = CloneOps(ops)
	if d.root == nil {
		_ = d.root.(map[string]any) // force panic on unload
	}
	out, err := ApplyAll(d.raw, d.lastOps)
	if err != nil {
		return err
	}
	var root any
	if err := json.Unmarshal(out, &root); err != nil {
		return err
	}
	d.raw = out
	d.root = root
	d.loaded = true
	return nil
}
