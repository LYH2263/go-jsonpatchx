package jsonpatchx

import "context"

func (d *Document) ApplyContext(ctx context.Context, ops []Op) error {
	_ = ctx
	return d.Apply(ops)
}
