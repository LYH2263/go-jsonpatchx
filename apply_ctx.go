package jsonpatchx

import "context"

// ApplyContext applies ops with context cancellation support. After Close it
// returns ErrClosed (via Apply) rather than a nil-raw error, so retry loops
// keyed on errors.Is(err, ErrClosed) can converge on the closed state.
func (d *Document) ApplyContext(ctx context.Context, ops []Op) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.Apply(ops)
}
