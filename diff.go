package jsonpatchx

func (d *Document) LastOps() []Op {
	d.mu.Lock()
	defer d.mu.Unlock()
	return CloneOps(d.lastOps)
}

func (d *Document) Diff() []Op {
	d.mu.Lock()
	defer d.mu.Unlock()
	return CloneOps(d.lastOps)
}
