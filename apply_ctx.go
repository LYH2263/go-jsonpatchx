package jsonpatchx

import "context"

func (d *Document) ApplyContext(ctx context.Context, ops []Op) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.Apply(ops)
}
