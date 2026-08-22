package jsonpatchx

import "encoding/json"

// ApplyTxn applies a batch of ops transactionally: either every op commits, or
// the document is left exactly at its pre-batch snapshot. No partially-applied
// state is ever visible via Bytes/lastOps or to the MarkPending/FlushPending
// rollback interface, so a mid-batch failure cannot leak a half-update.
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
	// ApplyAll works on a parsed root and marshals only once at the very end, so
	// a failure anywhere in the batch discards the in-progress state without ever
	// touching d.raw/d.root. Commit the result only after the whole batch succeeds.
	out, err := ApplyAll(d.raw, cp)
	if err != nil {
		// Pre-batch snapshot stays intact; nothing partial is published.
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
		_ = d.audit.Log("apply_txn", "")
	}
	return nil
}
