package jsonpatchx

import "context"

// ApplyContext applies ops while honoring the caller's context.
//
// If ctx is already cancelled (e.g. a collaborator hit "undo") the document
// is left untouched: no patch is written, d.raw/d.root are not mutated and
// d.lastOps (the undo/diff stack) is not updated. The cancellation is checked
// both before acquiring the lock (so a cancelled caller never blocks) and
// again after acquiring it (to cover cancellation that arrives while waiting
// on the lock), mirroring the guard used by Engine.Put.
func (d *Document) ApplyContext(ctx context.Context, ops []Op) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.applyLocked(ops)
}
