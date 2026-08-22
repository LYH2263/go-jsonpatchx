package jsonpatchx

import "context"

// ApplyContext applies ops like Apply but honors ctx: a cancelled context
// stops the op loop promptly instead of running the remaining ops to
// completion. This keeps a large replay that the caller has abandoned from
// pinning the document (and the editor driving it) until every op is done.
func (d *Document) ApplyContext(ctx context.Context, ops []Op) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.applyLocked(ctx, ops)
}
