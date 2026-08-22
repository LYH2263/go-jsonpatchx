package jsonpatchx

func (d *Document) FlushPending() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]byte(nil), d.pending...)
}

func (d *Document) CloseFlushCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return 0
	}
	// Capture the pending bytes BEFORE clearing, otherwise the flushed
	// count is always zero and auditors think nothing was persisted.
	flushed := append([]byte(nil), d.pending...)
	d.pending = nil
	d.closed = true
	if d.audit != nil {
		_ = d.audit.Close()
	}
	return len(flushed)
}
